package smritea

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SmrutAI/smritea-sdk/go/internal/autogen"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func intPtr(n int) *int { return &n }

func strPtr(s string) *string { return &s }

// newTestClient spins up an httptest server with handler and returns a client
// pointed at it.  t.Cleanup closes the server automatically.
// maxRetries is forwarded verbatim to ClientConfig; pass ≥1 for retry tests.
func newTestClient(t *testing.T, handler http.Handler, maxRetries int) *SmriteaClient {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewClient(ClientConfig{
		APIKey:     "test-key",
		AppID:      "app-test",
		BaseURL:    srv.URL,
		MaxRetries: Int(maxRetries),
	})
}

// handleJSON serialises a queued IngestionJobHandle using the autogen struct.
// Use this for the 202 bodies of Add (POST /documents) and AddConversation (POST /memories).
func handleJSON(jobID string) []byte {
	resp := autogen.IngestionJobHandle{JobId: jobID, Status: autogen.IngestionJobStatusQueued}
	b, err := json.Marshal(resp)
	if err != nil {
		panic(fmt.Sprintf("handleJSON: %v", err))
	}
	return b
}

// memSingleJSON serialises a minimal MemoryResponse using the autogen struct.
// Use this for Get endpoint responses (GET /memories/{id}) which return a bare memory,
// not the creation envelope.
func memSingleJSON(id, content string) []byte {
	appID := "app-test"
	resp := autogen.MemoryResponse{
		Id:      &id,
		Content: &content,
		AppId:   &appID,
	}
	b, err := json.Marshal(resp)
	if err != nil {
		panic(fmt.Sprintf("memSingleJSON: %v", err))
	}
	return b
}

// writeJSON writes status + JSON body.
func writeJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		panic(fmt.Sprintf("writeJSON: %v", err))
	}
}

// errJSON serialises an APIError using the autogen struct so the JSON
// structure stays in sync with the generated code.
func errJSON(msg string) []byte {
	b, err := json.Marshal(autogen.APIError{Message: &msg})
	if err != nil {
		panic(fmt.Sprintf("errJSON: %v", err))
	}
	return b
}

// ---------------------------------------------------------------------------
// retryDelay tests
// ---------------------------------------------------------------------------

func TestRetryDelay_WithRetryAfter10(t *testing.T) {
	// retryAfter=10 → float64(10)*0.9*float64(time.Second) = 9s
	got := retryDelay(0, intPtr(10))
	want := 9 * time.Second
	if got != want {
		t.Errorf("retryDelay(0, ptr(10)) = %v, want %v", got, want)
	}
}

func TestRetryDelay_WithRetryAfter40(t *testing.T) {
	// retryAfter=40 → 36s, capped at 30s
	got := retryDelay(0, intPtr(40))
	want := retryCap
	if got != want {
		t.Errorf("retryDelay(0, ptr(40)) = %v, want %v (retryCap)", got, want)
	}
}

func TestRetryDelay_WithRetryAfter1(t *testing.T) {
	// retryAfter=1 → float64(1)*0.9*float64(time.Second) = 900_000_000ns = 900ms
	got := retryDelay(0, intPtr(1))
	want := 900 * time.Millisecond
	if got != want {
		t.Errorf("retryDelay(0, ptr(1)) = %v, want %v", got, want)
	}
}

func TestRetryDelay_Exponential_Attempt0(t *testing.T) {
	// attempt=0, no retryAfter → base = min(2^0 * s, 30s) = 1s
	// jitter factor in [0.75, 1.25] → result in [750ms, 1250ms]
	const runs = 500
	lo, hi := 750*time.Millisecond, 1250*time.Millisecond
	for i := 0; i < runs; i++ {
		got := retryDelay(0, nil)
		if got < lo || got > hi {
			t.Errorf("run %d: retryDelay(0, nil) = %v, want [%v, %v]", i, got, lo, hi)
			return
		}
	}
}

func TestRetryDelay_Exponential_Attempt1(t *testing.T) {
	// attempt=1 → base = min(2^1 * s, 30s) = 2s
	// jitter factor in [0.75, 1.25] → result in [1.5s, 2.5s]
	const runs = 500
	lo, hi := 1500*time.Millisecond, 2500*time.Millisecond
	for i := 0; i < runs; i++ {
		got := retryDelay(1, nil)
		if got < lo || got > hi {
			t.Errorf("run %d: retryDelay(1, nil) = %v, want [%v, %v]", i, got, lo, hi)
			return
		}
	}
}

func TestRetryDelay_Exponential_Attempt5(t *testing.T) {
	// attempt=5 → base = min(32s, 30s) = 30s
	// jitter [0.75, 1.25] → [22.5s, 37.5s], capped at 30s → [22.5s, 30s]
	const runs = 500
	lo := 22500 * time.Millisecond // 30s * 0.75
	for i := 0; i < runs; i++ {
		got := retryDelay(5, nil)
		if got < lo || got > retryCap {
			t.Errorf("run %d: retryDelay(5, nil) = %v, want [%v, %v]", i, got, lo, retryCap)
			return
		}
	}
}

func TestRetryDelay_ZeroRetryAfter(t *testing.T) {
	// retryAfter=0 → (*retryAfter > 0) is false → falls through to exponential
	const runs = 500
	lo, hi := 750*time.Millisecond, 1250*time.Millisecond
	for i := 0; i < runs; i++ {
		got := retryDelay(0, intPtr(0))
		if got < lo || got > hi {
			t.Errorf("run %d: retryDelay(0, ptr(0)) = %v, want [%v, %v]", i, got, lo, hi)
			return
		}
	}
}

