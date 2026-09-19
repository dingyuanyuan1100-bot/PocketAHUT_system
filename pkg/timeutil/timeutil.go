// Package timeutil 提供日期相关的工具函数。
package timeutil

import (
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/domye/campus/pkg/strutil"
)

// GetTimeString 返回紧凑时间戳字符串（格式 20060102150405 + 纳秒尾数），用于 request_id 等唯一标识。
func GetTimeString() string {
	now := time.Now().UTC()
	// ponytail: strconv.AppendInt 替代 fmt.Sprintf，省 1 次反射分配
	var buf [24]byte // 15 (time) + 9 (nano suffix)
	copy(buf[:15], now.Format("20060102150405"))
	return string(buf[:15]) + strconv.FormatInt(now.UnixNano()%1e9, 10)
}

// TodayZero 返回今天 00:00:00 的本地时间，用于日期边界比较。
func TodayZero() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

// GetCurrentSemester 获取当前学期，格式如 "2024-2025-1"
// 9月~次年2月 → 秋季学期 year-(year+1)-1
// 3月~8月     → 春季学期 (year-1)-year-2
func GetCurrentSemester() string {
	year, month, _ := time.Now().Date()

	// ponytail: strutil.Build 替代 fmt.Sprintf，省反射分配
	y1, y2 := strconv.Itoa(year-1), strconv.Itoa(year)
	if month >= 3 && month <= 8 {
		return strutil.Build(y1, "-", y2, "-2")
	}
	if month >= 9 {
		return strutil.Build(y2, "-", strconv.Itoa(year+1), "-1")
	}
	return strutil.Build(y1, "-", y2, "-1")
}

// AddRandomTimeShift 在 [lo, hi) 范围内产生随机偏移，用于缓存 TTL 抖动防雪崩。
func AddRandomTimeShift(lo, hi time.Duration) time.Duration {
	if hi <= lo {
		return lo
	}
	return lo + rand.N(hi-lo)
}

// WeekNumberByDate 根据开学日期和指定日期计算教学周（从第1周开始）。
// 返回0表示日期在开学之前。
func WeekNumberByDate(startDate, dateStr string) int {
	start, err := time.ParseInLocation("2006-01-02", startDate, time.Local)
	if err != nil {
		return 0
	}
	target, err := time.ParseInLocation("2006-01-02", dateStr, time.Local)
	if err != nil || target.Before(start) {
		return 0
	}
	days := int(target.Sub(start).Hours() / 24)
	return days/7 + 1
}

// DateToWeekday 将日期字符串转换为星期中文名（星期一~星期日）。
func DateToWeekday(dateStr string) string {
	weekdays := []string{"星期一", "星期二", "星期三", "星期四", "星期五", "星期六", "星期日"}
	t, err := time.ParseInLocation("2006-01-02", dateStr, time.Local)
	if err != nil {
		return ""
	}
	// time.Weekday: 0=Sunday → 切片索引
	idx := (int(t.Weekday()) + 6) % 7
	return weekdays[idx]
}
