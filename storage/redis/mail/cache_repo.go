package mail

import (
	"context"
	"time"

	"github.com/domye/campus/storage/redis"
)

// CacheRepo 邮件模块缓存仓库
type CacheRepo struct {
	rc *redis.Client
}

// NewCacheRepo 创建邮件模块缓存仓库
func NewCacheRepo(rc *redis.Client) *CacheRepo {
	return &CacheRepo{rc: rc}
}

// GetVerificationCode 获取验证码，未找到返回 ("", nil)
func (r *CacheRepo) GetVerificationCode(ctx context.Context, key string) (string, error) {
	value, err := r.rc.Get(ctx, key)
	if r.rc.IsNil(err) {
		return "", nil
	}
	return value, err
}

func (r *CacheRepo) SetVerificationCode(ctx context.Context, key, code string, ttl int64) error {
	return r.rc.Set(ctx, key, code, time.Duration(ttl)*time.Second)
}

func (r *CacheRepo) DelVerificationCode(ctx context.Context, key string) error {
	return r.rc.Del(ctx, key)
}

func (r *CacheRepo) TryAcquireSendPermission(ctx context.Context, key string, gap int64) (bool, error) {
	return r.rc.SetNX(ctx, key, "1", time.Duration(gap)*time.Second)
}

func (r *CacheRepo) ReleaseSendPermission(ctx context.Context, key string) error {
	return r.rc.Del(ctx, key)
}
