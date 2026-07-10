package ext_sys_user

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

// SysCredential 子系统凭证
type SysCredential struct {
	Token     string `json:"token"`
	BindTime  int64  `json:"bind_time"`
	UpdatedAt int64  `json:"updated_at"`
}

// SysCredentials 用户所有子系统凭证
type SysCredentials map[string]*SysCredential

const (
	// SysCredentialKeyPrefix Redis key 前缀
	SysCredentialKeyPrefix = "campus:sys_cred:"
	// SysCredentialExpiration 凭证过期时间（7天，与 JWT 一致）
	SysCredentialExpiration = 7 * 24 * time.Hour
)

// 子系统代码常量
const (
	JwxtSysCode   = "jwxt"
	DormSysCode   = "dorm"
	VpnCasSysCode = "vpncas"
)

// ---------- Repo ----------

type SysCredentialRepo struct {
	rdb *goredis.Client
}

var Default SysCredentialRepo

func SetRDB(rdb *goredis.Client) {
	Default = SysCredentialRepo{rdb: rdb}
}

// sysCredentialKey 获取用户子系统凭证的 Redis key
func sysCredentialKey(userID string) string {
	return fmt.Sprintf("%s%s", SysCredentialKeyPrefix, userID)
}

// Get 从 Redis 获取指定子系统的凭证
func (r *SysCredentialRepo) Get(ctx context.Context, userID, sysCode string) (*SysCredential, error) {
	if r.rdb == nil {
		return nil, fmt.Errorf("redis 未启用")
	}
	key := sysCredentialKey(userID)

	var creds SysCredentials
	if err := r.getJSON(ctx, key, &creds); err != nil {
		return nil, err
	}

	return creds[sysCode], nil
}

// All 从 Redis 获取用户所有子系统凭证
func (r *SysCredentialRepo) All(ctx context.Context, userID string) (SysCredentials, error) {
	if r.rdb == nil {
		return nil, fmt.Errorf("redis 未启用")
	}
	key := sysCredentialKey(userID)

	var creds SysCredentials
	if err := r.getJSON(ctx, key, &creds); err != nil {
		return make(SysCredentials), nil
	}

	return creds, nil
}

// perUserMu 按用户粒度的互斥锁，保护 Set / Delete 的 read-modify-write 序列
var perUserMu sync.Map

func getUserCredMu(userID string) *sync.Mutex {
	mu, _ := perUserMu.LoadOrStore(userID, &sync.Mutex{})
	return mu.(*sync.Mutex)
}

// Set 设置指定子系统的凭证
func (r *SysCredentialRepo) Set(ctx context.Context, userID, sysCode, token string) error {
	if r.rdb == nil {
		return fmt.Errorf("redis 未启用")
	}
	mu := getUserCredMu(userID)
	mu.Lock()
	defer mu.Unlock()

	key := sysCredentialKey(userID)

	creds, err := r.All(ctx, userID)
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	if creds[sysCode] == nil {
		creds[sysCode] = &SysCredential{
			BindTime: now,
		}
	}
	creds[sysCode].Token = token
	creds[sysCode].UpdatedAt = now

	return r.setJSON(ctx, key, creds, SysCredentialExpiration)
}

// Delete 删除指定子系统的凭证
func (r *SysCredentialRepo) Delete(ctx context.Context, userID, sysCode string) error {
	if r.rdb == nil {
		return fmt.Errorf("redis 未启用")
	}
	mu := getUserCredMu(userID)
	mu.Lock()
	defer mu.Unlock()

	key := sysCredentialKey(userID)

	creds, err := r.All(ctx, userID)
	if err != nil {
		return err
	}

	delete(creds, sysCode)

	if len(creds) == 0 {
		return r.rdb.Del(ctx, key).Err()
	}

	return r.setJSON(ctx, key, creds, SysCredentialExpiration)
}

// ---------- 电费系统公共凭证 ----------

const (
	// ElectricityCredentialKey 电费系统凭证 Redis key
	ElectricityCredentialKey = "campus:electricity:credential"
)

// GetElectricityCredential 从 Redis 获取电费系统公共凭证
func (r *SysCredentialRepo) GetElectricityCredential(ctx context.Context) (map[string]string, error) {
	if r.rdb == nil {
		return nil, fmt.Errorf("redis 未启用")
	}
	var cookies map[string]string
	if err := r.getJSON(ctx, ElectricityCredentialKey, &cookies); err != nil {
		return nil, err
	}
	return cookies, nil
}

// SetElectricityCredential 设置电费系统公共凭证
func (r *SysCredentialRepo) SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	if r.rdb == nil {
		return fmt.Errorf("redis 未启用")
	}
	return r.setJSON(ctx, ElectricityCredentialKey, cookies, SysCredentialExpiration)
}

// ---------- 内部 ----------

func (r *SysCredentialRepo) getJSON(ctx context.Context, key string, dest any) error {
	data, err := r.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

func (r *SysCredentialRepo) setJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}
	return r.rdb.Set(ctx, key, data, ttl).Err()
}
