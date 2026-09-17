package strutil

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestGetRandomStringLengthAndCharset 长度精确、字符集限于 [a-zA-Z0-9]。
func TestGetRandomStringLengthAndCharset(t *testing.T) {
	for _, n := range []int{1, 4, 8, 64} {
		got := GetRandomString(n)
		require.Len(t, got, n, "length=%d", n)
		require.True(t, strings.IndexFunc(got, func(r rune) bool {
			return !strings.ContainsRune(alnumCharset, r)
		}) < 0, "字符集越界: %q", got)
	}
}

// TestGetRandomStringNonPositiveReturnsEmpty 非正长度返回空串，不 panic。
func TestGetRandomStringNonPositiveReturnsEmpty(t *testing.T) {
	require.Empty(t, GetRandomString(0))
	require.Empty(t, GetRandomString(-1))
}

// TestGetRandomStringDistinct 连续取样不应退化为常量（旧实现在 rand 失败时填 'a'）。
func TestGetRandomStringDistinct(t *testing.T) {
	seen := map[string]bool{}
	for range 20 {
		seen[GetRandomString(16)] = true
	}
	require.Greater(t, len(seen), 1)
}
