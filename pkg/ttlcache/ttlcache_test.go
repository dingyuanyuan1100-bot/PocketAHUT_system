package ttlcache

import (
	"testing"
	"time"
)

func TestCacheGetSetTTL(t *testing.T) {
	c := New[string](0)
	now := time.Now()
	c.Set("k", "v", now, time.Hour)

	if v, ok := c.Get("k", now.Add(time.Minute), time.Hour); !ok || v != "v" {
		t.Fatalf("未过期应命中: %q %v", v, ok)
	}
	if _, ok := c.Get("k", now.Add(2*time.Hour), time.Hour); ok {
		t.Fatal("过期应未命中")
	}
	if _, ok := c.Get("missing", now, time.Hour); ok {
		t.Fatal("缺失应未命中")
	}
}

func TestCacheMaxEvicts(t *testing.T) {
	c := New[string](2)
	now := time.Now()
	for _, k := range []string{"a", "b", "c"} {
		c.Set(k, k, now, time.Hour)
	}
	if len(c.m) != 2 {
		t.Fatalf("超限应收缩到 2, got %d", len(c.m))
	}
	// 上限内应可正常命中
	for k := range c.m {
		if _, ok := c.Get(k, now, time.Hour); !ok {
			t.Fatalf("收缩后条目 %q 应可命中", k)
		}
	}
}
