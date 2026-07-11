package ext_sys_user

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/domye/campus/storage/redis"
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

// ---------- 包级默认实例 ----------

var Default = NewSysCredentialRepo()

// GetElectricityCredential 从 Redis 获取电费系统公共凭证（包级函数，供 client 兼容）
func GetElectricityCredential(ctx context.Context) (map[string]string, error) {
	return Default.GetElectricityCredential(ctx)
}

// SetElectricityCredential 设置电费系统公共凭证（包级函数，供 client 兼容）
func SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return Default.SetElectricityCredential(ctx, cookies)
}

// ---------- Repo ----------

type SysCredentialRepo struct{}

func NewSysCredentialRepo() *SysCredentialRepo {
	return &SysCredentialRepo{}
}

// sysCredentialKey 获取用户子系统凭证的 Redis key
func sysCredentialKey(userID string) string {
	return fmt.Sprintf("%s%s", SysCredentialKeyPrefix, userID)
}

// Get 从 Redis 获取指定子系统的凭证
func (r *SysCredentialRepo) Get(ctx context.Context, userID, sysCode string) (*SysCredential, error) {
	key := sysCredentialKey(userID)

	var creds SysCredentials
	if err := redis.GetJSON(ctx, key, &creds); err != nil {
		if redis.IsNil(err) {
			return nil, nil
		}
		return nil, err
	}

	return creds[sysCode], nil
}

// All 从 Redis 获取用户所有子系统凭证
func (r *SysCredentialRepo) All(ctx context.Context, userID string) (SysCredentials, error) {
	key := sysCredentialKey(userID)

	var creds SysCredentials
	if err := redis.GetJSON(ctx, key, &creds); err != nil {
		if redis.IsNil(err) {
			return make(SysCredentials), nil
		}
		return nil, err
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

	return redis.SetJSON(ctx, key, creds, SysCredentialExpiration)
}

// Delete 删除指定子系统的凭证
func (r *SysCredentialRepo) Delete(ctx context.Context, userID, sysCode string) error {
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
		return redis.Del(ctx, key)
	}

	return redis.SetJSON(ctx, key, creds, SysCredentialExpiration)
}

// ---------- 电费系统公共凭证 ----------

const (
	// ElectricityCredentialKey 电费系统凭证 Redis key
	ElectricityCredentialKey = "campus:electricity:credential"
)

// GetElectricityCredential 从 Redis 获取电费系统公共凭证
func (r *SysCredentialRepo) GetElectricityCredential(ctx context.Context) (map[string]string, error) {
	var cookies map[string]string
	if err := redis.GetJSON(ctx, ElectricityCredentialKey, &cookies); err != nil {
		return nil, err
	}
	return cookies, nil
}

// SetElectricityCredential 设置电费系统公共凭证
func (r *SysCredentialRepo) SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return redis.SetJSON(ctx, ElectricityCredentialKey, cookies, SysCredentialExpiration)
}
