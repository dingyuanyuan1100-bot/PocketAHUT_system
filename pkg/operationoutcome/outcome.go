// Package operationoutcome carries execution-outcome certainty across transport
// and service boundaries without conflating it with a business error code.
package operationoutcome

import "errors"

// EffectState describes what the caller can prove about an externally visible
// mutation after an error. More states can be added only when a caller can
// actually prove them; UNKNOWN is intentionally first-class.
type EffectState string

const (
	EffectUnknown EffectState = "unknown"
)

// Error wraps a cause with operation-effect certainty.
type Error struct {
	Effect EffectState
	Cause  error
}

func (e *Error) Error() string {
	if e == nil || e.Cause == nil {
		return "operation outcome unknown"
	}
	return e.Cause.Error()
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// MarkEffectUnknown records that a mutation was dispatched but its final
// externally visible effect cannot be proven. It is idempotent across wrapping.
func MarkEffectUnknown(err error) error {
	if err == nil {
		return nil
	}
	if IsEffectUnknown(err) {
		return err
	}
	return &Error{Effect: EffectUnknown, Cause: err}
}

// IsEffectUnknown reports whether any wrapped outcome error marks the effect as
// unknown.
func IsEffectUnknown(err error) bool {
	var outcomeErr *Error
	return errors.As(err, &outcomeErr) && outcomeErr.Effect == EffectUnknown
}