// ---------------------------------------------------------------------------
// Fluent option builder tests
// ---------------------------------------------------------------------------

func TestAddOptions_Builder(t *testing.T) {
	standing := NewRelativeStanding().WithImportance(0.5)
	opts := NewAddOptions().
		WithDocumentIdentifier("doc-1").
		WithMetadata(map[string]any{"k": "v"}).
		WithRelativeStanding(standing)

	if opts.DocumentIdentifier == nil || *opts.DocumentIdentifier != "doc-1" {
		t.Errorf("WithDocumentIdentifier: got %v, want doc-1", opts.DocumentIdentifier)
	}
	if opts.Metadata["k"] != "v" {
		t.Errorf("WithMetadata: got %v, want k=v", opts.Metadata)
	}
	if opts.RelativeStanding != standing {
		t.Errorf("WithRelativeStanding: got %p, want %p", opts.RelativeStanding, standing)
	}
}

func TestAddConversationOptions_Builder(t *testing.T) {
	standing := NewRelativeStanding().WithImportance(0.5)
	opts := NewAddConversationOptions().
		WithDocumentIdentifier("conv-doc-1").
		WithMetadata(map[string]any{"k": "v"}).
		WithRelativeStanding(standing)

	if opts.DocumentIdentifier == nil || *opts.DocumentIdentifier != "conv-doc-1" {
		t.Errorf("WithDocumentIdentifier: got %v, want conv-doc-1", opts.DocumentIdentifier)
	}
	if opts.Metadata["k"] != "v" {
		t.Errorf("WithMetadata: got %v, want k=v", opts.Metadata)
	}
	if opts.RelativeStanding != standing {
		t.Errorf("WithRelativeStanding: got %p, want %p", opts.RelativeStanding, standing)
	}
}

func TestMessage_Builder(t *testing.T) {
	msg := NewMessage("u1", "user", "hello").WithActorName("Alice").WithEventOccurredAt("2026-05-20T18:05:00Z")

	if msg.ActorID != "u1" || msg.ActorType != "user" || msg.Content != "hello" {
		t.Errorf("NewMessage: got %+v", msg)
	}
	if msg.ActorName == nil || *msg.ActorName != "Alice" {
		t.Errorf("WithActorName: got %v, want Alice", msg.ActorName)
	}
	if msg.EventOccurredAt == nil || *msg.EventOccurredAt != "2026-05-20T18:05:00Z" {
		t.Errorf("WithEventOccurredAt: got %v", msg.EventOccurredAt)
	}
}

func TestSearchScope_Builder(t *testing.T) {
	scope := NewSearchScope().WithDocumentID("doc_1").WithSourceType("document")

	if scope.DocumentID == nil || *scope.DocumentID != "doc_1" {
		t.Errorf("WithDocumentID: got %v, want doc_1", scope.DocumentID)
	}
	if scope.SourceType == nil || *scope.SourceType != "document" {
		t.Errorf("WithSourceType: got %v, want document", scope.SourceType)
	}
}

func TestDecay_Constructors(t *testing.T) {
	tests := []struct {
		name         string
		decay        *Decay
		wantFunction string
		wantRate     *float32
		wantZero     *float32
		wantScale    *float32
	}{
		{name: "none", decay: NewNoDecay(), wantFunction: DecayNone},
		{name: "exponential", decay: NewExponentialDecay(0.1), wantFunction: DecayExponential, wantRate: float32Ptr(0.1)},
		{name: "linear", decay: NewLinearDecay(30), wantFunction: DecayLinear, wantZero: float32Ptr(30)},
		{name: "gaussian", decay: NewGaussianDecay(2), wantFunction: DecayGaussian, wantScale: float32Ptr(2)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.decay.Function != tc.wantFunction {
				t.Errorf("Function = %q, want %q", tc.decay.Function, tc.wantFunction)
			}
			assertFloat32PtrEqual(t, "RatePerDay", tc.decay.RatePerDay, tc.wantRate)
			assertFloat32PtrEqual(t, "ZeroAfterDays", tc.decay.ZeroAfterDays, tc.wantZero)
			assertFloat32PtrEqual(t, "ScaleDays", tc.decay.ScaleDays, tc.wantScale)
		})
	}
}

