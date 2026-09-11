package session

import (
	"context"
	"time"
)

// BackoffDelay 指数退避：第 attempt 次重试（attempt 从 1 起）前等待 base*2^(attempt-1)。
// jwxt/vpncas 的"会话过期重登"重试循环共用此计算，避免各模块重复字面量。
func BackoffDelay(attempt int, base time.Duration) time.Duration {
	return base * time.Duration(1<<(attempt-1))
}

// SessionResult 一次会话请求的结果，承载过期判定所需信号与调用方副作用。
type SessionResult struct {
	Body       []byte // 响应体（body 型过期判定的输入）
	StatusCode int    // 状态码（无 body 时如仅靠 401 判定的场景）
	SessionID  string // 请求产生的会话副作用（如 jwxt 的新 JSESSIONID）
}

// SessionRetryPolicy 会话过期重试策略。
type SessionRetryPolicy struct {
	MaxAttempts int           // 总尝试次数（含首次）
	Backoff     time.Duration // 指数退避基数；第 k 次重试前等待 base*2^(k-1)，0 表示不等待
}

// RetryWithSession 统一的"凭证确保 → 请求 → 会话过期重登重试"编排：
// ensure 在每次尝试前确保凭证有效（首次 force=false，过期重试 force=true，内部负责强制重登/换凭证）；
// attempt 执行单次请求；expired 判定结果是否表明会话过期；重试耗尽返回 exhausted。
// 并发安全由调用方保证（ensure/attempt 闭包内自行维护状态）。
func RetryWithSession[C any](
	ctx context.Context,
	p SessionRetryPolicy,
	ensure func(ctx context.Context, force bool) (C, error),
	attempt func(ctx context.Context, c C) (SessionResult, error),
	expired func(r SessionResult) bool,
	exhausted error,
) (SessionResult, error) {
	for i := 0; i < p.MaxAttempts; i++ {
		if i > 0 && p.Backoff > 0 {
			time.Sleep(BackoffDelay(i, p.Backoff))
		}
		cookies, err := ensure(ctx, i > 0)
		if err != nil {
			return SessionResult{}, err
		}
		result, err := attempt(ctx, cookies)
		if err != nil {
			return SessionResult{}, err
		}
		if !expired(result) {
			return result, nil
		}
	}
	return SessionResult{}, exhausted
}
