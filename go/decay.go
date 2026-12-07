package smritea

import (
	"fmt"
	"math"
	"net/http"
)

// newInvalidDecayError returns the *SmriteaBadRequestError (HTTP 400, Code ErrCodeInvalidDecay)
// that Add returns for a Decay that fails validation. It is built locally and no request is sent.
func newInvalidDecayError(message string) error {
	return &SmriteaBadRequestError{SmriteaError: SmriteaError{
		Message:    message,
		Code:       ErrCodeInvalidDecay,
		HTTPStatus: http.StatusBadRequest,
	}}
}

// validateDecay checks a Decay before any request is sent. A nil decay is valid: it means the
// app decay or the system decay applies. Otherwise:
//   - Function must be one of DecayNone, DecayExponential, DecayLinear or DecayGaussian.
//   - DecayNone takes no parameter.
//   - DecayExponential requires RatePerDay, DecayLinear requires ZeroAfterDays and
//     DecayGaussian requires ScaleDays. That value must be finite and greater than 0.
//   - A parameter that belongs to another function must be nil.
//
// It returns a *SmriteaBadRequestError with Code ErrCodeInvalidDecay that names the rule that
// failed, or nil when the decay is valid.
func validateDecay(d *Decay) error {
	if d == nil {
		return nil
	}

	var ownName string
	var own *float32
	foreign := map[string]*float32{
		"rate_per_day":    d.RatePerDay,
		"zero_after_days": d.ZeroAfterDays,
		"scale_days":      d.ScaleDays,
	}

	switch d.Function {
	case DecayNone:
		// No own parameter: every parameter is foreign.
	case DecayExponential:
		ownName, own = "rate_per_day", d.RatePerDay
	case DecayLinear:
		ownName, own = "zero_after_days", d.ZeroAfterDays
	case DecayGaussian:
		ownName, own = "scale_days", d.ScaleDays
	case "":
		return newInvalidDecayError("decay function is required: expected none, exponential, linear or gaussian")
	default:
		return newInvalidDecayError(fmt.Sprintf(
			"unknown decay function %q: expected none, exponential, linear or gaussian", d.Function))
	}

	if ownName != "" {
		if own == nil || math.IsNaN(float64(*own)) || math.IsInf(float64(*own), 0) || *own <= 0 {
			return newInvalidDecayError(fmt.Sprintf(
				"decay function %q requires %s to be a finite number greater than 0", d.Function, ownName))
		}
		delete(foreign, ownName)
	}

	for _, name := range []string{"rate_per_day", "zero_after_days", "scale_days"} {
		if foreign[name] != nil {
			return newInvalidDecayError(fmt.Sprintf(
				"decay function %q does not take the parameter %s", d.Function, name))
		}
	}

	return nil
}
