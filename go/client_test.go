package smritea

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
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

// memJSON serialises a minimal CreateMemoryResponse using the autogen struct.
// Use this for AddConversation endpoint responses (POST /memories).
func memJSON(id, content string) []byte {
	appID := "app-test"
	resp := autogen.CreateMemoryResponse{
		Memories: []autogen.MemoryResponse{
			{Id: &id, Content: &content, AppId: &appID},
		},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		panic(fmt.Sprintf("memJSON: %v", err))
	}
	return b
}

// docJSON serialises a minimal DocumentCreateResponse using the autogen struct.
// Use this for Add endpoint responses (POST /documents).
func docJSON(documentID, identifier string) []byte {
	kind := "document"
	state := "completed"
	resp := autogen.DocumentCreateResponse{
		Document: &autogen.DocumentView{
			DocumentId:         &documentID,
			DocumentIdentifier: &identifier,
			Kind:               &kind,
			State:              &state,
		},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		panic(fmt.Sprintf("docJSON: %v", err))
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
		writeJSON(w, http.StatusOK, docJSON("doc_1", "hello-world"))
	})
	client := newTestClient(t, handler, 1)

	res, err := client.Add(context.Background(), "hello world", nil)
	if err != nil {
		t.Fatalf("Add: unexpected error: %v", err)
	}
	doc := res.Document
	if doc == nil {
		t.Fatal("Add: Document is nil")
	}
	if doc.GetDocumentId() != "doc_1" || doc.GetDocumentIdentifier() != "hello-world" {
		t.Errorf("Add: got document %+v, want doc_1 / hello-world", doc)
	}
	if doc.GetKind() != "document" || doc.GetState() != "completed" {
		t.Errorf("Add: got kind=%q state=%q, want document / completed", doc.GetKind(), doc.GetState())
	}
}

func TestAddConversation_Success(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != pathCreate {
			http.Error(w, "unexpected", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, memJSON("mem-1", "hello world"))
	})
	client := newTestClient(t, handler, 1)

	res, err := client.AddConversation(context.Background(), []*Message{NewMessage("u1", "user", "hello world")}, nil)
	if err != nil {
		t.Fatalf("AddConversation: unexpected error: %v", err)
	}
	mems := res.GetMemories()
	if len(mems) != 1 || mems[0].GetId() != "mem-1" {
		t.Errorf("AddConversation: got %+v, want one memory mem-1", res)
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
		writeJSON(w, http.StatusOK, docJSON("doc_ok", "ok"))
	})
	client := newTestClient(t, handler, 2)

	res, err := client.Add(context.Background(), "x", nil)
	if err != nil {
		t.Fatalf("Add retry-then-success: unexpected error: %v", err)
	}
	if got := res.Document.GetDocumentId(); got != "doc_ok" {
		t.Errorf("Add retry-then-success: got document id %q, want doc_ok", got)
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
