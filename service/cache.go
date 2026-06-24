package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/domye/campus/common"
)

func cacheKey(prefix string, params any) string {
	b, _ := json.Marshal(params)
	h := md5.Sum(b)
	return fmt.Sprintf("%s:%s", prefix, hex.EncodeToString(h[:]))
}

func cacheGetJSON(ctx context.Context, key string, dest any) bool {
	if !common.RedisEnabled {
		return false
	}
	if err := common.RedisGetJSON(ctx, key, dest); err != nil {
		return false
	}
	return true
}

func cacheSetJSON(ctx context.Context, key string, val any, ttl time.Duration) {
	if !common.RedisEnabled {
		return
	}
	_ = common.RedisSetJSON(ctx, key, val, ttl)
}
