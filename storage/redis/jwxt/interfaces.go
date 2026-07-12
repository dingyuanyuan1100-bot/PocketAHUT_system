package jwxt

import (
	"context"
	"time"
)

// JwxtCacheRepoInterface 教务系统缓存仓库接口
type JwxtCacheRepoInterface interface {
	GetDaily(ctx context.Context, userID, date string, dest any) error
	SetDaily(ctx context.Context, userID, date string, val any, ttl time.Duration) error
	GetWeekly(ctx context.Context, userID, date string, dest any) error
	SetWeekly(ctx context.Context, userID, date string, val any, ttl time.Duration) error
	GetExam(ctx context.Context, userID, semester string, dest any) error
	SetExam(ctx context.Context, userID, semester string, val any, ttl time.Duration) error
	GetTrainingPlan(ctx context.Context, userID string, dest any) error
	SetTrainingPlan(ctx context.Context, userID string, val any, ttl time.Duration) error
	GetTextbook(ctx context.Context, userID, semester string, dest any) error
	SetTextbook(ctx context.Context, userID, semester string, val any, ttl time.Duration) error
	GetRankingProof(ctx context.Context, userID string, dest any) error
	SetRankingProof(ctx context.Context, userID string, val any, ttl time.Duration) error
}
