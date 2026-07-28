package application

import (
	"strings"
	"time"

	userDB "github.com/domye/campus/storage/database/user"
)

// calculateNextRunAt 按任务间隔计算基础时间，再约束到用户配置的每日执行窗口。
func (s *Scheduler) calculateNextRunAt(schedule userDB.UserTaskSchedule, now time.Time) time.Time {
	base := now.Add(time.Duration(schedule.CheckIntervalMinutes) * time.Minute)
	return clampToWindow(base, schedule.WindowStartMinute, schedule.WindowEndMinute)
}

// clampToWindow 将目标时间限制在当天窗口内；若超过窗口结束，则顺延到次日窗口开始。
func clampToWindow(t time.Time, startMinute, endMinute int) time.Time {
	dayStart := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	windowStart := dayStart.Add(time.Duration(startMinute) * time.Minute)
	windowEnd := dayStart.Add(time.Duration(endMinute) * time.Minute)
	if t.Before(windowStart) {
		return windowStart
	}
	if !t.Before(windowEnd) {
		return dayStart.AddDate(0, 0, 1).Add(time.Duration(startMinute) * time.Minute)
	}
	return t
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

// truncateString 将错误信息截断到数据库字段允许的长度。
func truncateString(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	end := 0
	for i := range s {
		if i > max {
			break
		}
		end = i
	}
	if end == 0 {
		return ""
	}
	return strings.TrimSpace(s[:end])
}
