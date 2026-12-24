package smritea

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/SmrutAI/smritea-sdk/go/internal/autogen"
)

const pathIngestionJobs = "/api/v1/sdk/ingestion-jobs/"

// jobViewJSON serialises a PublicIngestionJobView using the autogen struct.
func jobViewJSON(t *testing.T, view *autogen.PublicIngestionJobView) []byte {
	t.Helper()
	b, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal job view: %v", err)
	}
	return b
}

// completedResult builds a completed-job result with one memory of the given content.
func completedResult(memoryID, content string) *autogen.CreateMemoryResponse {
	return &autogen.CreateMemoryResponse{
		Memories:       []autogen.MemoryResponse{{Id: strPtr(memoryID), Content: strPtr(content)}},
		ExplicitSkip:   boolPtr(false),
		FactsExtracted: int32Ptr(3),
		SkippedCount:   int32Ptr(1),
		UpdatedCount:   int32Ptr(2),
	}
}

func boolPtr(b bool) *bool { return &b }

func int32Ptr(n int32) *int32 { return &n }

// wantJob is the expected content of a returned job view.
type wantJob struct {
	status         autogen.IngestionJobStatus
	documentID     string
	hasResult      bool
	memoryContent  string
	factsExtracted int32
	skippedCount   int32
	updatedCount   int32
	explicitSkip   bool
	documentKind   string
	hasDocument    bool
	errMessage     string
	retryable      bool
}

// checkJob asserts every field of got that wantJob describes.
func checkJob(t *testing.T, got *PublicIngestionJobView, want *wantJob) {
	t.Helper()
	if got == nil {
		t.Fatal("GetIngestionJob returned a nil view with a nil error")
	}
	if got.GetStatus() != want.status {
		t.Errorf("status = %q, want %q", got.GetStatus(), want.status)
	}
	if got.GetDocumentId() != want.documentID {
		t.Errorf("document_id = %q, want %q", got.GetDocumentId(), want.documentID)
	}
	if got.HasResult() != want.hasResult {
		t.Fatalf("HasResult = %v, want %v", got.HasResult(), want.hasResult)
	}
	if want.hasResult {
		res := got.GetResult()
		if len(res.Memories) != 1 || res.Memories[0].GetContent() != want.memoryContent {
			t.Errorf("memories = %+v, want one memory with content %q", res.Memories, want.memoryContent)
		}
		if res.GetFactsExtracted() != want.factsExtracted {
			t.Errorf("facts_extracted = %d, want %d", res.GetFactsExtracted(), want.factsExtracted)
		}
		if res.GetSkippedCount() != want.skippedCount {
			t.Errorf("skipped_count = %d, want %d", res.GetSkippedCount(), want.skippedCount)
		}
		if res.GetUpdatedCount() != want.updatedCount {
			t.Errorf("updated_count = %d, want %d", res.GetUpdatedCount(), want.updatedCount)
		}
		if res.GetExplicitSkip() != want.explicitSkip {
			t.Errorf("explicit_skip = %v, want %v", res.GetExplicitSkip(), want.explicitSkip)
		}
	}
	if got.HasDocument() != want.hasDocument {
		t.Fatalf("HasDocument = %v, want %v", got.HasDocument(), want.hasDocument)
	}
	if want.hasDocument {
		doc := got.GetDocument()
		if doc.GetKind() != want.documentKind {
			t.Errorf("document kind = %q, want %q", doc.GetKind(), want.documentKind)
		}
	}
	if got.GetError() != want.errMessage {
		t.Errorf("error = %q, want %q", got.GetError(), want.errMessage)
	}
	if got.GetRetryable() != want.retryable {
		t.Errorf("retryable = %v, want %v", got.GetRetryable(), want.retryable)
	}
}

