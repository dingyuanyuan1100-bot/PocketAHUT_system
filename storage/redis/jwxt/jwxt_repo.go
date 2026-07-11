package jwxt

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/storage/redis"
)

const (
	dailyKeyPrefix         = "cache:jwxt:daily:%s:%s"
	weeklyKeyPrefix        = "cache:jwxt:weekly:%s:%s"
	examKeyPrefix          = "cache:jwxt:exam:%s:%s"
	trainingPlanKeyPrefix  = "cache:jwxt:training:%s"
	textbookKeyPrefix      = "cache:jwxt:textbook:%s:%s"
	rankingProofKeyPrefix  = "cache:jwxt:ranking:%s"
)

// JwxtCacheRepo 教务缓存操作
type JwxtCacheRepo struct{}

func NewJwxtCacheRepo() *JwxtCacheRepo {
	return &JwxtCacheRepo{}
}

// ---------- 单天课表 ----------

func (r *JwxtCacheRepo) GetDaily(ctx context.Context, userID, date string, dest any) error {
	return redis.GetJSON(ctx, fmt.Sprintf(dailyKeyPrefix, userID, date), dest)
}

func (r *JwxtCacheRepo) SetDaily(ctx context.Context, userID, date string, val any, ttl time.Duration) error {
	return redis.SetJSON(ctx, fmt.Sprintf(dailyKeyPrefix, userID, date), val, ttl)
}

// ---------- 周课表 ----------

func (r *JwxtCacheRepo) GetWeekly(ctx context.Context, userID, date string, dest any) error {
	return redis.GetJSON(ctx, fmt.Sprintf(weeklyKeyPrefix, userID, date), dest)
}

func (r *JwxtCacheRepo) SetWeekly(ctx context.Context, userID, date string, val any, ttl time.Duration) error {
	return redis.SetJSON(ctx, fmt.Sprintf(weeklyKeyPrefix, userID, date), val, ttl)
}

// ---------- 考试安排 ----------

func (r *JwxtCacheRepo) GetExam(ctx context.Context, userID, semester string, dest any) error {
	return redis.GetJSON(ctx, fmt.Sprintf(examKeyPrefix, userID, semester), dest)
}

func (r *JwxtCacheRepo) SetExam(ctx context.Context, userID, semester string, val any, ttl time.Duration) error {
	return redis.SetJSON(ctx, fmt.Sprintf(examKeyPrefix, userID, semester), val, ttl)
}

// ---------- 培养方案 ----------

func (r *JwxtCacheRepo) GetTrainingPlan(ctx context.Context, userID string, dest any) error {
	return redis.GetJSON(ctx, fmt.Sprintf(trainingPlanKeyPrefix, userID), dest)
}

func (r *JwxtCacheRepo) SetTrainingPlan(ctx context.Context, userID string, val any, ttl time.Duration) error {
	return redis.SetJSON(ctx, fmt.Sprintf(trainingPlanKeyPrefix, userID), val, ttl)
}

// ---------- 教材 ----------

func (r *JwxtCacheRepo) GetTextbook(ctx context.Context, userID, semester string, dest any) error {
	return redis.GetJSON(ctx, fmt.Sprintf(textbookKeyPrefix, userID, semester), dest)
}

func (r *JwxtCacheRepo) SetTextbook(ctx context.Context, userID, semester string, val any, ttl time.Duration) error {
	return redis.SetJSON(ctx, fmt.Sprintf(textbookKeyPrefix, userID, semester), val, ttl)
}

// ---------- 成绩排名证明 ----------

func (r *JwxtCacheRepo) GetRankingProof(ctx context.Context, userID string, dest any) error {
	return redis.GetJSON(ctx, fmt.Sprintf(rankingProofKeyPrefix, userID), dest)
}

func (r *JwxtCacheRepo) SetRankingProof(ctx context.Context, userID string, val any, ttl time.Duration) error {
	return redis.SetJSON(ctx, fmt.Sprintf(rankingProofKeyPrefix, userID), val, ttl)
}
