package session

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/domye/campus/pkg/logger"
	"golang.org/x/sync/singleflight"
)

// CachedCredential 外部系统凭证（Cookie 集合）。
type CachedCredential struct {
	Cookies map[string]string `json:"cookies,omitempty"`
}

// CredentialManager 外部系统凭证管理器：JSON Cookie 存储 + 并发合并登录。
type CredentialManager struct {
	namespace string
	get       func(ctx context.Context, key string) (token string, found bool, err error)
	set       func(ctx context.Context, key, token string) error
	group     singleflight.Group
}

// TokenCredentialRepo 按 (key, sysCode) 维度存取 token 字符串的凭证仓储。
type TokenCredentialRepo interface {
	Get(ctx context.Context, key, sysCode string) (token string, found bool, err error)
	Set(ctx context.Context, key, sysCode, token string) error
}

// NewSysCredentialManager 基于按 sysCode 存取的 token 仓储构造凭证管理器。
func NewSysCredentialManager(sysCode string, repo TokenCredentialRepo) *CredentialManager {
	return NewCredentialManager(sysCode,
		func(ctx context.Context, key string) (string, bool, error) { return repo.Get(ctx, key, sysCode) },
		func(ctx context.Context, key, token string) error { return repo.Set(ctx, key, sysCode, token) },
	)
}

// NewCredentialManager 构造凭证管理器。
func NewCredentialManager(namespace string,
	get func(ctx context.Context, key string) (token string, found bool, err error),
	set func(ctx context.Context, key, token string) error,
) *CredentialManager {
	return &CredentialManager{namespace: namespace, get: get, set: set}
}

// Ensure 确保凭证有效：优先读缓存，缺失/失效时合并登录并回写。
// 支持并发调用：同 key 并发只触发一次登录（singleflight）。
// force=true 时跳过缓存强制登录（供会话过期重试），登录后覆盖写回缓存。
func (m *CredentialManager) Ensure(ctx context.Context, key string, force bool, loginFn func(ctx context.Context) (*CachedCredential, error)) (*CachedCredential, error) {
	return m.EnsureWithCacheGuard(ctx, key, force, nil, loginFn)
}

// EnsureWithCacheGuard 与 Ensure 相同，但仅在准备复用已有缓存时执行 cacheGuard。
// 适用于“缓存只是性能层、外部 authority 仍需确认”的场景；cache miss/force-login
// 由 loginFn 自身完成 authority 校验，避免重复查询。
//
// 并发语义：同一 key 的并发调用合并为一次登录（singleflight）；该次登录由**首个调用者**
// 的 ctx 驱动，它被取消时等待者会一并拿到取消错误（下次调用重新登录自愈）。
// 存储读失败原样上抛，不降级为 cache miss。
func (m *CredentialManager) EnsureWithCacheGuard(
	ctx context.Context,
	key string,
	force bool,
	cacheGuard func(context.Context) error,
	loginFn func(ctx context.Context) (*CachedCredential, error),
) (*CachedCredential, error) {
	// group key 带命名空间：隔离不同系统（学号可能相同）；force 用独立 key 避免复用正常路径的旧缓存。
	groupKey := m.namespace + ":" + key
	if force {
		return m.doOnce(groupKey+":force", func() (*CachedCredential, error) {
			return m.loginAndSave(ctx, key, loginFn)
		})
	}
	return m.doOnce(groupKey, func() (*CachedCredential, error) {
		cred, err := m.load(ctx, key)
		if err != nil {
			// 仓储读失败必须上抛：当成 cache miss 会在 Redis 故障时对每个请求触发上游登录。
			return nil, err
		}
		if cred == nil {
			return m.loginAndSave(ctx, key, loginFn)
		}
		// 缓存只是性能层：只有 authority（绑定）仍有效时才能复用。
		if cacheGuard != nil {
			if err := cacheGuard(ctx); err != nil {
				return nil, err
			}
		}
		return cred, nil
	})
}

// Save 直接回写凭证（绑定、会话更新等场景，不经过登录）。
func (m *CredentialManager) Save(ctx context.Context, key string, cred *CachedCredential) error {
	data, err := json.Marshal(cred.Cookies)
	if err != nil {
		return err
	}
	return m.set(ctx, key, string(data))
}

// doOnce 按 key 合并并发执行（singleflight 封装，消除类型断言噪音）。
func (m *CredentialManager) doOnce(key string, fn func() (*CachedCredential, error)) (*CachedCredential, error) {
	v, err, _ := m.group.Do(key, func() (any, error) { return fn() })
	if err != nil {
		return nil, err
	}
	cred, ok := v.(*CachedCredential)
	if !ok {
		return nil, fmt.Errorf("凭证缓存类型异常: %T", v)
	}
	// singleflight 会把同一个 *CachedCredential 交给所有等待者，而调用方会就地写入
	// Cookies（如 jwxt 更新 sessionID、Save 反序列化）。一律返回私有副本，
	// 避免跨请求共享同一 map 导致 concurrent map write（进程 fatal）。
	return &CachedCredential{Cookies: maps.Clone(cred.Cookies)}, nil
}

func (m *CredentialManager) load(ctx context.Context, key string) (*CachedCredential, error) {
	token, found, err := m.get(ctx, key)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	var cookies map[string]string
	if err := json.Unmarshal([]byte(token), &cookies); err != nil {
		// 内容不可解析（历史脏数据/存储格式变更）视为 miss：由登录路径重建，而不是硬失败。
		return nil, nil
	}
	return &CachedCredential{Cookies: cookies}, nil
}

// loginAndSave 执行登录并回写缓存；保存失败仅记录日志。
func (m *CredentialManager) loginAndSave(ctx context.Context, key string, loginFn func(ctx context.Context) (*CachedCredential, error)) (*CachedCredential, error) {
	fresh, err := loginFn(ctx)
	if err != nil {
		return nil, err
	}
	if err := m.Save(ctx, key, fresh); err != nil {
		logger.SysError("保存凭证失败: " + err.Error())
	}
	return fresh, nil
}
