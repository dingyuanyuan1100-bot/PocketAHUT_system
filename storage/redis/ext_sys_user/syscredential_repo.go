package ext_sys_user

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/domye/campus/storage/redis"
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
	SysCredentialKeyPrefix  = "campus:sys_cred:"
	SysCredentialExpiration = 7 * 24 * time.Hour
)

const (
	JwxtSysCode   = "jwxt"
	DormSysCode   = "dorm"
	VpnCasSysCode = "vpncas"
)

// ---------- 包级默认实例 ----------

// Deprecated: 全局默认实例，供 client/electricity_client.go 向后兼容。
// 新代码应通过 DI 注入 *SysCredentialRepo。
var Default *SysCredentialRepo

// Deprecated: 使用 DI 注入替代全局默认实例。
func SetDefault(r *SysCredentialRepo) { Default = r }

// Deprecated: 包级函数，供 client/electricity_client.go 向后兼容。
// 新代码应使用 (*SysCredentialRepo).GetElectricityCredential。
func GetElectricityCredential(ctx context.Context) (map[string]string, error) {
	return Default.GetElectricityCredential(ctx)
}

// Deprecated: 包级函数，供 client/electricity_client.go 向后兼容。
// 新代码应使用 (*SysCredentialRepo).SetElectricityCredential。
func SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return Default.SetElectricityCredential(ctx, cookies)
}

// ---------- Repo ----------

type SysCredentialRepo struct {
	rc *redis.Client
}

// NewSysCredentialRepo 创建子系统凭证仓库
func NewSysCredentialRepo(client *goredis.Client) *SysCredentialRepo {
	return &SysCredentialRepo{rc: redis.NewClient(client)}
}

func sysCredentialKey(userID string) string {
	return fmt.Sprintf("%s%s", SysCredentialKeyPrefix, userID)
}

func (r *SysCredentialRepo) Get(ctx context.Context, userID, sysCode string) (*SysCredential, error) {
	key := sysCredentialKey(userID)
	var creds SysCredentials
	if err := r.rc.GetJSON(ctx, key, &creds); err != nil {
		if r.rc.IsNil(err) {
			return nil, nil
		}
		return nil, err
	}
	return creds[sysCode], nil
}

func (r *SysCredentialRepo) All(ctx context.Context, userID string) (SysCredentials, error) {
	key := sysCredentialKey(userID)
	var creds SysCredentials
	if err := r.rc.GetJSON(ctx, key, &creds); err != nil {
		if r.rc.IsNil(err) {
			return make(SysCredentials), nil
		}
		return nil, err
	}
	return creds, nil
}

var perUserMu sync.Map

func getUserCredMu(userID string) *sync.Mutex {
	mu, _ := perUserMu.LoadOrStore(userID, &sync.Mutex{})
	return mu.(*sync.Mutex)
}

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
		creds[sysCode] = &SysCredential{BindTime: now}
	}
	creds[sysCode].Token = token
	creds[sysCode].UpdatedAt = now

	return r.rc.SetJSON(ctx, key, creds, SysCredentialExpiration)
}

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
		return r.rc.Del(ctx, key)
	}
	return r.rc.SetJSON(ctx, key, creds, SysCredentialExpiration)
}

// ---------- 电费系统公共凭证 ----------

const ElectricityCredentialKey = "campus:electricity:credential"

func (r *SysCredentialRepo) GetElectricityCredential(ctx context.Context) (map[string]string, error) {
	var cookies map[string]string
	if err := r.rc.GetJSON(ctx, ElectricityCredentialKey, &cookies); err != nil {
		return nil, err
	}
	return cookies, nil
}

func (r *SysCredentialRepo) SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return r.rc.SetJSON(ctx, ElectricityCredentialKey, cookies, SysCredentialExpiration)
}
