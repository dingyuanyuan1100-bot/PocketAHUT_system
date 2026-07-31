package domain

import "time"

// ClampToWindow 将目标时间限制在当天窗口内；若超过窗口结束，则顺延到次日窗口开始。
// startMinute/endMinute 为窗口起止分钟（0-1439 / 1-1440），纯函数，无外部依赖。
func ClampToWindow(t time.Time, startMinute, endMinute int) time.Time {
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
