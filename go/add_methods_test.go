package smritea

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

// recordedRequest is what the recording handler saw for one request.
type recordedRequest struct {
	method string
	path   string
	header http.Header
	body   map[string]any
}

// recordingClient starts a server that records every request on the returned channel and
// answers with status and respond. The channel is buffered so the handler never blocks.
func recordingClient(t *testing.T, status int, respond []byte, maxRetries int) (*SmriteaClient, <-chan recordedRequest) {
	t.Helper()
	seen := make(chan recordedRequest, 8)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		seen <- recordedRequest{method: r.Method, path: r.URL.Path, header: r.Header.Clone(), body: body}
		writeJSON(w, status, respond)
	})
	return newTestClient(t, handler, maxRetries), seen
}

// onlyRequest returns the single request on seen, failing the test when there is none.
func onlyRequest(t *testing.T, seen <-chan recordedRequest) recordedRequest {
	t.Helper()
	select {
	case req := <-seen:
		return req
	default:
		t.Fatal("handler was not called")
		return recordedRequest{}
	}
}

// addMethodCall is one of the two methods that create content, bound to the path it must hit.
type addMethodCall struct {
	name    string
	path    string
	respond []byte
	call    func(c *SmriteaClient) error
}

// addMethodCalls lists Add and AddConversation with minimal valid arguments.
func addMethodCalls() []addMethodCall {
	return []addMethodCall{
		{
			name:    "Add",
			path:    pathDocuments,
			respond: docJSON("doc_1", "doc-1"),
			call: func(c *SmriteaClient) error {
				_, err := c.Add(context.Background(), "content", nil)
				return err
			},
		},
		{
			name:    "AddConversation",
			path:    pathCreate,
			respond: memJSON("mem-1", "content"),
			call: func(c *SmriteaClient) error {
				_, err := c.AddConversation(context.Background(), []*Message{NewMessage("u1", "user", "content")}, nil)
				return err
			},
		},
	}
}

func f32(v float32) *float32 { return &v }

// ---------------------------------------------------------------------------
// Add: request body
// ---------------------------------------------------------------------------

