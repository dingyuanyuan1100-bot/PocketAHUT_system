package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetRandomStringReturnsRequestedLengthAndCharset(t *testing.T) {
	value := GetRandomString(32)

	require.Len(t, value, 32)
	require.Regexp(t, `^[A-Za-z0-9]+$`, value)
}

func TestGetRandomStringReturnsEmptyForNonPositiveLength(t *testing.T) {
	require.Equal(t, "", GetRandomString(0))
	require.Equal(t, "", GetRandomString(-1))
}

func TestStringPtrAndStringValue(t *testing.T) {
	require.Nil(t, StringPtr(""))

	ptr := StringPtr("value")
	require.NotNil(t, ptr)
	require.Equal(t, "value", *ptr)
	require.Equal(t, "value", StringValue(ptr))
	require.Equal(t, "", StringValue(nil))
}
