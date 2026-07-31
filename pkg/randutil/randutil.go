// Package randutil 提供随机数相关的通用工具函数。
package randutil

import (
	"math/rand"
	"time"
)

// AddRandomTimeShift 在 [min, max] 范围内产生随机偏移，用于缓存 TTL 抖动防雪崩。
// 支持并发调用（math/rand 顶层函数并发安全）。
func AddRandomTimeShift(min, max time.Duration) time.Duration {
	if max <= min {
		return min
	}
	return min + time.Duration(rand.Int63n(int64(max-min)))
}
