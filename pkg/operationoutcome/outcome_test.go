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

func TestMarkIfMutation(t *testing.T) {
	err := errors.New("dispatch failed")

	// 非变更操作：原样返回，不标记。
	got := MarkIfMutation(err, false)
	require.Equal(t, err, got)
	require.False(t, IsEffectUnknown(got))

	// 变更操作：标记为效果未知。
	got = MarkIfMutation(err, true)
	require.True(t, IsEffectUnknown(got))

	// nil 错误：无论是否变更均返回 nil。
	require.Nil(t, MarkIfMutation(nil, true))
	require.Nil(t, MarkIfMutation(nil, false))
}
