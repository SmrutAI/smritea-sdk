package smritea

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// The SDK keeps every time input and output as the canonical Instant text it received. These tests
// assert byte-for-byte equality, so no parsing, reformatting or time zone conversion can hide.

func TestAddConversation_EventOccurredAt_SentAsCanonicalText(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{name: "midnight UTC", in: "2026-06-01T00:00:00Z"},
		{name: "end of day", in: "2026-12-31T23:59:59Z"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body := decodeBody(t, r)
				var got any
				msgs, isList := body["messages"].([]any)
				if isList && len(msgs) == 1 {
					if msg, isObject := msgs[0].(map[string]any); isObject {
						got = msg["event_occurred_at"]
					}
				}
				if got != tt.in {
					t.Errorf("messages[0].event_occurred_at = %v, want %q", got, tt.in)
				}
				writeJSON(w, http.StatusOK, memJSON("mem-instant", "content"))
			})
			client := newTestClient(t, handler, 0)

			_, err := client.AddConversation(context.Background(),
				[]*Message{NewMessage("u1", "user", "content").WithEventOccurredAt(tt.in)}, nil)
			if err != nil {
				t.Fatalf("AddConversation: unexpected error: %v", err)
			}
		})
	}
}

func TestSearch_TimeFilter_SentAsCanonicalText(t *testing.T) {
	tests := []struct {
		name  string
		field string
		opts  *SearchOptions
		value string
	}{
		{
			name:  "from_time",
			field: "from_time",
			opts:  NewSearchOptions().WithFromTime("2026-06-01T00:00:00Z"),
			value: "2026-06-01T00:00:00Z",
		},
		{
			name:  "to_time",
			field: "to_time",
			opts:  NewSearchOptions().WithToTime("2026-12-31T23:59:59Z"),
			value: "2026-12-31T23:59:59Z",
		},
		{
			name:  "valid_at",
			field: "valid_at",
			opts:  NewSearchOptions().WithValidAt("2026-06-15T12:00:00Z"),
			value: "2026-06-15T12:00:00Z",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body := decodeBody(t, r)
				if got := body[tt.field]; got != tt.value {
					t.Errorf("%s = %v, want %q", tt.field, got, tt.value)
				}
				writeJSON(w, http.StatusOK, []byte(`{"memories":[]}`))
			})
			client := newTestClient(t, handler, 0)

			if _, err := client.Search(context.Background(), "query", tt.opts); err != nil {
				t.Fatalf("Search: unexpected error: %v", err)
			}
		})
	}
}

// TestGet_ActiveFields_RoundTripCanonicalText checks the Memory response fields. A nil
// active_from is a Timeless start; a nil active_to means the Validity window is still open.
func TestGet_ActiveFields_RoundTripCanonicalText(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantFrom    *string
		wantTo      *string
		wantCreated *string
		wantUpdated *string
	}{
		{
			name:        "both bounds set",
			body:        `{"id":"mem-1","content":"c","active_from":"2026-06-01T00:00:00Z","active_to":"2027-06-01T00:00:00Z","created_at":"2026-06-01T09:00:00Z","updated_at":"2026-06-02T10:30:00Z"}`,
			wantFrom:    strPtr("2026-06-01T00:00:00Z"),
			wantTo:      strPtr("2027-06-01T00:00:00Z"),
			wantCreated: strPtr("2026-06-01T09:00:00Z"),
			wantUpdated: strPtr("2026-06-02T10:30:00Z"),
		},
		{
			name:        "open Validity window with no end",
			body:        `{"id":"mem-1","content":"c","active_from":"2026-06-01T00:00:00Z"}`,
			wantFrom:    strPtr("2026-06-01T00:00:00Z"),
			wantTo:      nil,
			wantCreated: nil,
			wantUpdated: nil,
		},
		{
			name:        "Timeless start with no bounds",
			body:        `{"id":"mem-1","content":"c"}`,
			wantFrom:    nil,
			wantTo:      nil,
			wantCreated: nil,
			wantUpdated: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusOK, []byte(tt.body))
			})
			client := newTestClient(t, handler, 0)

			mem, err := client.Get(context.Background(), "mem-1")
			if err != nil {
				t.Fatalf("Get: unexpected error: %v", err)
			}
			assertStringPtr(t, "ActiveFrom", mem.ActiveFrom, tt.wantFrom)
			assertStringPtr(t, "ActiveTo", mem.ActiveTo, tt.wantTo)
			assertStringPtr(t, "CreatedAt", mem.CreatedAt, tt.wantCreated)
			assertStringPtr(t, "UpdatedAt", mem.UpdatedAt, tt.wantUpdated)
		})
	}
}

