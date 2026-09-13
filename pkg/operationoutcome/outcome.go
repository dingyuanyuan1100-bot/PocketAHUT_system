// Package operationoutcome carries execution-outcome certainty across transport
// and service boundaries without conflating it with a business error code.
package operationoutcome

import (
	"errors"
	"fmt"
)

// ErrEffectUnknown marks a mutation that was dispatched but whose final
// externally visible effect cannot be proven. Callers must not blindly repeat
// an operation carrying this marker.
var ErrEffectUnknown = errors.New("operation outcome unknown")

// MarkEffectUnknown records that a mutation was dispatched but its final
// externally visible effect cannot be proven. It is idempotent across wrapping.
func MarkEffectUnknown(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrEffectUnknown, err)
}

// MarkIfMutation records a dispatched mutation's uncertain effect only when the
// operation is a mutation. Keeps the "change => effect-unknown" rule in one
// place so callers only declare whether the operation mutates remote state.
func MarkIfMutation(err error, mutation bool) error {
	if err == nil || !mutation {
		return err
	}
	return MarkEffectUnknown(err)
}

// IsEffectUnknown reports whether any wrapped error marks the effect as
// unknown.
func IsEffectUnknown(err error) bool {
	return errors.Is(err, ErrEffectUnknown)
}
