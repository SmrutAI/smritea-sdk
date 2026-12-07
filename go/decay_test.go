package smritea

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// invalidDecayCases lists every decay that validateDecay and Add must reject. wantMessage is a
// fragment that names the rule that failed.
var invalidDecayCases = []struct {
	name        string
	decay       *Decay
	wantMessage string
}{
	{
		name:        "missing function",
		decay:       &Decay{},
		wantMessage: "function is required",
	},
	{
		name:        "unknown function",
		decay:       &Decay{Function: "fast"},
		wantMessage: `unknown decay function "fast"`,
	},
	{
		name:        "wrong-case function",
		decay:       &Decay{Function: "Exponential", RatePerDay: float32Ptr(0.1)},
		wantMessage: `unknown decay function "Exponential"`,
	},
	{
		name:        "exponential without rate_per_day",
		decay:       &Decay{Function: DecayExponential},
		wantMessage: "requires rate_per_day",
	},
	{
		name:        "exponential with zero rate_per_day",
		decay:       &Decay{Function: DecayExponential, RatePerDay: float32Ptr(0)},
		wantMessage: "requires rate_per_day",
	},
	{
		name:        "exponential with negative rate_per_day",
		decay:       &Decay{Function: DecayExponential, RatePerDay: float32Ptr(-1)},
		wantMessage: "requires rate_per_day",
	},
	{
		name:        "exponential with NaN rate_per_day",
		decay:       &Decay{Function: DecayExponential, RatePerDay: float32Ptr(float32(math.NaN()))},
		wantMessage: "requires rate_per_day",
	},
	{
		name:        "exponential with infinite rate_per_day",
		decay:       &Decay{Function: DecayExponential, RatePerDay: float32Ptr(float32(math.Inf(1)))},
		wantMessage: "requires rate_per_day",
	},
	{
		name:        "exponential with foreign zero_after_days",
		decay:       &Decay{Function: DecayExponential, RatePerDay: float32Ptr(0.1), ZeroAfterDays: float32Ptr(5)},
		wantMessage: "does not take the parameter zero_after_days",
	},
	{
		name:        "exponential with foreign scale_days",
		decay:       &Decay{Function: DecayExponential, RatePerDay: float32Ptr(0.1), ScaleDays: float32Ptr(5)},
		wantMessage: "does not take the parameter scale_days",
	},
	{
		name:        "exponential with only a foreign parameter",
		decay:       &Decay{Function: DecayExponential, ZeroAfterDays: float32Ptr(5)},
		wantMessage: "requires rate_per_day",
	},
	{
		name:        "linear without zero_after_days",
		decay:       &Decay{Function: DecayLinear},
		wantMessage: "requires zero_after_days",
	},
	{
		name:        "linear with zero zero_after_days",
		decay:       &Decay{Function: DecayLinear, ZeroAfterDays: float32Ptr(0)},
		wantMessage: "requires zero_after_days",
	},
	{
		name:        "linear with negative zero_after_days",
		decay:       &Decay{Function: DecayLinear, ZeroAfterDays: float32Ptr(-30)},
		wantMessage: "requires zero_after_days",
	},
	{
		name:        "linear with NaN zero_after_days",
		decay:       &Decay{Function: DecayLinear, ZeroAfterDays: float32Ptr(float32(math.NaN()))},
		wantMessage: "requires zero_after_days",
	},
	{
		name:        "linear with infinite zero_after_days",
		decay:       &Decay{Function: DecayLinear, ZeroAfterDays: float32Ptr(float32(math.Inf(1)))},
		wantMessage: "requires zero_after_days",
	},
	{
		name:        "linear with foreign rate_per_day",
		decay:       &Decay{Function: DecayLinear, ZeroAfterDays: float32Ptr(90), RatePerDay: float32Ptr(0.1)},
		wantMessage: "does not take the parameter rate_per_day",
	},
	{
		name:        "linear with foreign scale_days",
		decay:       &Decay{Function: DecayLinear, ZeroAfterDays: float32Ptr(90), ScaleDays: float32Ptr(3)},
		wantMessage: "does not take the parameter scale_days",
	},
	{
		name:        "gaussian without scale_days",
		decay:       &Decay{Function: DecayGaussian},
		wantMessage: "requires scale_days",
	},
	{
		name:        "gaussian with zero scale_days",
		decay:       &Decay{Function: DecayGaussian, ScaleDays: float32Ptr(0)},
		wantMessage: "requires scale_days",
	},
	{
		name:        "gaussian with negative scale_days",
		decay:       &Decay{Function: DecayGaussian, ScaleDays: float32Ptr(-2)},
		wantMessage: "requires scale_days",
	},
	{
		name:        "gaussian with NaN scale_days",
		decay:       &Decay{Function: DecayGaussian, ScaleDays: float32Ptr(float32(math.NaN()))},
		wantMessage: "requires scale_days",
	},
	{
		name:        "gaussian with infinite scale_days",
		decay:       &Decay{Function: DecayGaussian, ScaleDays: float32Ptr(float32(math.Inf(1)))},
		wantMessage: "requires scale_days",
	},
	{
		name:        "gaussian with foreign rate_per_day",
		decay:       &Decay{Function: DecayGaussian, ScaleDays: float32Ptr(30), RatePerDay: float32Ptr(0.1)},
		wantMessage: "does not take the parameter rate_per_day",
	},
	{
		name:        "gaussian with foreign zero_after_days",
		decay:       &Decay{Function: DecayGaussian, ScaleDays: float32Ptr(30), ZeroAfterDays: float32Ptr(90)},
		wantMessage: "does not take the parameter zero_after_days",
	},
	{
		name:        "none with rate_per_day",
		decay:       &Decay{Function: DecayNone, RatePerDay: float32Ptr(0.1)},
		wantMessage: "does not take the parameter rate_per_day",
	},
	{
		name:        "none with zero_after_days",
		decay:       &Decay{Function: DecayNone, ZeroAfterDays: float32Ptr(90)},
		wantMessage: "does not take the parameter zero_after_days",
	},
	{
		name:        "none with scale_days",
		decay:       &Decay{Function: DecayNone, ScaleDays: float32Ptr(30)},
		wantMessage: "does not take the parameter scale_days",
	},
}

