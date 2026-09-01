package mail

import "context"

// CacheRepoInterface 邮件模块缓存仓库接口
type CacheRepoInterface interface {
	// GetVerificationCode 获取验证码，key 由调用方通过缓存键常量构造
	GetVerificationCode(ctx context.Context, key string) (string, error)
	// SetVerificationCode 存储验证码
	SetVerificationCode(ctx context.Context, key, code string, ttl int64) error
	// DelVerificationCode 删除验证码
	DelVerificationCode(ctx context.Context, key string) error
	// TryAcquireSendPermission 尝试获取发送权限（限流），成功返回 true
	TryAcquireSendPermission(ctx context.Context, key string, gap int64) (bool, error)
	// ReleaseSendPermission 释放发送权限
	ReleaseSendPermission(ctx context.Context, key string) error
}