// assertFloat32PtrEqual fails the test when got and want differ in nil-ness or value.
func assertFloat32PtrEqual(t *testing.T, field string, got, want *float32) {
	t.Helper()
	if (got == nil) != (want == nil) || (got != nil && *got != *want) {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}

func TestSearchOptions_Builder(t *testing.T) {
	opts := NewSearchOptions().WithLimit(10).WithGraphDepth(2)

	if opts.Limit == nil || *opts.Limit != 10 {
		t.Errorf("WithLimit: got %v, want 10", opts.Limit)
	}
	if opts.GraphDepth == nil || *opts.GraphDepth != 2 {
		t.Errorf("WithGraphDepth: got %v, want 2", opts.GraphDepth)
	}
	// Unset fields remain nil
	if opts.FromTime != nil {
		t.Errorf("FromTime should be nil, got %v", *opts.FromTime)
	}
}

func TestSearchOptions_TemporalFilter_Builder(t *testing.T) {
	opts := NewSearchOptions().
		WithFromTime("2024-01-01T00:00:00Z").
		WithToTime("2024-12-31T23:59:59Z").
		WithValidAt("2024-06-15T12:00:00Z")

	if opts.FromTime == nil || *opts.FromTime != "2024-01-01T00:00:00Z" {
		t.Errorf("WithFromTime: got %v, want 2024-01-01T00:00:00Z", opts.FromTime)
	}
	if opts.ToTime == nil || *opts.ToTime != "2024-12-31T23:59:59Z" {
		t.Errorf("WithToTime: got %v, want 2024-12-31T23:59:59Z", opts.ToTime)
	}
	if opts.ValidAt == nil || *opts.ValidAt != "2024-06-15T12:00:00Z" {
		t.Errorf("WithValidAt: got %v, want 2024-06-15T12:00:00Z", opts.ValidAt)
	}
	// Unset fields remain nil
	if opts.Limit != nil {
		t.Errorf("Limit should be nil, got %v", *opts.Limit)
	}
}

// ---------------------------------------------------------------------------
// Integration tests — httptest-based, exercise the full HTTP round-trip.
//
// The autogen appends operation paths to cfg.BaseURL (= httptest server URL):
//   POST   /api/v1/sdk/documents          → SdkCreateDocument
//   POST   /api/v1/sdk/memories           → CreateMemory
//   POST   /api/v1/sdk/memories/search    → SearchMemories
//   GET    /api/v1/sdk/memories/{id}      → GetMemory
//   DELETE /api/v1/sdk/memories/{id}      → DeleteMemory
// ---------------------------------------------------------------------------

const (
	pathCreate    = "/api/v1/sdk/memories"
	pathSearch    = "/api/v1/sdk/memories/search"
	pathDocuments = "/api/v1/sdk/documents"
)

// memIDFromPath extracts the memory ID from paths like /api/v1/sdk/memories/{id}.
func memIDFromPath(path string) string {
	return strings.TrimPrefix(path, pathCreate+"/")
}

// ---------------------------------------------------------------------------
// Add
// ---------------------------------------------------------------------------

func TestAdd_Success(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != pathDocuments {
			http.Error(w, "unexpected", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusAccepted, handleJSON("job_add0000000000001"))
	})
	client := newTestClient(t, handler, 1)

	res, err := client.Add(context.Background(), "hello world", nil)
	if err != nil {
		t.Fatalf("Add: unexpected error: %v", err)
	}
	if res.GetJobId() != "job_add0000000000001" {
		t.Errorf("Add: got job id %q, want job_add0000000000001", res.GetJobId())
	}
	if res.GetStatus() != autogen.IngestionJobStatusQueued {
		t.Errorf("Add: got status %q, want %q", res.GetStatus(), autogen.IngestionJobStatusQueued)
	}
}

func TestAddConversation_Success(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != pathCreate {
			http.Error(w, "unexpected", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusAccepted, handleJSON("job_conv000000000001"))
	})
	client := newTestClient(t, handler, 1)

	res, err := client.AddConversation(context.Background(), []*Message{NewMessage("u1", "user", "hello world")}, nil)
	if err != nil {
		t.Fatalf("AddConversation: unexpected error: %v", err)
	}
	if res.GetJobId() != "job_conv000000000001" {
		t.Errorf("AddConversation: got job id %q, want job_conv000000000001", res.GetJobId())
	}
	if res.GetStatus() != autogen.IngestionJobStatusQueued {
		t.Errorf("AddConversation: got status %q, want %q", res.GetStatus(), autogen.IngestionJobStatusQueued)
	}
}

// ---------------------------------------------------------------------------
// Search
// ---------------------------------------------------------------------------

func TestSearch_Success(t *testing.T) {
	resp := `{"memories":[{"memory":{"id":"mem-1","content":"found"},"score":0.9}]}`
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != pathSearch {
			http.Error(w, "unexpected", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, []byte(resp))
	})
	client := newTestClient(t, handler, 1)

	results, err := client.Search(context.Background(), "found", nil)
	if err != nil {
		t.Fatalf("Search: unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("Search: got %d results, want 1", len(results))
	}
	if results[0].Memory == nil || results[0].Memory.Id == nil || *results[0].Memory.Id != "mem-1" {
		t.Errorf("Search: got unexpected result %+v", results[0])
	}
}

func TestSearch_EmptyResult(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, []byte(`{"memories":[]}`))
	})
	client := newTestClient(t, handler, 1)

	results, err := client.Search(context.Background(), "nothing", nil)
	if err != nil {
		t.Fatalf("Search empty: unexpected error: %v", err)
	}
	if results == nil {
		t.Error("Search empty: expected non-nil empty slice, got nil")
	}
	if len(results) != 0 {
		t.Errorf("Search empty: got %d results, want 0", len(results))
	}
}

