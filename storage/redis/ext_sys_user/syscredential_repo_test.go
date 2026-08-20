package ext_sys_user

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestGetUserCredMu_SameUserSameLock 验证同一 userID 恒返回同一把锁。
func TestGetUserCredMu_SameUserSameLock(t *testing.T) {
	mu1 := getUserCredMu("20260001")
	mu2 := getUserCredMu("20260001")
	require.Same(t, mu1, mu2, "同一 userID 应返回同一把锁")
}

// TestGetUserCredMu_Deterministic 验证分片映射确定性。
func TestGetUserCredMu_Deterministic(t *testing.T) {
	users := []string{"20260001", "20260002", "u_a", "u_b", "", "中文用户"}
	for _, u := range users {
		require.Same(t, getUserCredMu(u), getUserCredMu(u), "userID %q 应稳定映射到同一把锁", u)
	}
}

// TestGetUserCredMu_BoundedShards 验证锁对象始终来自固定分片数组（内存恒定）。
func TestGetUserCredMu_BoundedShards(t *testing.T) {
	seen := make(map[*sync.Mutex]bool)
	for i := 0; i < 10000; i++ {
		mu := getUserCredMu(string(rune(i)))
		seen[mu] = true
	}
	require.LessOrEqual(t, len(seen), credentialLockShards, "锁对象数量不应超过分片数")
	require.Equal(t, credentialLockShards, len(credentialLocks), "分片数组长度应为常量")
}

// TestGetUserCredMu_ConcurrentSetSameKey 并发获取同一 userID 锁不产生死锁/重复对象。
func TestGetUserCredMu_ConcurrentSetSameKey(t *testing.T) {
	const workers = 64
	var counter int
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu := getUserCredMu("20260001")
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	require.Equal(t, workers, counter)
}
