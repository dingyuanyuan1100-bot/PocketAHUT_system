package application

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	scheduleDomain "github.com/domye/campus/internal/schedule/domain"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

func TestClampToWindow(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*60*60)
	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{name: "before window", in: time.Date(2026, 7, 23, 7, 30, 0, 0, loc), want: time.Date(2026, 7, 23, 8, 0, 0, 0, loc)},
		{name: "inside window", in: time.Date(2026, 7, 23, 9, 15, 0, 0, loc), want: time.Date(2026, 7, 23, 9, 15, 0, 0, loc)},
		{name: "at end moves to next day", in: time.Date(2026, 7, 23, 12, 0, 0, 0, loc), want: time.Date(2026, 7, 24, 8, 0, 0, 0, loc)},
		{name: "after window", in: time.Date(2026, 7, 23, 13, 0, 0, 0, loc), want: time.Date(2026, 7, 24, 8, 0, 0, 0, loc)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, scheduleDomain.ClampToWindow(tt.in, 8*60, 12*60))
		})
	}
}

func TestCalculateNextRunAtAddsIntervalBeforeClamping(t *testing.T) {
	scheduler := &Scheduler{}
	now := time.Date(2026, 7, 23, 11, 50, 0, 0, time.UTC)
	schedule := userDB.UserTaskSchedule{WindowStartMinute: 8 * 60, WindowEndMinute: 12 * 60, CheckIntervalMinutes: 20}

	got := scheduler.calculateNextRunAt(schedule, now)

	require.Equal(t, time.Date(2026, 7, 24, 8, 0, 0, 0, time.UTC), got)
}

func TestTruncateString(t *testing.T) {
	require.Equal(t, "abc", truncateString("abc", 0))
	require.Equal(t, "abc", truncateString("abc", 3))
	require.Equal(t, "ab", truncateString("abcd", 2))
	require.Equal(t, "a", truncateString("a   ", 2))
}

func TestTruncateStringKeepsUTF8Valid(t *testing.T) {
	input := strings.Repeat("错", 200)

	got := truncateString(input, 512)

	require.True(t, utf8.ValidString(got))
	require.LessOrEqual(t, len(got), 512)
}
