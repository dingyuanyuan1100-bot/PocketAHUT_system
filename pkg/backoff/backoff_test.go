package backoff

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestExponentialBackoffDoublesPerAttempt(t *testing.T) {
	base := 200 * time.Millisecond

	require.Equal(t, 200*time.Millisecond, ExponentialBackoff(base, 0))
	require.Equal(t, 400*time.Millisecond, ExponentialBackoff(base, 1))
	require.Equal(t, 800*time.Millisecond, ExponentialBackoff(base, 2))
	require.Equal(t, 1600*time.Millisecond, ExponentialBackoff(base, 3))
	require.Equal(t, 3200*time.Millisecond, ExponentialBackoff(base, 4))
}

func TestExponentialBackoffClampsNegativeAttempt(t *testing.T) {
	require.Equal(t, 200*time.Millisecond, ExponentialBackoff(200*time.Millisecond, -1))
}
