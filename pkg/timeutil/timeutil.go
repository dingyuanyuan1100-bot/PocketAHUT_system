// Package timeutil 提供日期相关的工具函数。
package timeutil

import (
	"fmt"
	"time"
)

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