// TestSearch_ResultActiveFields_RoundTripCanonicalText checks the active_from and active_to fields of
// each search result, which the API nests under "memory".
func TestSearch_ResultActiveFields_RoundTripCanonicalText(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantFrom *string
		wantTo   *string
	}{
		{
			name:     "both bounds set",
			body:     `{"memories":[{"memory":{"id":"mem-1","content":"c","active_from":"2026-06-01T00:00:00Z","active_to":"2026-07-01T00:00:00Z"},"score":0.9}]}`,
			wantFrom: strPtr("2026-06-01T00:00:00Z"),
			wantTo:   strPtr("2026-07-01T00:00:00Z"),
		},
		{
			name:     "Timeless start and open end",
			body:     `{"memories":[{"memory":{"id":"mem-1","content":"c"},"score":0.4}]}`,
			wantFrom: nil,
			wantTo:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusOK, []byte(tt.body))
			})
			client := newTestClient(t, handler, 0)

			results, err := client.Search(context.Background(), "query", nil)
			if err != nil {
				t.Fatalf("Search: unexpected error: %v", err)
			}
			if len(results) != 1 || results[0].Memory == nil {
				t.Fatalf("Search: got %d results, want 1 with a memory", len(results))
			}
			assertStringPtr(t, "Memory.ActiveFrom", results[0].Memory.ActiveFrom, tt.wantFrom)
			assertStringPtr(t, "Memory.ActiveTo", results[0].Memory.ActiveTo, tt.wantTo)
		})
	}
}

// TestInvalidInstant_MapsToBadRequestWithCode covers a time input the server rejects with
// INVALID_INSTANT. Each input is sent to the server, which returns the 400.
func TestInvalidInstant_MapsToBadRequestWithCode(t *testing.T) {
	const serverBody = `{"message":"time value is not a valid Instant","code":"INVALID_INSTANT"}`

	tests := []struct {
		name string
		call func(client *SmriteaClient) error
	}{
		{
			name: "EventOccurredAt on AddConversation",
			call: func(client *SmriteaClient) error {
				_, err := client.AddConversation(context.Background(),
					[]*Message{NewMessage("u1", "user", "content").WithEventOccurredAt("2026-06-01 10:00")}, nil)
				return err
			},
		},
		{
			name: "FromTime on Search",
			call: func(client *SmriteaClient) error {
				_, err := client.Search(context.Background(), "query",
					NewSearchOptions().WithFromTime("yesterday"))
				return err
			},
		},
		{
			name: "ToTime on Search",
			call: func(client *SmriteaClient) error {
				_, err := client.Search(context.Background(), "query",
					NewSearchOptions().WithToTime("2026-06-01T10:00:00+05:30"))
				return err
			},
		},
		{
			name: "ValidAt on Search",
			call: func(client *SmriteaClient) error {
				_, err := client.Search(context.Background(), "query",
					NewSearchOptions().WithValidAt("1717200000"))
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusBadRequest, []byte(serverBody))
			})
			client := newTestClient(t, handler, 0)

			err := tt.call(client)

			var badRequest *SmriteaBadRequestError
			if !errors.As(err, &badRequest) {
				t.Fatalf("got %T (%v), want *SmriteaBadRequestError", err, err)
			}
			if badRequest.Code != ErrCodeInvalidInstant {
				t.Errorf("Code = %q, want %q", badRequest.Code, ErrCodeInvalidInstant)
			}
			if badRequest.HTTPStatus != http.StatusBadRequest {
				t.Errorf("HTTPStatus = %d, want 400", badRequest.HTTPStatus)
			}
		})
	}
}

// assertStringPtr fails the test unless got and want are both nil, or both point to equal strings.
func assertStringPtr(t *testing.T, field string, got, want *string) {
	t.Helper()
	switch {
	case got == nil && want == nil:
		return
	case got == nil || want == nil:
		t.Errorf("%s = %v, want %v", field, derefOrNil(got), derefOrNil(want))
	case *got != *want:
		t.Errorf("%s = %q, want %q", field, *got, *want)
	}
}

// derefOrNil renders a *string for a failure message.
func derefOrNil(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}
