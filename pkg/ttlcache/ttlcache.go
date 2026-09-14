// Package ttlcache 提供并发安全的 TTL 缓存，供 vpncas Cookie 同步与 jwxt token 等短缓存复用。
package ttlcache

import (
	"sync"
	"time"
)

// Cache 并发安全的 TTL 缓存（mutex + map + 惰性过期 + 上限清理）。
// Get/Set 支持并发调用。
type Cache[T any] struct {
	mu  sync.Mutex
	m   map[string]entry[T]
	max int
}

type entry[T any] struct {
	v  T
	at time.Time
}

// New 创建 TTL 缓存；maxSize<=0 表示不设上限。
func New[T any](maxSize int) *Cache[T] {
	return &Cache[T]{m: make(map[string]entry[T]), max: maxSize}
}

// Get 返回 key 对应的未过期值；缺失或过期返回 ok=false（过期条目惰性删除）。
func (c *Cache[T]) Get(key string, now time.Time, ttl time.Duration) (T, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok {
		return *new(T), false
	}
	if now.Sub(e.at) >= ttl {
		delete(c.m, key)
		return *new(T), false
	}
	return e.v, true
}

// Set 写入缓存并执行上限清理（超限先删过期条目，仍超则淘汰写入时间最早的条目）。
func (c *Cache[T]) Set(key string, v T, now time.Time, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key] = entry[T]{v: v, at: now}
	if c.max <= 0 || len(c.m) <= c.max {
		return
	}
	c.evictExpired(now, ttl)
	for len(c.m) > c.max {
		c.deleteOldest()
	}
}

// evictExpired 删除已过期条目。调用方需持有 c.mu。
func (c *Cache[T]) evictExpired(now time.Time, ttl time.Duration) {
	for k, e := range c.m {
		if now.Sub(e.at) >= ttl {
			delete(c.m, k)
		}
	}
}

// deleteOldest 淘汰写入时间最早的条目。
// map 迭代顺序随机，故必须显式比较时间：淘汰任意键会让热点条目被随机踢出、命中率抖动。
// 调用方需持有 c.mu。每次 Set 最多超限 1 个条目，故实际只扫一趟。
func (c *Cache[T]) deleteOldest() {
	var (
		oldestKey string
		oldestAt  time.Time
		found     bool
	)
	for k, e := range c.m {
		if !found || e.at.Before(oldestAt) {
			oldestKey, oldestAt, found = k, e.at, true
		}
	}
	delete(c.m, oldestKey)
}

// Len 返回当前条目数（诊断/测试用）。
func (c *Cache[T]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.m)
}
