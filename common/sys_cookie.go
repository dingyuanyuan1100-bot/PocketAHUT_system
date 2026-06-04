package common

import (
	"fmt"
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

// GetSysCredentialKey 获取用户子系统凭证的 Redis key
func GetSysCredentialKey(userID int) string {
	return fmt.Sprintf("%s%d", SysCredentialKeyPrefix, userID)
}

// GetSysCredential 从 Redis 获取指定子系统的凭证
func GetSysCredential(userID int, sysCode string) (*SysCredential, error) {
	key := GetSysCredentialKey(userID)

	var creds SysCredentials
	if err := RedisGetJSON(key, &creds); err != nil {
		return nil, err
	}

	return creds[sysCode], nil
}

// GetAllSysCredentials 从 Redis 获取用户所有子系统凭证
func GetAllSysCredentials(userID int) (SysCredentials, error) {
	key := GetSysCredentialKey(userID)

	var creds SysCredentials
	if err := RedisGetJSON(key, &creds); err != nil {
		// key 不存在返回空 map
		return make(SysCredentials), nil
	}

	return creds, nil
}

// SetSysCredential 设置指定子系统的凭证
func SetSysCredential(userID int, sysCode string, token string) error {
	key := GetSysCredentialKey(userID)

	// 获取现有凭证
	creds, err := GetAllSysCredentials(userID)
	if err != nil {
		return err
	}

	// 更新指定系统的凭证
	now := time.Now().Unix()
	if creds[sysCode] == nil {
		creds[sysCode] = &SysCredential{
			BindTime: now,
		}
	}
	creds[sysCode].Token = token
	creds[sysCode].UpdatedAt = now

	return RedisSetJSON(key, creds, SysCredentialExpiration)
}

// DeleteSysCredential 删除指定子系统的凭证
func DeleteSysCredential(userID int, sysCode string) error {
	key := GetSysCredentialKey(userID)

	creds, err := GetAllSysCredentials(userID)
	if err != nil {
		return err
	}

	delete(creds, sysCode)

	if len(creds) == 0 {
		// 所有凭证都已删除，删除整个 key
		return RedisDel(key)
	}

	return RedisSetJSON(key, creds, SysCredentialExpiration)
}

// DeleteAllSysCredentials 删除用户所有子系统凭证
func DeleteAllSysCredentials(userID int) error {
	key := GetSysCredentialKey(userID)
	return RedisDel(key)
}