func TestSearch_TemporalFilter_PassedThrough(t *testing.T) {
	// Assert that FromTime, ToTime, and ValidAt set via the fluent builder are
	// serialised into the outbound request body by the autogen client.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		fromTime, fromTimeOK := body["from_time"].(string)
		if !fromTimeOK || fromTime != "2024-01-01T00:00:00Z" {
			http.Error(w, fmt.Sprintf("wrong from_time: %v", body["from_time"]), http.StatusBadRequest)
			return
		}

		toTime, toTimeOK := body["to_time"].(string)
		if !toTimeOK || toTime != "2024-12-31T23:59:59Z" {
			http.Error(w, fmt.Sprintf("wrong to_time: %v", body["to_time"]), http.StatusBadRequest)
			return
		}

		validAt, validAtOK := body["valid_at"].(string)
		if !validAtOK || validAt != "2024-06-15T12:00:00Z" {
			http.Error(w, fmt.Sprintf("wrong valid_at: %v", body["valid_at"]), http.StatusBadRequest)
			return
		}

		writeJSON(w, http.StatusOK, []byte(`{"memories":[]}`))
	})
	client := newTestClient(t, handler, 1)

	opts := NewSearchOptions().
		WithFromTime("2024-01-01T00:00:00Z").
		WithToTime("2024-12-31T23:59:59Z").
		WithValidAt("2024-06-15T12:00:00Z")

	_, err := client.Search(context.Background(), "query", opts)
	if err != nil {
		t.Fatalf("Search temporal filter: unexpected error: %v", err)
	}
}

func TestSearch_SpeakerActorID_PassedThrough(t *testing.T) {
	// Assert that SpeakerActorID set via the fluent builder is serialised into
	// the outbound request body as top-level speaker_actor_id by the autogen client.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		speaker, ok := body["speaker_actor_id"].(string)
		if !ok || speaker != "agent-ravi" {
			http.Error(w, fmt.Sprintf("wrong speaker_actor_id: %v", body["speaker_actor_id"]), http.StatusBadRequest)
			return
		}
		// Speaker identity must never leak into the scope filter.
		if scope, ok := body["scope"].(map[string]any); ok {
			if _, leaked := scope["actor_id"]; leaked {
				http.Error(w, "speaker id leaked into scope filter", http.StatusBadRequest)
				return
			}
		}
		writeJSON(w, http.StatusOK, []byte(`{"memories":[]}`))
	})
	client := newTestClient(t, handler, 1)

	opts := NewSearchOptions().WithSpeakerActorID("agent-ravi")

	_, err := client.Search(context.Background(), "query", opts)
	if err != nil {
		t.Fatalf("Search speaker actor id: unexpected error: %v", err)
	}
}

func TestSearchOptions_SpeakerActorID_Builder(t *testing.T) {
	opts := NewSearchOptions().WithSpeakerActorID("agent-ravi")
	if opts.SpeakerActorID == nil || *opts.SpeakerActorID != "agent-ravi" {
		t.Fatalf("expected SpeakerActorID agent-ravi, got %v", opts.SpeakerActorID)
	}
}

// ---------------------------------------------------------------------------
// Get
// ---------------------------------------------------------------------------

func TestGet_Success(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "unexpected method", http.StatusBadRequest)
			return
		}
		id := memIDFromPath(r.URL.Path)
		writeJSON(w, http.StatusOK, memSingleJSON(id, "stored content"))
	})
	client := newTestClient(t, handler, 1)

	mem, err := client.Get(context.Background(), "mem-99")
	if err != nil {
		t.Fatalf("Get: unexpected error: %v", err)
	}
	if mem == nil || mem.Id == nil || *mem.Id != "mem-99" {
		t.Errorf("Get: got id=%v, want mem-99", mem)
	}
}

// ---------------------------------------------------------------------------
// Delete
// ---------------------------------------------------------------------------

func TestDelete_Success(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "unexpected method", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	client := newTestClient(t, handler, 1)

	if err := client.Delete(context.Background(), "mem-99"); err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Error mapping
// ---------------------------------------------------------------------------

func TestAdd_401_MapsToAuthError(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusUnauthorized, errJSON("invalid api key"))
	})
	client := newTestClient(t, handler, 1)

	_, err := client.Add(context.Background(), "x", nil)
	var authErr *SmriteaUnauthorizedError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected SmriteaUnauthorizedError, got %T: %v", err, err)
	}
	if authErr.HTTPStatus != http.StatusUnauthorized {
		t.Errorf("HTTPStatus = %d, want 401", authErr.HTTPStatus)
	}
}

func TestSearch_404_MapsToNotFoundError(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, errJSON("not found"))
	})
	client := newTestClient(t, handler, 1)

	_, err := client.Search(context.Background(), "x", nil)
	var nfErr *SmriteaNotFoundError
	if !errors.As(err, &nfErr) {
		t.Fatalf("expected SmriteaNotFoundError, got %T: %v", err, err)
	}
}

func TestAdd_400_MapsToValidationError(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusBadRequest, errJSON("content required"))
	})
	client := newTestClient(t, handler, 1)

	_, err := client.Add(context.Background(), "", nil)
	var valErr *SmriteaBadRequestError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected SmriteaBadRequestError, got %T: %v", err, err)
	}
}

func TestAdd_402_MapsToQuotaError(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusPaymentRequired, errJSON("quota exceeded"))
	})
	client := newTestClient(t, handler, 1)

	_, err := client.Add(context.Background(), "x", nil)
	var quotaErr *SmriteaPaymentRequiredError
	if !errors.As(err, &quotaErr) {
		t.Fatalf("expected SmriteaPaymentRequiredError, got %T: %v", err, err)
	}
}

// ---------------------------------------------------------------------------
// Retry behaviour
// ---------------------------------------------------------------------------

