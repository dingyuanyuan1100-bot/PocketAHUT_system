package application

import (
	"strings"
	"time"
	"unicode/utf8"

	scheduleDomain "github.com/domye/campus/internal/schedule/domain"
	userDB "github.com/domye/campus/storage/database/user"
)

// calculateNextRunAt 按任务间隔计算基础时间，再约束到用户配置的每日执行窗口。
func (s *Scheduler) calculateNextRunAt(schedule userDB.UserTaskSchedule, now time.Time) time.Time {
	base := now.Add(time.Duration(schedule.CheckIntervalMinutes) * time.Minute)
	return scheduleDomain.ClampToWindow(base, schedule.WindowStartMinute, schedule.WindowEndMinute)
}

// resetTimer 安全重置 timer，避免旧事件残留在通道中造成误触发。
func resetTimer(timer *time.Timer, d time.Duration) {
	stopTimer(timer)
	timer.Reset(d)
}

// stopTimer 停止 timer 并尽量清空已触发但尚未消费的事件。
func stopTimer(timer *time.Timer) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
}

// truncateString 将错误信息截断到数据库字段允许的长度，保持 UTF-8 边界完整。
func truncateString(s string, maxLen int) string {
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	cut := s[:maxLen]
	// 若截断点落在多字节字符中间，逐字节回退至最近的有效 rune 边界
	for !utf8.ValidString(cut) && len(cut) > 0 {
		cut = cut[:len(cut)-1]
	}
	return strings.TrimSpace(cut)
}
