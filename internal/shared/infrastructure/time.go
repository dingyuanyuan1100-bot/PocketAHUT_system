package infrastructure

import (
	"math/rand"
	"time"
)

// AddRandomTimeShift 在 [min, max] 范围内产生随机偏移，用于缓存 TTL 抖动防雪崩
func AddRandomTimeShift(min, max time.Duration) time.Duration {
	if max <= min {
		return min
	}
	return min + time.Duration(rand.Int63n(int64(max-min)))
}