func TestAdd_429_RetryThenSuccess(t *testing.T) {
	var callCount atomic.Int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := callCount.Add(1)
		if n == 1 {
			// First call: rate-limited.  Short Retry-After so the test doesn't
			// take too long (90% of 1 s = 900 ms).
			w.Header().Set("Retry-After", "1")
			writeJSON(w, http.StatusTooManyRequests, errJSON("rate limited"))
			return
		}
		writeJSON(w, http.StatusAccepted, handleJSON("job_ok0000000000001"))
	})
	client := newTestClient(t, handler, 2)

	res, err := client.Add(context.Background(), "x", nil)
	if err != nil {
		t.Fatalf("Add retry-then-success: unexpected error: %v", err)
	}
	if got := res.GetJobId(); got != "job_ok0000000000001" {
		t.Errorf("Add retry-then-success: got job id %q, want job_ok0000000000001", got)
	}
	if n := callCount.Load(); n != 2 {
		t.Errorf("expected 2 calls, got %d", n)
	}
}

func TestAdd_429_Exhausted_MapsToRateLimitError(t *testing.T) {
	var callCount atomic.Int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		callCount.Add(1)
		w.Header().Set("Retry-After", "1")
		writeJSON(w, http.StatusTooManyRequests, errJSON("rate limited"))
	})
	// maxRetries=1 → 2 total attempts; both return 429 → SmriteaTooManyRequestsError.
	client := newTestClient(t, handler, 1)

	_, err := client.Add(context.Background(), "x", nil)
	var rlErr *SmriteaTooManyRequestsError
	if !errors.As(err, &rlErr) {
		t.Fatalf("expected SmriteaTooManyRequestsError, got %T: %v", err, err)
	}
	if rlErr.RetryAfter == nil || *rlErr.RetryAfter != 1 {
		t.Errorf("RetryAfter = %v, want ptr(1)", rlErr.RetryAfter)
	}
	if n := callCount.Load(); n != 2 {
		t.Errorf("expected 2 calls, got %d", n)
	}
}

func TestWithRetry_ContextCanceledDuringRetrySleep(t *testing.T) {
	// Tests withRetry directly (no HTTP) so there is no race between the HTTP
	// body read and context cancellation.
	// fn() returns SmriteaTooManyRequestsError immediately; withRetry enters the
	// retry select (27 s sleep); we cancel — expect context.Canceled unwrapped.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	retryAfter := 30
	firstCallDone := make(chan struct{})
	var signaled atomic.Bool

	fn := func() (*Memory, error) {
		if signaled.CompareAndSwap(false, true) {
			close(firstCallDone)
		}
		return nil, &SmriteaTooManyRequestsError{
			SmriteaError: SmriteaError{Message: "rate limited", HTTPStatus: 429},
			RetryAfter:   &retryAfter,
		}
	}

	errCh := make(chan error, 1)
	go func() {
		_, callErr := withRetry[*Memory](ctx, 2, fn)
		errCh <- callErr
	}()

	// fn returned and withRetry is about to enter the retry select.
	// Cancelling now ensures ctx.Done() is ready when the select evaluates.
	<-firstCallDone
	cancel()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected context.Canceled, got %T: %v", err, err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for context cancellation to propagate")
	}
}

// ---------------------------------------------------------------------------
// GetAll — not-yet-implemented stub
// ---------------------------------------------------------------------------

