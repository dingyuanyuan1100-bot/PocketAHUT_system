// Package timeutil 提供日期相关的工具函数。
package timeutil

import (
	"fmt"
	"math/rand"
	"time"
)

// GetTimeString 返回紧凑时间戳字符串（格式 20060102150405 + 纳秒尾数），用于 request_id 等唯一标识。
func GetTimeString() string {
	now := time.Now().UTC()
	return fmt.Sprintf("%s%d", now.Format("20060102150405"), now.UnixNano()%1e9)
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

	// 3月~8月：春季学期
	if month >= 3 && month <= 8 {
		return fmt.Sprintf("%d-%d-2", year-1, year)
	}

	// 9月~12月：秋季学期
	if month >= 9 {
		return fmt.Sprintf("%d-%d-1", year, year+1)
	}

	// 1月~2月：延续上一年的秋季学期
	return fmt.Sprintf("%d-%d-1", year-1, year)
}

// AddRandomTimeShift 在 [min, max] 范围内产生随机偏移，用于缓存 TTL 抖动防雪崩。
func AddRandomTimeShift(min, max time.Duration) time.Duration {
	if max <= min {
		return min
	}
	return min + time.Duration(rand.Int63n(int64(max-min)))
}

// CurrentWeekNumber 根据开学日期计算当前是第几周（从第1周开始）。
// 开学日期当天为第1周周一。返回0表示当前日期在开学之前。
func CurrentWeekNumber(startDate string) int {
	start, err := time.ParseInLocation("2006-01-02", startDate, time.Local)
	if err != nil || start.After(time.Now()) {
		return 0
	}
	days := int(time.Since(start).Hours() / 24)
	return days/7 + 1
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
