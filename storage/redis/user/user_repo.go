package user

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

// ---------- 缓存键前缀 ----------

const (
	sessionKeyPrefix = "cache:user:session:%d"   // user session 缓存
	profileKeyPrefix = "cache:user:profile:%d"   // 用户资料缓存
	tokenBlackPrefix = "cache:user:token:black:%s" // token 黑名单
)

// ---------- Repo ----------

type UserCacheRepo struct {
	rdb *goredis.Client
}

var Default UserCacheRepo

func SetRDB(rdb *goredis.Client) {
	Default = UserCacheRepo{rdb: rdb}
}

// ---------- 会话缓存 ----------

// sessionKey 生成用户会话缓存键
func sessionKey(userID int) string {
	return fmt.Sprintf(sessionKeyPrefix, userID)
}

// SetSession 缓存用户会话数据
func (r *UserCacheRepo) SetSession(ctx context.Context, userID int, session any, ttl time.Duration) error {
	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("序列化 session 失败: %w", err)
	}
	return r.rdb.Set(ctx, sessionKey(userID), data, ttl).Err()
}

// GetSession 获取用户会话缓存
func (r *UserCacheRepo) GetSession(ctx context.Context, userID int, dest any) error {
	data, err := r.rdb.Get(ctx, sessionKey(userID)).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// DelSession 删除用户会话缓存
func (r *UserCacheRepo) DelSession(ctx context.Context, userID int) error {
	return r.rdb.Del(ctx, sessionKey(userID)).Err()
}

// ---------- 用户资料缓存 ----------

// profileKey 生成用户资料缓存键
func profileKey(userID int) string {
	return fmt.Sprintf(profileKeyPrefix, userID)
}

// SetProfile 缓存用户资料（JSON）
func (r *UserCacheRepo) SetProfile(ctx context.Context, userID int, profile any, ttl time.Duration) error {
	data, err := json.Marshal(profile)
	if err != nil {
		return fmt.Errorf("序列化 profile 失败: %w", err)
	}
	return r.rdb.Set(ctx, profileKey(userID), data, ttl).Err()
}

// GetProfile 获取用户资料缓存
func (r *UserCacheRepo) GetProfile(ctx context.Context, userID int, dest any) error {
	data, err := r.rdb.Get(ctx, profileKey(userID)).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// DelProfile 删除用户资料缓存
func (r *UserCacheRepo) DelProfile(ctx context.Context, userID int) error {
	return r.rdb.Del(ctx, profileKey(userID)).Err()
}

// ---------- Token 黑名单 ----------

// tokenBlackKey 生成 token 黑名单缓存键
func tokenBlackKey(tokenHash string) string {
	return fmt.Sprintf(tokenBlackPrefix, tokenHash)
}

// SetTokenBlack 将 token 加入黑名单（logout 后使用）
func (r *UserCacheRepo) SetTokenBlack(ctx context.Context, tokenHash string, ttl time.Duration) error {
	return r.rdb.Set(ctx, tokenBlackKey(tokenHash), 1, ttl).Err()
}

// IsTokenBlack 检查 token 是否在黑名单中
func (r *UserCacheRepo) IsTokenBlack(ctx context.Context, tokenHash string) (bool, error) {
	_, err := r.rdb.Get(ctx, tokenBlackKey(tokenHash)).Result()
	if err != nil {
		if err == goredis.Nil {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ---------- 通用 ----------

// Exists 检查缓存键是否存在
func (r *UserCacheRepo) Exists(ctx context.Context, keys ...string) (bool, error) {
	n, err := r.rdb.Exists(ctx, keys...).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
