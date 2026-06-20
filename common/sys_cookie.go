package common

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// SysCredential 子系统凭证
type SysCredential struct {
	Token     string `json:"token"`
	BindTime  int64  `json:"bind_time"`
	UpdatedAt int64  `json:"updated_at"`
}

// SysCredentials 用户所有子系统凭证
type SysCredentials map[string]*SysCredential

const (
	// Redis key 前缀
	SysCredentialKeyPrefix = "campus:sys_cred:"
	// 凭证过期时间（7天，与 JWT 一致）
	SysCredentialExpiration = 7 * 24 * time.Hour
)

// sysCredentialKey 获取用户子系统凭证的 Redis key
func sysCredentialKey(userID string) string {
	return fmt.Sprintf("%s%s", SysCredentialKeyPrefix, userID)
}

// GetSysCredential 从 Redis 获取指定子系统的凭证
func GetSysCredential(ctx context.Context, userID string, sysCode string) (*SysCredential, error) {
	key := sysCredentialKey(userID)

	var creds SysCredentials
	if err := RedisGetJSON(ctx, key, &creds); err != nil {
		return nil, err
	}

	return creds[sysCode], nil
}

// allSysCredentials 从 Redis 获取用户所有子系统凭证
func allSysCredentials(ctx context.Context, userID string) (SysCredentials, error) {
	key := sysCredentialKey(userID)

	var creds SysCredentials
	if err := RedisGetJSON(ctx, key, &creds); err != nil {
		return make(SysCredentials), nil
	}

	return creds, nil
}

// perUserMu 按用户粒度的互斥锁，保护 SetSysCredential / DeleteSysCredential
// 的 read-modify-write 序列，防止多个子系统并发写入时丢失更新
var perUserMu sync.Map

func getUserCredMu(userID string) *sync.Mutex {
	mu, _ := perUserMu.LoadOrStore(userID, &sync.Mutex{})
	return mu.(*sync.Mutex)
}

// SetSysCredential 设置指定子系统的凭证
func SetSysCredential(ctx context.Context, userID, sysCode, token string) error {
	mu := getUserCredMu(userID)
	mu.Lock()
	defer mu.Unlock()

	key := sysCredentialKey(userID)

	creds, err := allSysCredentials(ctx, userID)
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	if creds[sysCode] == nil {
		creds[sysCode] = &SysCredential{
			BindTime: now,
		}
	}
	creds[sysCode].Token = token
	creds[sysCode].UpdatedAt = now

	return RedisSetJSON(ctx, key, creds, SysCredentialExpiration)
}

// DeleteSysCredential 删除指定子系统的凭证
func DeleteSysCredential(ctx context.Context, userID, sysCode string) error {
	mu := getUserCredMu(userID)
	mu.Lock()
	defer mu.Unlock()

	key := sysCredentialKey(userID)

	creds, err := allSysCredentials(ctx, userID)
	if err != nil {
		return err
	}

	delete(creds, sysCode)

	if len(creds) == 0 {
		return RedisDel(ctx, key)
	}

	return RedisSetJSON(ctx, key, creds, SysCredentialExpiration)
}

// 电费系统公共凭证（所有人共用一个账号）
const (
	// ElectricityCredentialKey 电费系统凭证 Redis key
	ElectricityCredentialKey = "campus:electricity:credential"
)


// GetElectricityCredential 从 Redis 获取电费系统公共凭证
func GetElectricityCredential(ctx context.Context) (map[string]string, error) {
	var cookies map[string]string
	if err := RedisGetJSON(ctx, ElectricityCredentialKey, &cookies); err != nil {
		return nil, err
	}
	return cookies, nil
}

// SetElectricityCredential 设置电费系统公共凭证
func SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return RedisSetJSON(ctx, ElectricityCredentialKey, cookies, SysCredentialExpiration)
}
