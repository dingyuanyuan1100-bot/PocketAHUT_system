package httputil

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPaginateSlice 常规分页：首页、中间页、越界页返回空切片（非 nil）。
func TestPaginateSlice(t *testing.T) {
	all := []int{1, 2, 3, 4, 5}

	cases := []struct {
		name  string
		page  int
		size  int
		total int
		rows  []int
	}{
		{"首页", 1, 2, 5, []int{1, 2}},
		{"末页不足整页", 3, 2, 5, []int{5}},
		{"页号超出总数", 6, 2, 5, []int{}},
		{"页号为零按下界处理", 0, 2, 5, []int{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			total, rows := PaginateSlice(all, tc.page, tc.size)
			assert.Equal(t, tc.total, total)
			assert.Equal(t, tc.rows, rows)
		})
	}
}

// TestPaginateSliceHugePageDoesNotPanic 超大页码不得越界 panic。
// 回归：GetPage 只钳下界不钳上界，(page-1)*size 在 page=MaxInt64 时溢出为负数，
// start >= total 不成立 → all[负数:负数] 触发 slice bounds out of range（每次请求 500）。
func TestPaginateSliceHugePageDoesNotPanic(t *testing.T) {
	all := []int{1, 2, 3}

	require.NotPanics(t, func() {
		total, rows := PaginateSlice(all, math.MaxInt64, 100)
		assert.Equal(t, 3, total)
		assert.Empty(t, rows)
	})
}
