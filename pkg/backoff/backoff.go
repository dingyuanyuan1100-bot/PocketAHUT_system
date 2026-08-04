// Package backoff 提供统一的外部系统重试退避计算。
package backoff

import "time"

// ExponentialBackoff 返回第 attempt 次重试前的退避时长：base << attempt（attempt 从 0 开始）。
func ExponentialBackoff(base time.Duration, attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	return base << attempt
}