func TestAdd_RequestBody(t *testing.T) {
	tests := []struct {
		name string
		opts *AddOptions
		want map[string]any
	}{
		{
			name: "nil options send only content",
			opts: nil,
			want: map[string]any{"content": "the content"},
		},
		{
			name: "empty options send only content",
			opts: NewAddOptions(),
			want: map[string]any{"content": "the content"},
		},
		{
			name: "document identifier goes into scope",
			opts: NewAddOptions().WithDocumentIdentifier("handbook-2026"),
			want: map[string]any{
				"content": "the content",
				"scope":   map[string]any{"document_identifier": "handbook-2026"},
			},
		},
		{
			name: "metadata",
			opts: NewAddOptions().WithMetadata(map[string]any{"team": "core", "rev": float64(3)}),
			want: map[string]any{
				"content":  "the content",
				"metadata": map[string]any{"team": "core", "rev": float64(3)},
			},
		},
		{
			name: "importance only",
			opts: NewAddOptions().WithRelativeStanding(NewRelativeStanding().WithImportance(0.5)),
			want: map[string]any{
				"content":           "the content",
				"relative_standing": map[string]any{"importance": 0.5},
			},
		},
		{
			name: "decay none",
			opts: NewAddOptions().WithRelativeStanding(NewRelativeStanding().WithDecay(NewNoDecay())),
			want: map[string]any{
				"content":           "the content",
				"relative_standing": map[string]any{"decay": map[string]any{"function": "none"}},
			},
		},
		{
			name: "decay exponential maps rate_per_day",
			opts: NewAddOptions().WithRelativeStanding(
				NewRelativeStanding().WithImportance(0.5).WithDecay(NewExponentialDecay(0.25))),
			want: map[string]any{
				"content": "the content",
				"relative_standing": map[string]any{
					"importance": 0.5,
					"decay":      map[string]any{"function": "exponential", "rate_per_day": 0.25},
				},
			},
		},
		{
			name: "decay linear maps zero_after_days",
			opts: NewAddOptions().WithRelativeStanding(
				NewRelativeStanding().WithDecay(NewLinearDecay(30))),
			want: map[string]any{
				"content": "the content",
				"relative_standing": map[string]any{
					"decay": map[string]any{"function": "linear", "zero_after_days": float64(30)},
				},
			},
		},
		{
			name: "decay gaussian maps scale_days",
			opts: NewAddOptions().WithRelativeStanding(
				NewRelativeStanding().WithDecay(NewGaussianDecay(2))),
			want: map[string]any{
				"content": "the content",
				"relative_standing": map[string]any{
					"decay": map[string]any{"function": "gaussian", "scale_days": float64(2)},
				},
			},
		},
		{
			name: "identifier, metadata and relative standing together",
			opts: NewAddOptions().
				WithDocumentIdentifier("doc-x").
				WithMetadata(map[string]any{"k": "v"}).
				WithRelativeStanding(NewRelativeStanding().WithImportance(0.5)),
			want: map[string]any{
				"content":           "the content",
				"scope":             map[string]any{"document_identifier": "doc-x"},
				"metadata":          map[string]any{"k": "v"},
				"relative_standing": map[string]any{"importance": 0.5},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, seen := recordingClient(t, http.StatusOK, docJSON("doc_1", "doc-x"), 1)

			if _, err := client.Add(context.Background(), "the content", tc.opts); err != nil {
				t.Fatalf("Add: unexpected error: %v", err)
			}

			req := onlyRequest(t, seen)
			if req.method != http.MethodPost || req.path != pathDocuments {
				t.Errorf("request = %s %s, want POST %s", req.method, req.path, pathDocuments)
			}
			if !reflect.DeepEqual(req.body, tc.want) {
				t.Errorf("request body = %v, want %v", req.body, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// AddConversation: request body
// ---------------------------------------------------------------------------

func TestAddConversation_RequestBody(t *testing.T) {
	tests := []struct {
		name     string
		messages []*Message
		opts     *AddConversationOptions
		want     map[string]any
	}{
		{
			name:     "one message, nil options",
			messages: []*Message{NewMessage("u1", "user", "hello")},
			want: map[string]any{
				"messages": []any{
					map[string]any{"actor_id": "u1", "actor_type": "user", "content": "hello"},
				},
			},
		},
		{
			name: "several messages keep their order and speakers",
			messages: []*Message{
				NewMessage("u1", "user", "I moved to Pune"),
				NewMessage("a1", "agent", "Noted").WithActorName("Assistant"),
				NewMessage("s1", "system", "Session ended"),
			},
			opts: NewAddConversationOptions(),
			want: map[string]any{
				"messages": []any{
					map[string]any{"actor_id": "u1", "actor_type": "user", "content": "I moved to Pune"},
					map[string]any{"actor_id": "a1", "actor_type": "agent", "content": "Noted", "actor_name": "Assistant"},
					map[string]any{"actor_id": "s1", "actor_type": "system", "content": "Session ended"},
				},
			},
		},
		{
			name: "event_occurred_at passes through unchanged",
			messages: []*Message{
				NewMessage("u1", "user", "hello").WithEventOccurredAt("2026-05-20T18:05:00Z"),
				NewMessage("u1", "user", "again"),
			},
			want: map[string]any{
				"messages": []any{
					map[string]any{
						"actor_id": "u1", "actor_type": "user", "content": "hello",
						"event_occurred_at": "2026-05-20T18:05:00Z",
					},
					map[string]any{"actor_id": "u1", "actor_type": "user", "content": "again"},
				},
			},
		},
		{
			name:     "document identifier goes into scope",
			messages: []*Message{NewMessage("u1", "user", "hello")},
			opts:     NewAddConversationOptions().WithDocumentIdentifier("standup-2026-05-20"),
			want: map[string]any{
				"messages": []any{
					map[string]any{"actor_id": "u1", "actor_type": "user", "content": "hello"},
				},
				"scope": map[string]any{"document_identifier": "standup-2026-05-20"},
			},
		},
		{
			name:     "metadata and relative standing with decay",
			messages: []*Message{NewMessage("u1", "user", "hello")},
			opts: NewAddConversationOptions().
				WithMetadata(map[string]any{"channel": "chat"}).
				WithRelativeStanding(NewRelativeStanding().WithImportance(0.5).
					WithDecay(NewExponentialDecay(0.25))),
			want: map[string]any{
				"messages": []any{
					map[string]any{"actor_id": "u1", "actor_type": "user", "content": "hello"},
				},
				"metadata": map[string]any{"channel": "chat"},
				"relative_standing": map[string]any{
					"importance": 0.5,
					"decay":      map[string]any{"function": "exponential", "rate_per_day": 0.25},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, seen := recordingClient(t, http.StatusOK, memJSON("mem-1", "x"), 1)

			if _, err := client.AddConversation(context.Background(), tc.messages, tc.opts); err != nil {
				t.Fatalf("AddConversation: unexpected error: %v", err)
			}

			req := onlyRequest(t, seen)
			if req.method != http.MethodPost || req.path != pathCreate {
				t.Errorf("request = %s %s, want POST %s", req.method, req.path, pathCreate)
			}
			if !reflect.DeepEqual(req.body, tc.want) {
				t.Errorf("request body = %v, want %v", req.body, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// AddConversation: invalid messages are rejected before any network call
// ---------------------------------------------------------------------------

func TestAddConversation_InvalidMessagesRejectedWithoutRequest(t *testing.T) {
	tests := []struct {
		name     string
		messages []*Message
	}{
		{name: "nil slice", messages: nil},
		{name: "empty slice", messages: []*Message{}},
		{name: "nil element", messages: []*Message{nil}},
		{name: "nil element after a valid one", messages: []*Message{NewMessage("u1", "user", "hi"), nil}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				writeJSON(w, http.StatusOK, memJSON("mem-1", "x"))
			})
			client := newTestClient(t, handler, 1)

			res, err := client.AddConversation(context.Background(), tc.messages, nil)

			if res != nil {
				t.Errorf("result = %+v, want nil", res)
			}
			var badRequest *SmriteaBadRequestError
			if !errors.As(err, &badRequest) {
				t.Fatalf("expected *SmriteaBadRequestError, got %T: %v", err, err)
			}
			if badRequest.HTTPStatus != http.StatusBadRequest {
				t.Errorf("HTTPStatus = %d, want %d", badRequest.HTTPStatus, http.StatusBadRequest)
			}
			if badRequest.Code != ErrCodeInvalidMessages {
				t.Errorf("Code = %q, want %q", badRequest.Code, ErrCodeInvalidMessages)
			}
			if n := requests.Load(); n != 0 {
				t.Errorf("server received %d requests, want 0", n)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Both methods: X-App-ID header, retry, error mapping
// ---------------------------------------------------------------------------

func TestAddMethods_SendAppIDHeader(t *testing.T) {
	for _, m := range addMethodCalls() {
		t.Run(m.name, func(t *testing.T) {
			client, seen := recordingClient(t, http.StatusOK, m.respond, 1)

			if err := m.call(client); err != nil {
				t.Fatalf("%s: unexpected error: %v", m.name, err)
			}

			req := onlyRequest(t, seen)
			if req.path != m.path {
				t.Errorf("path = %q, want %q", req.path, m.path)
			}
			if got := req.header.Get("X-App-ID"); got != "app-test" {
				t.Errorf("X-App-ID = %q, want app-test", got)
			}
			if got := req.header.Get("X-API-Key"); got != "test-key" {
				t.Errorf("X-API-Key = %q, want test-key", got)
			}
			if _, inBody := req.body["app_id"]; inBody {
				t.Error("app_id must not be sent in the request body")
			}
		})
	}
}

func TestAddMethods_429ThenSuccessRetries(t *testing.T) {
	for _, m := range addMethodCalls() {
		t.Run(m.name, func(t *testing.T) {
			var calls atomic.Int32
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != m.path {
					http.Error(w, "unexpected path "+r.URL.Path, http.StatusBadRequest)
					return
				}
				if calls.Add(1) == 1 {
					// 90 % of a 1 s Retry-After keeps the test short.
					w.Header().Set("Retry-After", "1")
					writeJSON(w, http.StatusTooManyRequests, errJSON("rate limited"))
					return
				}
				writeJSON(w, http.StatusOK, m.respond)
			})
			client := newTestClient(t, handler, 2)

			if err := m.call(client); err != nil {
				t.Fatalf("%s: unexpected error after retry: %v", m.name, err)
			}
			if n := calls.Load(); n != 2 {
				t.Errorf("server received %d calls, want 2", n)
			}
		})
	}
}

func TestAddMethods_ErrorMapping(t *testing.T) {
	tests := []struct {
		name   string
		status int
		match  func(err error) bool
	}{
		{name: "400", status: http.StatusBadRequest, match: func(err error) bool {
			var e *SmriteaBadRequestError
			return errors.As(err, &e)
		}},
		{name: "401", status: http.StatusUnauthorized, match: func(err error) bool {
			var e *SmriteaUnauthorizedError
			return errors.As(err, &e)
		}},
		{name: "402", status: http.StatusPaymentRequired, match: func(err error) bool {
			var e *SmriteaPaymentRequiredError
			return errors.As(err, &e)
		}},
		{name: "403", status: http.StatusForbidden, match: func(err error) bool {
			var e *SmriteaForbiddenError
			return errors.As(err, &e)
		}},
		{name: "404", status: http.StatusNotFound, match: func(err error) bool {
			var e *SmriteaNotFoundError
			return errors.As(err, &e)
		}},
		{name: "409", status: http.StatusConflict, match: func(err error) bool {
			var e *SmriteaConflictError
			return errors.As(err, &e)
		}},
		{name: "422", status: http.StatusUnprocessableEntity, match: func(err error) bool {
			var e *SmriteaUnprocessableError
			return errors.As(err, &e)
		}},
		{name: "500", status: http.StatusInternalServerError, match: func(err error) bool {
			var e *SmriteaError
			return errors.As(err, &e)
		}},
	}

	for _, m := range addMethodCalls() {
		for _, tc := range tests {
			t.Run(m.name+"/"+tc.name, func(t *testing.T) {
				body := []byte(`{"message":"it failed","code":"SOME_CODE","request_id":"req-9"}`)
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					writeJSON(w, tc.status, body)
				}))
				t.Cleanup(srv.Close)
				client := NewClient(ClientConfig{APIKey: "test-key", AppID: "app-test", BaseURL: srv.URL, MaxRetries: Int(0)})

				err := m.call(client)

				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				if !tc.match(err) {
					t.Fatalf("error type = %T, want the type for HTTP %d", err, tc.status)
				}
				base, ok := baseSmriteaErrorOf(err)
				if !ok {
					t.Fatalf("no base *SmriteaError in chain: %T: %v", err, err)
				}
				if base.HTTPStatus != tc.status || base.Code != "SOME_CODE" || base.Message != "it failed" || base.RequestID != "req-9" {
					t.Errorf("error = {status %d, code %q, message %q, request id %q}, want {%d, SOME_CODE, it failed, req-9}",
						base.HTTPStatus, base.Code, base.Message, base.RequestID, tc.status)
				}
			})
		}
	}
}

// ---------------------------------------------------------------------------
// toRelativeStandingConfig
// ---------------------------------------------------------------------------

func TestToRelativeStandingConfig(t *testing.T) {
	tests := []struct {
		name string
		in   *RelativeStanding
		want map[string]any // nil: the result must be nil
	}{
		{name: "nil maps to nil", in: nil, want: nil},
		{name: "empty maps to empty object", in: NewRelativeStanding(), want: map[string]any{}},
		{
			name: "importance only",
			in:   &RelativeStanding{Importance: f32(0.5)},
			want: map[string]any{"importance": 0.5},
		},
		{
			name: "every decay parameter is mapped 1:1",
			in: &RelativeStanding{
				Decay: &Decay{Function: "exponential", RatePerDay: f32(0.25), ScaleDays: f32(2), ZeroAfterDays: f32(30)},
			},
			want: map[string]any{"decay": map[string]any{
				"function": "exponential", "rate_per_day": 0.25, "scale_days": float64(2), "zero_after_days": float64(30),
			}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := toRelativeStandingConfig(tc.in)
			if tc.want == nil {
				if got != nil {
					t.Fatalf("got %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("got nil, want a config")
			}
			raw, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var gotMap map[string]any
			if err := json.Unmarshal(raw, &gotMap); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if !reflect.DeepEqual(gotMap, tc.want) {
				t.Errorf("got %v, want %v", gotMap, tc.want)
			}
		})
	}
}
