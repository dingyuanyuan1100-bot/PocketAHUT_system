package user

import (
	"context"
	"time"
)

// ---------- 会话缓存（委托到 Default） ----------

func SetSession(ctx context.Context, userID int, session any, ttl time.Duration) error {
	return Default.SetSession(ctx, userID, session, ttl)
}

func GetSession(ctx context.Context, userID int, dest any) error {
	return Default.GetSession(ctx, userID, dest)
}

func DelSession(ctx context.Context, userID int) error {
	return Default.DelSession(ctx, userID)
}

// ---------- 用户资料缓存（委托到 Default） ----------

func SetProfile(ctx context.Context, userID int, profile any, ttl time.Duration) error {
	return Default.SetProfile(ctx, userID, profile, ttl)
}

func GetProfile(ctx context.Context, userID int, dest any) error {
	return Default.GetProfile(ctx, userID, dest)
}

func DelProfile(ctx context.Context, userID int) error {
	return Default.DelProfile(ctx, userID)
}

// ---------- Token 黑名单（委托到 Default） ----------

func SetTokenBlack(ctx context.Context, tokenHash string, ttl time.Duration) error {
	return Default.SetTokenBlack(ctx, tokenHash, ttl)
}

func IsTokenBlack(ctx context.Context, tokenHash string) (bool, error) {
	return Default.IsTokenBlack(ctx, tokenHash)
}

// ---------- 通用 ----------

func Exists(ctx context.Context, keys ...string) (bool, error) {
	return Default.Exists(ctx, keys...)
}
