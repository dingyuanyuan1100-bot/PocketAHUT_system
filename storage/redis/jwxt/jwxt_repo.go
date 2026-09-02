package jwxt

import (
	"context"
	"time"

	"github.com/domye/campus/storage/redis"
)

const (
	examKeyPrefix         = "cache:jwxt:exam:%s:%s"
	trainingPlanKeyPrefix = "cache:jwxt:training:%s"
	textbookKeyPrefix     = "cache:jwxt:textbook:%s:%s"
	rankingProofKeyPrefix = "cache:jwxt:ranking:%s"
)

// JwxtCacheRepo 教务缓存操作
type JwxtCacheRepo struct {
	rc *redis.Client
}

// NewJwxtCacheRepo 创建教务缓存仓库
func NewJwxtCacheRepo(client *redis.Client) *JwxtCacheRepo {
	return &JwxtCacheRepo{rc: client}
}

func (r *JwxtCacheRepo) GetExam(ctx context.Context, userID, semester string, dest any) error {
	return r.rc.GetJSONf(ctx, dest, examKeyPrefix, userID, semester)
}

func (r *JwxtCacheRepo) SetExam(ctx context.Context, userID, semester string, val any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, val, ttl, examKeyPrefix, userID, semester)
}

func (r *JwxtCacheRepo) GetTrainingPlan(ctx context.Context, userID string, dest any) error {
	return r.rc.GetJSONf(ctx, dest, trainingPlanKeyPrefix, userID)
}

func (r *JwxtCacheRepo) SetTrainingPlan(ctx context.Context, userID string, val any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, val, ttl, trainingPlanKeyPrefix, userID)
}

func (r *JwxtCacheRepo) GetTextbook(ctx context.Context, userID, semester string, dest any) error {
	return r.rc.GetJSONf(ctx, dest, textbookKeyPrefix, userID, semester)
}

func (r *JwxtCacheRepo) SetTextbook(ctx context.Context, userID, semester string, val any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, val, ttl, textbookKeyPrefix, userID, semester)
}

func (r *JwxtCacheRepo) GetRankingProof(ctx context.Context, userID string, dest any) error {
	return r.rc.GetJSONf(ctx, dest, rankingProofKeyPrefix, userID)
}

func (r *JwxtCacheRepo) SetRankingProof(ctx context.Context, userID string, val any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, val, ttl, rankingProofKeyPrefix, userID)
}

const buildingScheduleKeyPrefix = "cache:jwxt:building_schedule:%s:%s:%s"

func (r *JwxtCacheRepo) GetBuildingSchedule(ctx context.Context, campusID, buildingID, semester string, dest any) error {
	return r.rc.GetJSONf(ctx, dest, buildingScheduleKeyPrefix, campusID, buildingID, semester)
}

func (r *JwxtCacheRepo) SetBuildingSchedule(ctx context.Context, campusID, buildingID, semester string, val any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, val, ttl, buildingScheduleKeyPrefix, campusID, buildingID, semester)
}
