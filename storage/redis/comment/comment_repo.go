package comment

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

const statsKeyPrefix = "cache:comment:stats:%s:%d"

// ---------- Repo ----------

type CommentCacheRepo struct {
	rdb *goredis.Client
}

var Default CommentCacheRepo

func SetRDB(rdb *goredis.Client) {
	Default = CommentCacheRepo{rdb: rdb}
}

// statsKey 生成评论统计缓存键
// targetType: "window" / "dish" 等
func statsKey(targetType string, targetID int) string {
	return fmt.Sprintf(statsKeyPrefix, targetType, targetID)
}

// SetStats 缓存评论统计（总数、平均分等）
func (r *CommentCacheRepo) SetStats(ctx context.Context, targetType string, targetID int, stats any, ttl time.Duration) error {
	data, err := json.Marshal(stats)
	if err != nil {
		return fmt.Errorf("序列化评论统计缓存失败: %w", err)
	}
	return r.rdb.Set(ctx, statsKey(targetType, targetID), data, ttl).Err()
}

// GetStats 获取评论统计缓存
func (r *CommentCacheRepo) GetStats(ctx context.Context, targetType string, targetID int, dest any) error {
	data, err := r.rdb.Get(ctx, statsKey(targetType, targetID)).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// DelStats 删除评论统计缓存
func (r *CommentCacheRepo) DelStats(ctx context.Context, targetType string, targetID int) error {
	return r.rdb.Del(ctx, statsKey(targetType, targetID)).Err()
}

// InvalidateByTarget 按目标类型批量失效缓存
func (r *CommentCacheRepo) InvalidateByTarget(ctx context.Context, targetType string) error {
	script := `
local keys = redis.call("KEYS", ARGV[1])
if #keys > 0 then
	return redis.call("DEL", unpack(keys))
end
return 0
`
	return r.rdb.Eval(ctx, script, nil, fmt.Sprintf("cache:comment:stats:%s:*", targetType)).Err()
}