func TestGetAll_NotImplemented(t *testing.T) {
	client := NewClient(ClientConfig{APIKey: "k", AppID: "a"})
	_, err := client.GetAll(context.Background())
	if err == nil {
		t.Fatal("expected error from GetAll, got nil")
	}
	if !strings.Contains(err.Error(), "not yet available") {
		t.Errorf("unexpected error message: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Search — SearchScope mapping
//
// SearchOptions.Scope is a SearchScope (document_id, source_type). It maps to the
// autogen MemoryFilterScope. A nil scope sends no "scope" key. Actor, conversation
// and participant fields no longer exist.
// ---------------------------------------------------------------------------

func TestSearch_Scope_PassedThrough(t *testing.T) {
	tests := []struct {
		name      string
		scope     *SearchScope
		wantScope map[string]any // nil: the request must carry no scope
	}{
		{name: "nil scope sends no scope", scope: nil, wantScope: nil},
		{name: "empty scope sends an empty object", scope: NewSearchScope(), wantScope: map[string]any{}},
		{
			name:      "source type only",
			scope:     NewSearchScope().WithSourceType("conversation"),
			wantScope: map[string]any{"source_type": "conversation"},
		},
		{
			name:      "document id only",
			scope:     NewSearchScope().WithDocumentID("doc_1"),
			wantScope: map[string]any{"document_id": "doc_1"},
		},
		{
			name:      "document id and source type",
			scope:     NewSearchScope().WithDocumentID("doc_1").WithSourceType("document"),
			wantScope: map[string]any{"document_id": "doc_1", "source_type": "document"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got map[string]any
			var hasScope bool
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				raw, ok := body["scope"]
				hasScope = ok && raw != nil
				if hasScope {
					got, _ = raw.(map[string]any)
				}
				writeJSON(w, http.StatusOK, []byte(`{"memories":[]}`))
			})
			client := newTestClient(t, handler, 1)

			opts := NewSearchOptions()
			if tc.scope != nil {
				opts.WithScope(tc.scope)
			}
			if _, err := client.Search(context.Background(), "query", opts); err != nil {
				t.Fatalf("Search: unexpected error: %v", err)
			}

			if tc.wantScope == nil {
				if hasScope {
					t.Fatalf("scope = %v, want none", got)
				}
				return
			}
			if !hasScope {
				t.Fatal("scope missing from the request")
			}
			if len(got) != len(tc.wantScope) {
				t.Errorf("scope = %v, want %v", got, tc.wantScope)
			}
			for k, v := range tc.wantScope {
				if got[k] != v {
					t.Errorf("scope[%q] = %v, want %v", k, got[k], v)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Search result shape, forwarded filters, conflict errors, create/job shapes
// ---------------------------------------------------------------------------

const (
	deepSearchBody = `{"memories":[{"memory":{"id":"mem_deep01","content":"Alice is vegetarian",` +
		`"scope":{"actor_id":"u1","actor_type":"user","document_id":"doc_1","source_type":"conversation"}},` +
		`"score":0.91}]}`
	quickSearchBody = `{"memories":[` +
		`{"memory":{"id":"chk_01","content":"First whole chunk.\nIt spans two lines.",` +
		`"scope":{"document_id":"doc_1","chunk_id":"chk_01","source_type":"document"}},"score":0.8},` +
		`{"memory":{"id":"chk_02","content":"Second whole chunk.",` +
		`"scope":{"document_id":"doc_1","chunk_id":"chk_02","source_type":"document"}},"score":0.5}]}`
	emptySearchBody = `{"memories":[]}`
)

// checkDeepSearchResult asserts one memory with its text, mem_ id, score and scope.
func checkDeepSearchResult(t *testing.T, results []*SearchResult) {
	t.Helper()
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	mem := results[0].GetMemory()
	if mem.GetId() != "mem_deep01" || !strings.HasPrefix(mem.GetId(), "mem_") {
		t.Errorf("id = %q, want mem_deep01 with a mem_ prefix", mem.GetId())
	}
	if mem.GetContent() != "Alice is vegetarian" {
		t.Errorf("content = %q, want the stored memory text", mem.GetContent())
	}
	if results[0].GetScore() != 0.91 {
		t.Errorf("score = %v, want 0.91", results[0].GetScore())
	}
	scope := mem.GetScope()
	if scope.GetActorId() != "u1" || scope.GetDocumentId() != "doc_1" || scope.GetSourceType() != "conversation" {
		t.Errorf("scope = %+v, want actor u1, document doc_1, source conversation", scope)
	}
	if mem.Scope.ChunkId != nil {
		t.Errorf("scope.chunk_id = %q, want absent for a memory without a chunk", *mem.Scope.ChunkId)
	}
}

// checkQuickSearchResult asserts two chunk entries in order with whole content, chk_ ids and chunk ids.
func checkQuickSearchResult(t *testing.T, results []*SearchResult) {
	t.Helper()
	wantContent := []string{"First whole chunk.\nIt spans two lines.", "Second whole chunk."}
	wantID := []string{"chk_01", "chk_02"}
	wantScore := []float32{0.8, 0.5}
	if len(results) != len(wantID) {
		t.Fatalf("got %d results, want %d", len(results), len(wantID))
	}
	for i := range results {
		mem := results[i].GetMemory()
		scope := mem.GetScope()
		if mem.GetId() != wantID[i] || !strings.HasPrefix(mem.GetId(), "chk_") {
			t.Errorf("result %d: id = %q, want %q with a chk_ prefix", i, mem.GetId(), wantID[i])
		}
		if mem.GetContent() != wantContent[i] {
			t.Errorf("result %d: content = %q, want the whole chunk %q", i, mem.GetContent(), wantContent[i])
		}
		if scope.GetChunkId() != wantID[i] {
			t.Errorf("result %d: scope.chunk_id = %q, want %q", i, scope.GetChunkId(), wantID[i])
		}
		if scope.GetDocumentId() != "doc_1" || scope.GetSourceType() != "document" {
			t.Errorf("result %d: scope = %+v, want document doc_1 and source document", i, scope)
		}
		if results[i].GetScore() != wantScore[i] {
			t.Errorf("result %d: score = %v, want %v", i, results[i].GetScore(), wantScore[i])
		}
	}
}

// checkNoSearchResult asserts a non-nil empty slice.
func checkNoSearchResult(t *testing.T, results []*SearchResult) {
	t.Helper()
	if results == nil {
		t.Error("results = nil, want a non-nil empty slice")
	}
	if len(results) != 0 {
		t.Errorf("got %d results, want 0", len(results))
	}
}

// TestSearch_ResultShapes verifies the wrapper returns deep-search memories, quick-search chunk
// entries and an empty match set through the same SearchResult fields.
func TestSearch_ResultShapes(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		check func(t *testing.T, results []*SearchResult)
	}{
		{
			// C1: a deep search returns the stored memory text and a mem_ id.
			name:  "deep search returns memory text and mem id",
			body:  deepSearchBody,
			check: checkDeepSearchResult,
		},
		{
			// C2: a quick search returns whole chunks in order with chk_ ids in ID and Scope.ChunkID.
			name:  "quick search returns whole chunks in order with chunk ids",
			body:  quickSearchBody,
			check: checkQuickSearchResult,
		},
		{
			// C3: zero matches return an empty slice, not nil.
			name:  "zero matches return an empty slice",
			body:  emptySearchBody,
			check: checkNoSearchResult,
		},
	}

	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusOK, []byte(tc.body))
			}), 0)

			results, err := client.Search(context.Background(), "q", nil)
			if err != nil {
				t.Fatalf("Search: unexpected error: %v", err)
			}
			tc.check(t, results)
		})
	}
}

