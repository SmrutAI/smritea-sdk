package smritea

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

// decodeBody decodes the JSON body of an outbound request into a generic map.
// It reports decode failures through t.Errorf, which is safe to call from the handler goroutine.
func decodeBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Errorf("decode request body: %v", err)
	}
	return body
}

func float32Ptr(v float32) *float32 { return &v }

func TestDecayConstructors(t *testing.T) {
	tests := []struct {
		name string
		got  *Decay
		want Decay
	}{
		{
			name: "none",
			got:  NewNoDecay(),
			want: Decay{Function: DecayNone},
		},
		{
			name: "exponential sets RatePerDay only",
			got:  NewExponentialDecay(0.1),
			want: Decay{Function: DecayExponential, RatePerDay: float32Ptr(0.1)},
		},
		{
			name: "linear sets ZeroAfterDays only",
			got:  NewLinearDecay(30),
			want: Decay{Function: DecayLinear, ZeroAfterDays: float32Ptr(30)},
		},
		{
			name: "gaussian sets ScaleDays only",
			got:  NewGaussianDecay(90),
			want: Decay{Function: DecayGaussian, ScaleDays: float32Ptr(90)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !reflect.DeepEqual(*tt.got, tt.want) {
				t.Errorf("got %+v, want %+v", *tt.got, tt.want)
			}
		})
	}
}

// TestAdd_RelativeStanding_SendsOnlyTheParameterOfItsFunction checks the wire shape
// {"importance", "decay": {"function", ...}} for every decay function.
func TestAdd_RelativeStanding_SendsOnlyTheParameterOfItsFunction(t *testing.T) {
	tests := []struct {
		name string
		rs   *RelativeStanding
		// want is the expected relative_standing object. nil means the key must be absent.
		want map[string]any
	}{
		{
			name: "no relative standing sends no key",
			rs:   nil,
			want: nil,
		},
		{
			name: "importance only sends no decay",
			rs:   NewRelativeStanding().WithImportance(0.5),
			want: map[string]any{"importance": 0.5},
		},
		{
			name: "no decay",
			rs:   NewRelativeStanding().WithImportance(0.8).WithDecay(NewNoDecay()),
			want: map[string]any{
				"importance": 0.8,
				"decay":      map[string]any{"function": "none"},
			},
		},
		{
			name: "exponential sends rate_per_day",
			rs:   NewRelativeStanding().WithDecay(NewExponentialDecay(0.1)),
			want: map[string]any{
				"decay": map[string]any{"function": "exponential", "rate_per_day": 0.1},
			},
		},
		{
			name: "linear sends zero_after_days",
			rs:   NewRelativeStanding().WithImportance(1).WithDecay(NewLinearDecay(30)),
			want: map[string]any{
				"importance": 1.0,
				"decay":      map[string]any{"function": "linear", "zero_after_days": 30.0},
			},
		},
		{
			name: "gaussian sends scale_days",
			rs:   NewRelativeStanding().WithDecay(NewGaussianDecay(90)),
			want: map[string]any{
				"decay": map[string]any{"function": "gaussian", "scale_days": 90.0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body := decodeBody(t, r)
				got, present := body["relative_standing"]
				switch {
				case tt.want == nil && present:
					t.Errorf("relative_standing sent: %v, want no key", got)
				case tt.want != nil && !reflect.DeepEqual(got, tt.want):
					t.Errorf("relative_standing = %v, want %v", got, tt.want)
				}
				writeJSON(w, http.StatusOK, memJSON("mem-rs", "content"))
			})
			client := newTestClient(t, handler, 0)

			_, err := client.Add(context.Background(), "content",
				NewAddOptions().WithRelativeStanding(tt.rs))
			if err != nil {
				t.Fatalf("Add: unexpected error: %v", err)
			}
		})
	}
}

// An invalid decay is rejected locally before any request; see TestAdd_InvalidDecay_RejectedWithoutRequest.