func TestValidateDecay_Valid(t *testing.T) {
	tests := []struct {
		name  string
		decay *Decay
	}{
		{name: "nil decay", decay: nil},
		{name: "none", decay: NewNoDecay()},
		{name: "exponential", decay: NewExponentialDecay(0.05)},
		{name: "linear", decay: NewLinearDecay(90)},
		{name: "gaussian", decay: NewGaussianDecay(30)},
		{name: "exponential with smallest positive rate", decay: NewExponentialDecay(math.SmallestNonzeroFloat32)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateDecay(tt.decay); err != nil {
				t.Errorf("validateDecay: unexpected error: %v", err)
			}
		})
	}
}

func TestValidateDecay_Invalid(t *testing.T) {
	for _, tt := range invalidDecayCases {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDecay(tt.decay)

			var badRequest *SmriteaBadRequestError
			if !errors.As(err, &badRequest) {
				t.Fatalf("validateDecay: got %T (%v), want *SmriteaBadRequestError", err, err)
			}
			if badRequest.Code != ErrCodeInvalidDecay {
				t.Errorf("Code = %q, want %q", badRequest.Code, ErrCodeInvalidDecay)
			}
			if badRequest.HTTPStatus != http.StatusBadRequest {
				t.Errorf("HTTPStatus = %d, want %d", badRequest.HTTPStatus, http.StatusBadRequest)
			}
			if !strings.Contains(badRequest.Message, tt.wantMessage) {
				t.Errorf("Message = %q, want it to contain %q", badRequest.Message, tt.wantMessage)
			}
		})
	}
}

// TestAdd_InvalidDecay_RejectedWithoutRequest checks that Add returns the typed error and
// sends no request for every invalid decay.
func TestAdd_InvalidDecay_RejectedWithoutRequest(t *testing.T) {
	for _, tt := range invalidDecayCases {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				writeJSON(w, http.StatusOK, memJSON("mem-rs", "content"))
			})
			client := newTestClient(t, handler, 0)

			result, err := client.Add(context.Background(), "content",
				NewAddOptions().WithRelativeStanding(NewRelativeStanding().WithDecay(tt.decay)))

			var badRequest *SmriteaBadRequestError
			if !errors.As(err, &badRequest) {
				t.Fatalf("Add: got %T (%v), want *SmriteaBadRequestError", err, err)
			}
			if badRequest.Code != ErrCodeInvalidDecay {
				t.Errorf("Code = %q, want %q", badRequest.Code, ErrCodeInvalidDecay)
			}
			if badRequest.HTTPStatus != http.StatusBadRequest {
				t.Errorf("HTTPStatus = %d, want %d", badRequest.HTTPStatus, http.StatusBadRequest)
			}
			if !strings.Contains(badRequest.Message, tt.wantMessage) {
				t.Errorf("Message = %q, want it to contain %q", badRequest.Message, tt.wantMessage)
			}
			if result != nil {
				t.Errorf("result = %v, want nil", result)
			}
			if got := requests.Load(); got != 0 {
				t.Errorf("server received %d requests, want 0", got)
			}
		})
	}
}