// TestSearch_RequestFieldsForwarded verifies scope, filters, limit, method and the three times
// reach the request body unchanged.
func TestSearch_RequestFieldsForwarded(t *testing.T) {
	tests := []struct {
		name     string
		opts     *SearchOptions
		wantBody map[string]any
	}{
		{
			// C4: every filter set at once, with the deep search method.
			name: "all filters with deep search",
			opts: NewSearchOptions().
				WithScope(NewSearchScope().WithDocumentID("doc_1").WithSourceType("document")).
				WithMetadataFilter(map[string]any{"team": "alpha"}).
				WithLimit(5).
				WithMethod("deep_search").
				WithFromTime("2024-01-01T00:00:00Z").
				WithToTime("2024-12-31T23:59:59Z").
				WithValidAt("2024-06-15T12:00:00Z"),
			wantBody: map[string]any{
				"query":           "q",
				"scope":           map[string]any{"document_id": "doc_1", "source_type": "document"},
				"metadata_filter": map[string]any{"team": "alpha"},
				"limit":           float64(5),
				"method":          "deep_search",
				"from_time":       "2024-01-01T00:00:00Z",
				"to_time":         "2024-12-31T23:59:59Z",
				"valid_at":        "2024-06-15T12:00:00Z",
			},
		},
		{
			// C4: the quick search method is forwarded as given.
			name: "quick search method",
			opts: NewSearchOptions().WithMethod("quick_search").WithLimit(2),
			wantBody: map[string]any{
				"query":  "q",
				"limit":  float64(2),
				"method": "quick_search",
			},
		},
		{
			// C4: no options send only the query.
			name:     "no options send only the query",
			opts:     nil,
			wantBody: map[string]any{"query": "q"},
		},
	}

	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			seen := make(chan map[string]any, 1)
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				seen <- body
				writeJSON(w, http.StatusOK, []byte(emptySearchBody))
			}), 0)

			if _, err := client.Search(context.Background(), "q", tc.opts); err != nil {
				t.Fatalf("Search: unexpected error: %v", err)
			}
			select {
			case got := <-seen:
				if !reflect.DeepEqual(got, tc.wantBody) {
					t.Errorf("request body = %v, want %v", got, tc.wantBody)
				}
			default:
				t.Fatal("server received no request")
			}
		})
	}
}

// callSearchForError runs Search and returns its error.
func callSearchForError(c *SmriteaClient) error {
	_, err := c.Search(context.Background(), "q", nil)
	return err
}

// callAddForError runs Add and returns its error.
func callAddForError(c *SmriteaClient) error {
	_, err := c.Add(context.Background(), "x", nil)
	return err
}

// TestSearchAndAdd_ErrorMapping verifies the typed errors, including the conflict codes and the
// Retryable flag exactly as the server marked it.
func TestSearchAndAdd_ErrorMapping(t *testing.T) {
	tests := []struct {
		name          string
		call          func(c *SmriteaClient) error
		status        int
		body          string
		wantType      string
		wantCode      string
		wantRetryable bool
	}{
		{
			// C5: a duplicate document create is a non-retryable conflict.
			name: "duplicate document is a conflict that is not retryable", call: callAddForError,
			status: http.StatusConflict, wantType: "conflict", wantCode: "DUPLICATE_DOCUMENT",
			body: `{"code":"DUPLICATE_DOCUMENT","message":"duplicate","retryable":false}`,
		},
		{
			// C5: an active revision is a conflict the server marked retryable.
			name: "document revision active is a retryable conflict", call: callAddForError,
			status: http.StatusConflict, wantType: "conflict", wantCode: "DOCUMENT_REVISION_ACTIVE",
			body: `{"code":"DOCUMENT_REVISION_ACTIVE","message":"busy","retryable":true}`, wantRetryable: true,
		},
		{
			// C5: a conflict without a retryable field is not retryable.
			name: "conflict without retryable field is not retryable", call: callAddForError,
			status: http.StatusConflict, wantType: "conflict", wantCode: "DUPLICATE_DOCUMENT",
			body: `{"code":"DUPLICATE_DOCUMENT","message":"duplicate"}`,
		},
		{
			// C5: search keeps the not-found mapping.
			name: "search 404 is not found", call: callSearchForError,
			status: http.StatusNotFound, wantType: "notfound", wantCode: "APP_NOT_FOUND",
			body: `{"code":"APP_NOT_FOUND","message":"no app"}`,
		},
		{
			// C5: search keeps the unauthorized mapping.
			name: "search 401 is unauthorized", call: callSearchForError,
			status: http.StatusUnauthorized, wantType: "unauthorized", wantCode: "UNAUTHORIZED",
			body: `{"code":"UNAUTHORIZED","message":"bad key"}`,
		},
	}

	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tc.status, []byte(tc.body))
			}), 0)

			err := tc.call(client)
			var base *SmriteaError
			switch tc.wantType {
			case "conflict":
				var target *SmriteaConflictError
				if !errors.As(err, &target) {
					t.Fatalf("want *SmriteaConflictError, got %T: %v", err, err)
				}
				base = &target.SmriteaError
			case "notfound":
				var target *SmriteaNotFoundError
				if !errors.As(err, &target) {
					t.Fatalf("want *SmriteaNotFoundError, got %T: %v", err, err)
				}
				base = &target.SmriteaError
			case "unauthorized":
				var target *SmriteaUnauthorizedError
				if !errors.As(err, &target) {
					t.Fatalf("want *SmriteaUnauthorizedError, got %T: %v", err, err)
				}
				base = &target.SmriteaError
			default:
				t.Fatalf("unknown wantType %q", tc.wantType)
			}
			if base.Code != tc.wantCode {
				t.Errorf("Code = %q, want %q", base.Code, tc.wantCode)
			}
			if base.Retryable != tc.wantRetryable {
				t.Errorf("Retryable = %v, want %v", base.Retryable, tc.wantRetryable)
			}
			if base.HTTPStatus != tc.status {
				t.Errorf("HTTPStatus = %d, want %d", base.HTTPStatus, tc.status)
			}
		})
	}
}

