package jwxt

import (
	"context"
	"time"
)

func GetDaily(ctx context.Context, userID, date string, dest any) error {
	return Default.GetDaily(ctx, userID, date, dest)
}

func SetDaily(ctx context.Context, userID, date string, val any, ttl time.Duration) error {
	return Default.SetDaily(ctx, userID, date, val, ttl)
}

func GetWeekly(ctx context.Context, userID, date string, dest any) error {
	return Default.GetWeekly(ctx, userID, date, dest)
}

func SetWeekly(ctx context.Context, userID, date string, val any, ttl time.Duration) error {
	return Default.SetWeekly(ctx, userID, date, val, ttl)
}

func GetExam(ctx context.Context, userID, semester string, dest any) error {
	return Default.GetExam(ctx, userID, semester, dest)
}

func SetExam(ctx context.Context, userID, semester string, val any, ttl time.Duration) error {
	return Default.SetExam(ctx, userID, semester, val, ttl)
}

func GetTrainingPlan(ctx context.Context, userID string, dest any) error {
	return Default.GetTrainingPlan(ctx, userID, dest)
}

func SetTrainingPlan(ctx context.Context, userID string, val any, ttl time.Duration) error {
	return Default.SetTrainingPlan(ctx, userID, val, ttl)
}

func GetTextbook(ctx context.Context, userID, semester string, dest any) error {
	return Default.GetTextbook(ctx, userID, semester, dest)
}

func SetTextbook(ctx context.Context, userID, semester string, val any, ttl time.Duration) error {
	return Default.SetTextbook(ctx, userID, semester, val, ttl)
}

func GetRankingProof(ctx context.Context, userID string, dest any) error {
	return Default.GetRankingProof(ctx, userID, dest)
}

func SetRankingProof(ctx context.Context, userID string, val any, ttl time.Duration) error {
	return Default.SetRankingProof(ctx, userID, val, ttl)
}
