package timeutil

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestWeekNumberByDate(t *testing.T) {
	// 开学日期 2026-09-01 是周二
	require.Equal(t, 1, WeekNumberByDate("2026-09-01", "2026-09-01"))
	require.Equal(t, 1, WeekNumberByDate("2026-09-01", "2026-09-07")) // 周日仍是第1周
	require.Equal(t, 2, WeekNumberByDate("2026-09-01", "2026-09-08")) // 周一开始第2周
	require.Equal(t, 0, WeekNumberByDate("2026-09-01", "2026-08-31")) // 开学前
}

func TestGetTimeStringNoNul(t *testing.T) {
	for range 100 {
		s := GetTimeString()
		require.NotEmpty(t, s)
		require.NotContains(t, s, "\x00", "GetTimeString returned NUL byte")
	}
}

func TestDateToWeekday(t *testing.T) {
	// 2026-09-07 是周一
	require.Equal(t, "星期一", DateToWeekday("2026-09-07"))
	require.Equal(t, "星期二", DateToWeekday("2026-09-08"))
	require.Equal(t, "星期日", DateToWeekday("2026-09-13"))
	require.Equal(t, "", DateToWeekday("invalid"))
}