// TestGetIngestionJob_States verifies that GetIngestionJob returns the job view of every
// status, for both document-kind and conversation-kind jobs, through the same method.
func TestGetIngestionJob_States(t *testing.T) {
	tests := []struct {
		name string
		view *autogen.PublicIngestionJobView
		want *wantJob
	}{
		{
			// A completed document job carries the full result and the saved document.
			name: "completed document job with result and document",
			view: &autogen.PublicIngestionJobView{
				JobId: "job_doc1", DocumentId: "doc_1", Status: autogen.IngestionJobStatusCompleted,
				Result:   completedResult("mem_1", "Alice is vegetarian"),
				Document: &autogen.DocumentView{DocumentId: strPtr("doc_1"), Kind: strPtr("document")},
			},
			want: &wantJob{
				status: autogen.IngestionJobStatusCompleted, documentID: "doc_1", hasResult: true,
				memoryContent: "Alice is vegetarian", factsExtracted: 3, skippedCount: 1, updatedCount: 2,
				hasDocument: true, documentKind: "document",
			},
		},
		{
			// A completed conversation job is read by the same method and has the same shape.
			name: "completed conversation job with result and document",
			view: &autogen.PublicIngestionJobView{
				JobId: "job_conv1", DocumentId: "doc_2", Status: autogen.IngestionJobStatusCompleted,
				Result:   completedResult("mem_2", "Bob moved to Pune"),
				Document: &autogen.DocumentView{DocumentId: strPtr("doc_2"), Kind: strPtr("conversation")},
			},
			want: &wantJob{
				status: autogen.IngestionJobStatusCompleted, documentID: "doc_2", hasResult: true,
				memoryContent: "Bob moved to Pune", factsExtracted: 3, skippedCount: 1, updatedCount: 2,
				hasDocument: true, documentKind: "conversation",
			},
		},
		{
			// A completed job whose result says explicit_skip reports it.
			name: "completed job with explicit skip",
			view: &autogen.PublicIngestionJobView{
				JobId: "job_skip", DocumentId: "doc_3", Status: autogen.IngestionJobStatusCompleted,
				Result: &autogen.CreateMemoryResponse{
					Memories:     []autogen.MemoryResponse{{Content: strPtr("kept")}},
					ExplicitSkip: boolPtr(true),
				},
			},
			want: &wantJob{
				status: autogen.IngestionJobStatusCompleted, documentID: "doc_3", hasResult: true,
				memoryContent: "kept", explicitSkip: true,
			},
		},
		{
			// A queued job has no result, no document and no error.
			name: "queued job has no result",
			view: &autogen.PublicIngestionJobView{
				JobId: "job_q", DocumentId: "doc_4", Status: autogen.IngestionJobStatusQueued,
			},
			want: &wantJob{status: autogen.IngestionJobStatusQueued, documentID: "doc_4"},
		},
		{
			// A processing job has no result and no error.
			name: "processing job has no result",
			view: &autogen.PublicIngestionJobView{
				JobId: "job_p", DocumentId: "doc_5", Status: autogen.IngestionJobStatusProcessing,
			},
			want: &wantJob{status: autogen.IngestionJobStatusProcessing, documentID: "doc_5"},
		},
		{
			// A failed job carries the customer-safe error and the retryable flag, and no result.
			name: "failed job carries error and retryable, no result",
			view: &autogen.PublicIngestionJobView{
				JobId: "job_f", DocumentId: "doc_6", Status: autogen.IngestionJobStatusFailed,
				Error: strPtr("extraction failed"), Retryable: boolPtr(true),
			},
			want: &wantJob{
				status: autogen.IngestionJobStatusFailed, documentID: "doc_6",
				errMessage: "extraction failed", retryable: true,
			},
		},
	}

	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			body := jobViewJSON(t, tc.view)
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusOK, body)
			}), 0)

			got, err := client.GetIngestionJob(context.Background(), tc.view.JobId)
			if err != nil {
				t.Fatalf("GetIngestionJob: unexpected error: %v", err)
			}
			if got.GetJobId() != tc.view.JobId {
				t.Errorf("job_id = %q, want %q", got.GetJobId(), tc.view.JobId)
			}
			checkJob(t, got, tc.want)
		})
	}
}

// TestGetIngestionJob_Request verifies the request the method sends: GET, the job id in the path,
// the X-App-ID header, the API key header and the trace id header.
func TestGetIngestionJob_Request(t *testing.T) {
	tests := []struct {
		name       string
		jobID      string
		traceID    string
		wantPath   string
		wantTrace  string
		wantAppID  string
		wantAPIKey string
	}{
		{
			// The app id and API key come from the client config; no trace header is sent when unset.
			name: "app id and api key", jobID: "job_abc", wantPath: pathIngestionJobs + "job_abc",
			wantAppID: "app-test", wantAPIKey: "test-key",
		},
		{
			// A configured trace id is sent as X-Trace-ID.
			name: "trace id header", jobID: "job_abc", traceID: "trace-12345678",
			wantPath: pathIngestionJobs + "job_abc", wantTrace: "trace-12345678",
			wantAppID: "app-test", wantAPIKey: "test-key",
		},
	}

	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			seen := make(chan recordedRequest, 1)
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seen <- recordedRequest{method: r.Method, path: r.URL.Path, header: r.Header.Clone()}
				writeJSON(w, http.StatusOK, jobViewJSON(t, &autogen.PublicIngestionJobView{
					JobId: tc.jobID, DocumentId: "doc_1", Status: autogen.IngestionJobStatusQueued,
				}))
			})
			srv := httptest.NewServer(handler)
			t.Cleanup(srv.Close)
			client := NewClient(ClientConfig{
				APIKey: "test-key", AppID: "app-test", BaseURL: srv.URL, MaxRetries: Int(0), TraceID: tc.traceID,
			})

			if _, err := client.GetIngestionJob(context.Background(), tc.jobID); err != nil {
				t.Fatalf("GetIngestionJob: unexpected error: %v", err)
			}
			req := onlyRequest(t, seen)
			if req.method != http.MethodGet {
				t.Errorf("method = %s, want GET", req.method)
			}
			if req.path != tc.wantPath {
				t.Errorf("path = %q, want %q", req.path, tc.wantPath)
			}
			if got := req.header.Get("X-App-ID"); got != tc.wantAppID {
				t.Errorf("X-App-ID = %q, want %q", got, tc.wantAppID)
			}
			if got := req.header.Get("X-API-Key"); got != tc.wantAPIKey {
				t.Errorf("X-API-Key = %q, want %q", got, tc.wantAPIKey)
			}
			if got := req.header.Get("X-Trace-ID"); got != tc.wantTrace {
				t.Errorf("X-Trace-ID = %q, want %q", got, tc.wantTrace)
			}
		})
	}
}

