// Package backoff 提供统一的外部系统重试退避计算。
package backoff

import "time"

// ExponentialBackoff 返回第 attempt 次重试前的退避时长：base << attempt（attempt 从 0 开始）。
// 设计原因：统一各模块手写的 200<<n 指数退避魔法值，保证外部系统重试节奏一致；
// 纯函数便于单测。支持并发调用（无共享状态）。
func ExponentialBackoff(base time.Duration, attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	return base << attempt
}
