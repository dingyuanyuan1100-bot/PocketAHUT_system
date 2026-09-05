package operationoutcome

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMarkEffectUnknownPreservesCauseAndIsIdempotent(t *testing.T) {
	cause := errors.New("transport lost after dispatch")
	marked := MarkEffectUnknown(cause)
	require.True(t, IsEffectUnknown(marked))
	require.ErrorIs(t, marked, cause)
	require.True(t, IsEffectUnknown(marked))
	require.True(t, IsEffectUnknown(MarkEffectUnknown(marked)))
}

func TestNilIsNotUnknown(t *testing.T) {
	require.Nil(t, MarkEffectUnknown(nil))
	require.False(t, IsEffectUnknown(nil))
}