// TestCreateHandle_Shape verifies the 202 create handle carries JobID and Status for both create calls.
func TestCreateHandle_Shape(t *testing.T) {
	tests := []struct {
		name       string
		create     func(c *SmriteaClient) (*IngestionJobHandle, error)
		body       string
		wantJobID  string
		wantStatus autogen.IngestionJobStatus
	}{
		{
			// C6: a new document create returns a queued handle.
			name: "add returns a queued handle",
			create: func(c *SmriteaClient) (*IngestionJobHandle, error) {
				return c.Add(context.Background(), "x", nil)
			},
			body: `{"job_id":"job_a1","status":"queued"}`, wantJobID: "job_a1",
			wantStatus: autogen.IngestionJobStatusQueued,
		},
		{
			// C6: a duplicate create returns the latest job with the status of that job.
			name: "add duplicate returns the latest job status",
			create: func(c *SmriteaClient) (*IngestionJobHandle, error) {
				return c.Add(context.Background(), "x", nil)
			},
			body: `{"job_id":"job_a2","status":"completed"}`, wantJobID: "job_a2",
			wantStatus: autogen.IngestionJobStatusCompleted,
		},
		{
			// C6: a conversation create returns the same handle shape.
			name: "add conversation returns a handle",
			create: func(c *SmriteaClient) (*IngestionJobHandle, error) {
				return c.AddConversation(context.Background(), []*Message{NewMessage("u1", "user", "hi")}, nil)
			},
			body: `{"job_id":"job_c1","status":"processing"}`, wantJobID: "job_c1",
			wantStatus: autogen.IngestionJobStatusProcessing,
		},
	}

	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusAccepted, []byte(tc.body))
			}), 0)

			got, err := tc.create(client)
			if err != nil {
				t.Fatalf("create: unexpected error: %v", err)
			}
			if got.GetJobId() != tc.wantJobID {
				t.Errorf("JobID = %q, want %q", got.GetJobId(), tc.wantJobID)
			}
			if got.GetStatus() != tc.wantStatus {
				t.Errorf("Status = %q, want %q", got.GetStatus(), tc.wantStatus)
			}
		})
	}
}

// TestGetIngestionJob_WireShape verifies the get-job view decodes Document, Result, Error and
// Retryable from the wire JSON.
func TestGetIngestionJob_WireShape(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		wantStatus    autogen.IngestionJobStatus
		wantDocKind   string
		wantMemory    string
		wantError     string
		wantRetryable bool
	}{
		{
			// C6: a completed job carries the document and the result.
			name: "completed job has document and result",
			body: `{"job_id":"job_1","document_id":"doc_1","status":"completed",` +
				`"document":{"document_id":"doc_1","kind":"document"},` +
				`"result":{"memories":[{"id":"mem_1","content":"kept"}],"facts_extracted":1}}`,
			wantStatus: autogen.IngestionJobStatusCompleted, wantDocKind: "document", wantMemory: "kept",
		},
		{
			// C6: a failed job carries the error text and the retryable flag, and no result.
			name: "failed job has error and retryable",
			body: `{"job_id":"job_2","document_id":"doc_2","status":"failed",` +
				`"error":"extraction failed","retryable":true}`,
			wantStatus: autogen.IngestionJobStatusFailed, wantError: "extraction failed", wantRetryable: true,
		},
	}

	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusOK, []byte(tc.body))
			}), 0)

			got, err := client.GetIngestionJob(context.Background(), "job_x")
			if err != nil {
				t.Fatalf("GetIngestionJob: unexpected error: %v", err)
			}
			if got.GetStatus() != tc.wantStatus {
				t.Errorf("Status = %q, want %q", got.GetStatus(), tc.wantStatus)
			}
			doc := got.GetDocument()
			if doc.GetKind() != tc.wantDocKind {
				t.Errorf("Document.Kind = %q, want %q", doc.GetKind(), tc.wantDocKind)
			}
			if tc.wantMemory != "" {
				res := got.GetResult()
				if len(res.Memories) != 1 || res.Memories[0].GetContent() != tc.wantMemory {
					t.Errorf("Result.Memories = %+v, want one memory %q", res.Memories, tc.wantMemory)
				}
			} else if got.HasResult() {
				t.Errorf("Result = %+v, want none", got.GetResult())
			}
			if got.GetError() != tc.wantError {
				t.Errorf("Error = %q, want %q", got.GetError(), tc.wantError)
			}
			if got.GetRetryable() != tc.wantRetryable {
				t.Errorf("Retryable = %v, want %v", got.GetRetryable(), tc.wantRetryable)
			}
		})
	}
}