// TestGetIngestionJob_Errors verifies that an error status maps to the typed SDK error, and
// that no view is returned.
func TestGetIngestionJob_Errors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		check  func(err error) error
	}{
		{
			// An unknown job id maps to the not-found error.
			name: "404 maps to SmriteaNotFoundError", status: http.StatusNotFound,
			check: func(err error) error {
				var target *SmriteaNotFoundError
				if !errors.As(err, &target) || target.HTTPStatus != http.StatusNotFound {
					return fmt.Errorf("want *SmriteaNotFoundError with HTTP 404, got %T: %v", err, err)
				}
				return nil
			},
		},
		{
			// A bad API key maps to the unauthorized error.
			name: "401 maps to SmriteaUnauthorizedError", status: http.StatusUnauthorized,
			check: func(err error) error {
				var target *SmriteaUnauthorizedError
				if !errors.As(err, &target) {
					return fmt.Errorf("want *SmriteaUnauthorizedError, got %T: %v", err, err)
				}
				return nil
			},
		},
		{
			// A server fault maps to the base error.
			name: "500 maps to SmriteaError", status: http.StatusInternalServerError,
			check: func(err error) error {
				var target *SmriteaError
				if !errors.As(err, &target) || target.HTTPStatus != http.StatusInternalServerError {
					return fmt.Errorf("want *SmriteaError with HTTP 500, got %T: %v", err, err)
				}
				return nil
			},
		},
	}

	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tc.status, errJSON("boom"))
			}), 0)

			got, err := client.GetIngestionJob(context.Background(), "job_x")
			if err == nil {
				t.Fatal("GetIngestionJob: expected an error, got nil")
			}
			if got != nil {
				t.Errorf("GetIngestionJob returned a view %+v with an error", got)
			}
			if checkErr := tc.check(err); checkErr != nil {
				t.Error(checkErr)
			}
		})
	}
}

// TestGetIngestionJob_Retry verifies the 429 retry behaviour matches the other calls: a 429
// is retried up to MaxRetries times, then succeeds or returns SmriteaTooManyRequestsError.
func TestGetIngestionJob_Retry(t *testing.T) {
	tests := []struct {
		name         string
		maxRetries   int
		failFirst    int32
		wantAttempts int32
		wantErr      bool
	}{
		{name: "429 once then success", maxRetries: 1, failFirst: 1, wantAttempts: 2},
		{name: "retries exhausted returns rate limit error", maxRetries: 1, failFirst: 5, wantAttempts: 2, wantErr: true},
		{name: "retries disabled sends one attempt", maxRetries: 0, failFirst: 5, wantAttempts: 1, wantErr: true},
	}

	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			var attempts atomic.Int32
			body := jobViewJSON(t, &autogen.PublicIngestionJobView{
				JobId: "job_r", DocumentId: "doc_r", Status: autogen.IngestionJobStatusQueued,
			})
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if attempts.Add(1) <= tc.failFirst {
					// Retry-After: 1 makes each retry sleep a fixed 900ms.
					w.Header().Set("Retry-After", "1")
					writeJSON(w, http.StatusTooManyRequests, errJSON("rate limited"))
					return
				}
				writeJSON(w, http.StatusOK, body)
			}), tc.maxRetries)

			got, err := client.GetIngestionJob(context.Background(), "job_r")
			if tc.wantErr {
				var rlErr *SmriteaTooManyRequestsError
				if !errors.As(err, &rlErr) {
					t.Fatalf("want *SmriteaTooManyRequestsError, got %T: %v", err, err)
				}
			} else if err != nil || got.GetJobId() != "job_r" {
				t.Fatalf("want job_r and no error, got %+v, %v", got, err)
			}
			if n := attempts.Load(); n != tc.wantAttempts {
				t.Errorf("server received %d attempts, want %d", n, tc.wantAttempts)
			}
		})
	}
}

// TestGetIngestionJob_InvalidTraceID verifies the method returns the constructor's trace id
// error and sends no request, like every other method.
func TestGetIngestionJob_InvalidTraceID(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeJSON(w, http.StatusOK, []byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	client := NewClient(ClientConfig{APIKey: "k", AppID: "a", BaseURL: srv.URL, TraceID: "bad id"})

	got, err := client.GetIngestionJob(context.Background(), "job_x")
	var badReq *SmriteaBadRequestError
	if !errors.As(err, &badReq) || badReq.Code != ErrCodeInvalidTraceID {
		t.Fatalf("want *SmriteaBadRequestError with code %s, got %T: %v", ErrCodeInvalidTraceID, err, err)
	}
	if got != nil {
		t.Errorf("got a view %+v with an error", got)
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("server received %d requests, want 0", n)
	}
}
