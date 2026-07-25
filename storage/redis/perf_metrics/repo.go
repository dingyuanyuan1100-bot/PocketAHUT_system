package perfmetricsredis

import (
	"context"
	"fmt"
	"strconv"

	goredis "github.com/go-redis/redis/v8"
)

// recordSampleScript 原子递增桶计数 + 设置过期 + 记录待 flush 引用
var recordSampleScript = goredis.NewScript(`
	local key = KEYS[1]
	local okVal = tonumber(ARGV[1])
	local errVal = tonumber(ARGV[2])
	local latVal = tonumber(ARGV[3])
	local ref = ARGV[4]

	redis.call('HINCRBY', key, 'req', 1)
	if okVal > 0 then redis.call('HINCRBY', key, 'ok', 1) end
	if errVal > 0 then redis.call('HINCRBY', key, 'err', 1) end
	if latVal and latVal > 0 then redis.call('HINCRBY', key, 'lat', latVal) end
	redis.call('EXPIRE', key, 7200)
	if ref and ref ~= '' then redis.call('SADD', 'perf:pending', ref) end
	return 1
`)

// RedisCounter Redis 桶中的计数字段
type RedisCounter struct {
	RequestCount   int64
	SuccessCount   int64
	ErrorCount     int64
	TotalLatencyMs int64
}

// Repo Redis 操作仓库
type Repo struct {
	rdb *goredis.Client
}

func NewRepo(client *goredis.Client) *Repo {
	return &Repo{rdb: client}
}

// RecordSample 记录一次请求采样到 Redis 桶（fire-and-forget）。
// 使用 Lua 脚本原子完成 HINCRBY ×4 + EXPIRE + SADD，单 RTT。
func (r *Repo) RecordSample(ctx context.Context, dimension, name string, bucketTs int64, success, isErr bool, latencyMs int64) {
	key := redisKey(dimension, name, bucketTs)
	ref := pendingRef(dimension, name, bucketTs)
	okVal := int64(0)
	if success {
		okVal = 1
	}
	errVal := int64(0)
	if isErr {
		errVal = 1
	}
	_ = recordSampleScript.Run(ctx, r.rdb, []string{key}, okVal, errVal, latencyMs, ref).Err()
}

// GetBucket 读取 Redis 中一个桶的全部计数
func (r *Repo) GetBucket(ctx context.Context, dimension, name string, bucketTs int64) (*RedisCounter, error) {
	key := redisKey(dimension, name, bucketTs)
	values, err := r.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, nil
	}
	return parseRedisCounters(values), nil
}

// ScanBucketKeys 扫描 Redis 中所有符合前缀的桶 key，返回 (dimension, name, bucketTs)
func (r *Repo) ScanBucketKeys(ctx context.Context) ([]BucketKeyRef, error) {
	return r.scanKeys(ctx, "perf:*")
}

// ScanBucketKeysByDimension 仅扫描指定 dimension 的桶 key
func (r *Repo) ScanBucketKeysByDimension(ctx context.Context, dimension string) ([]BucketKeyRef, error) {
	return r.scanKeys(ctx, "perf:"+dimension+":*")
}

func (r *Repo) scanKeys(ctx context.Context, pattern string) ([]BucketKeyRef, error) {
	var cursor uint64
	var keys []string
	var result []BucketKeyRef

	for {
		var err error
		keys, cursor, err = r.rdb.Scan(ctx, cursor, pattern, 200).Result()
		if err != nil {
			return nil, err
		}
		for _, key := range keys {
			if ref, ok := parseBucketKey(key); ok {
				result = append(result, ref)
			}
		}
		if cursor == 0 {
			break
		}
	}

	return result, nil
}

// DeleteKey 删除 Redis key
func (r *Repo) DeleteKey(ctx context.Context, dimension, name string, bucketTs int64) error {
	key := redisKey(dimension, name, bucketTs)
	return r.rdb.Del(ctx, key).Err()
}

// RestoreKey 重建一个已删除的 Redis 桶 key（flush 失败恢复用）。
// 已完成桶不会有并发写入，直接 HMSet + Expire 安全。
func (r *Repo) RestoreKey(ctx context.Context, dimension, name string, bucketTs int64, req, ok, errVal, lat int64) error {
	key := redisKey(dimension, name, bucketTs)
	pipe := r.rdb.Pipeline()
	pipe.HSet(ctx, key, map[string]interface{}{
		"req": req,
		"ok":  ok,
		"err": errVal,
		"lat": lat,
	})
	pipe.Expire(ctx, key, 7200)
	_, pipeErr := pipe.Exec(ctx)
	return pipeErr
}

