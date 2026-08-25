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
