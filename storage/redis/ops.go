package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Client 封装 *redis.Client，提供结构化操作方法。
// safe for concurrent calls.
type Client struct {
	client *redis.Client
}

// NewClient 创建 Redis 操作封装。
func NewClient(client *redis.Client) *Client {
	return &Client{client: client}
}

// Get 获取字符串值
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

// Set 设置带过期时间的值
func (c *Client) Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	return c.client.Set(ctx, key, value, expiration).Err()
}

// Del 删除键
func (c *Client) Del(ctx context.Context, keys ...string) error {
	return c.client.Del(ctx, keys...).Err()
}

// DelByPrefix 使用 SCAN 按前缀批量删除键，避免阻塞 Redis。
// safe for concurrent calls.
func (c *Client) DelByPrefix(ctx context.Context, prefix string) error {
	pattern := prefix + "*"
	iter := c.client.Scan(ctx, 0, pattern, 100).Iterator()
	const batchSize = 50
	keys := make([]string, 0, batchSize)
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
		if len(keys) >= batchSize {
			if err := c.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
			keys = keys[:0]
		}
	}
	if len(keys) > 0 {
		if err := c.client.Del(ctx, keys...).Err(); err != nil {
			return err
		}
	}
	return iter.Err()
}

// IsNil 判断错误是否为 redis 键不存在（哨兵错误 redis.Nil）
func (c *Client) IsNil(err error) bool {
	return errors.Is(err, redis.Nil)
}

// GetJSON 获取值并反序列化为 JSON 对象
func (c *Client) GetJSON(ctx context.Context, key string, dest any) error {
	data, err := c.Get(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}

// GetJSONf 获取值并反序列化，键由 prefix 与 args 格式化生成（fmt.Sprintf(prefix, args...)）。
// 供各模块缓存仓库复用，消除重复的键格式化模板。
func (c *Client) GetJSONf(ctx context.Context, dest any, prefix string, args ...any) error {
	return c.GetJSON(ctx, fmt.Sprintf(prefix, args...), dest)
}

// SetJSON 将对象序列化为 JSON 并存入 Redis
func (c *Client) SetJSON(ctx context.Context, key string, value any, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.Set(ctx, key, data, expiration)
}

// SetJSONf 序列化对象并写入 Redis，键由 prefix 与 args 格式化生成。
// 供各模块缓存仓库复用，消除重复的键格式化模板。
func (c *Client) SetJSONf(ctx context.Context, value any, expiration time.Duration, prefix string, args ...any) error {
	return c.SetJSON(ctx, fmt.Sprintf(prefix, args...), value, expiration)
}

// SetNX 原子地设置键值（仅键不存在时），返回是否设置成功
func (c *Client) SetNX(ctx context.Context, key string, value any, expiration time.Duration) (bool, error) {
	return c.client.SetNX(ctx, key, value, expiration).Result()
}
