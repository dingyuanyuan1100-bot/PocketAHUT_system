package news

import (
	"context"
	"time"
)

func GetList(ctx context.Context, newsType string, dest any) error {
	return Default.GetList(ctx, newsType, dest)
}

func SetList(ctx context.Context, newsType string, val any, ttl time.Duration) error {
	return Default.SetList(ctx, newsType, val, ttl)
}

func GetArticle(ctx context.Context, urlHash string, viaVPN bool, dest any) error {
	return Default.GetArticle(ctx, urlHash, viaVPN, dest)
}

func SetArticle(ctx context.Context, urlHash string, viaVPN bool, val any, ttl time.Duration) error {
	return Default.SetArticle(ctx, urlHash, viaVPN, val, ttl)
}