// GetPendingMembers 返回所有待 flush 的桶引用。
func (r *Repo) GetPendingMembers(ctx context.Context) ([]BucketKeyRef, error) {
	members, err := r.rdb.SMembers(ctx, "perf:pending").Result()
	if err != nil {
		return nil, err
	}
	result := make([]BucketKeyRef, 0, len(members))
	for _, m := range members {
		if ref, ok := parsePendingRef(m); ok {
			result = append(result, ref)
		}
	}
	return result, nil
}

// RemovePending 从待 flush 集合中移除已处理的桶引用。
func (r *Repo) RemovePending(ctx context.Context, dimension, name string, bucketTs int64) error {
	ref := pendingRef(dimension, name, bucketTs)
	return r.rdb.SRem(ctx, "perf:pending", ref).Err()
}

// SyncPendingSet 重建待 flush 集合：扫描所有 perf:* key 并补齐 perf:pending。
// 用于重启后确保无遗漏。
func (r *Repo) SyncPendingSet(ctx context.Context) error {
	refs, err := r.ScanBucketKeys(ctx)
	if err != nil {
		return err
	}
	if len(refs) == 0 {
		return nil
	}
	pipe := r.rdb.Pipeline()
	for _, ref := range refs {
		pipe.SAdd(ctx, "perf:pending", pendingRef(ref.Dimension, ref.Name, ref.BucketTs))
	}
	_, err = pipe.Exec(ctx)
	return err
}

// ---------- 内部辅助 ----------

// pendingRef 构建待 flush 集合中的引用字符串
func pendingRef(dimension, name string, bucketTs int64) string {
	return fmt.Sprintf("%s:%s:%d", dimension, name, bucketTs)
}

// parsePendingRef 从 "{dimension}:{name}:{bucketTs}" 解析，name 可能含冒号
func parsePendingRef(ref string) (BucketKeyRef, bool) {
	// 从后往前找最后一个冒号作为 ts 分割
	lastColon := len(ref) - 1
	for lastColon >= 0 && ref[lastColon] != ':' {
		lastColon--
	}
	if lastColon <= 0 {
		return BucketKeyRef{}, false
	}
	tsStr := ref[lastColon+1:]
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return BucketKeyRef{}, false
	}
	// 左边是 {dimension}:{name}
	left := ref[:lastColon]
	firstColon := 0
	for firstColon < len(left) && left[firstColon] != ':' {
		firstColon++
	}
	if firstColon <= 0 || firstColon >= len(left)-1 {
		return BucketKeyRef{}, false
	}
	return BucketKeyRef{
		Dimension: left[:firstColon],
		Name:      left[firstColon+1:],
		BucketTs:  ts,
	}, true
}

func redisKey(dimension, name string, bucketTs int64) string {
	return fmt.Sprintf("perf:%s:%s:%d", dimension, name, bucketTs)
}

type BucketKeyRef struct {
	Dimension string
	Name      string
	BucketTs  int64
}

// parseBucketKey 从 "perf:{dimension}:{name}:{bucketTs}" 解析出各段
// name 可能包含冒号（如路径 GET:/api/...），所以从后往前解析
func parseBucketKey(key string) (BucketKeyRef, bool) {
	// 格式: perf:{dimension}:{name}:{bucketTs}
	// 先去掉 "perf:" 前缀
	if len(key) < 5 || key[:5] != "perf:" {
		return BucketKeyRef{}, false
	}
	rest := key[5:]

	// 从后往前找最后一个冒号作为 bucketTs 的分隔
	lastColon := len(rest) - 1
	for lastColon >= 0 && rest[lastColon] != ':' {
		lastColon--
	}
	if lastColon <= 0 {
		return BucketKeyRef{}, false
	}

	tsStr := rest[lastColon+1:]
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return BucketKeyRef{}, false
	}

	// 左边是 {dimension}:{name}
	left := rest[:lastColon]
	firstColon := 0
	for firstColon < len(left) && left[firstColon] != ':' {
		firstColon++
	}
	if firstColon <= 0 || firstColon >= len(left)-1 {
		return BucketKeyRef{}, false
	}

	return BucketKeyRef{
		Dimension: left[:firstColon],
		Name:      left[firstColon+1:],
		BucketTs:  ts,
	}, true
}

func parseRedisCounters(values map[string]string) *RedisCounter {
	return &RedisCounter{
		RequestCount:   parseRedisInt(values["req"]),
		SuccessCount:   parseRedisInt(values["ok"]),
		ErrorCount:     parseRedisInt(values["err"]),
		TotalLatencyMs: parseRedisInt(values["lat"]),
	}
}

func parseRedisInt(s string) int64 {
	if s == "" {
		return 0
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}
