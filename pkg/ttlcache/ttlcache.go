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

// Set 写入缓存并执行上限清理（超限先删过期条目，仍超则删任意条目收缩至上限内）。
func (c *Cache[T]) Set(key string, v T, now time.Time, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key] = entry[T]{v: v, at: now}
	if c.max <= 0 || len(c.m) <= c.max {
		return
	}
	for k, e := range c.m {
		if now.Sub(e.at) >= ttl {
			delete(c.m, k)
		}
	}
	if len(c.m) <= c.max {
		return
	}
	for k := range c.m {
		delete(c.m, k)
		if len(c.m) <= c.max {
			break
		}
	}
}

// Len 返回当前条目数（诊断/测试用）。
func (c *Cache[T]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.m)
}
