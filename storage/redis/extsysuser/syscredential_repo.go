package extsysuser

import (
	"context"
	"fmt"
	"hash/fnv"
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
	SysCredentialKeyPrefix  = "campus:sys_cred:"
	SysCredentialExpiration = 7 * 24 * time.Hour
)

// 子系统代码（sysCode）：`sys_cred:` 凭证哈希的字段名与 `sys_user.sys_code` 列的取值。
// 这是本命名空间的唯一来源——新增子系统只在此处加常量，不要在其他包另建一套。
const (
	JwxtSysCode        = "jwxt"
	DormSysCode        = "dorm"
	VpnCasSysCode      = "vpncas"
	ChaoxingSysCode    = "chaoxing"
	DrComSysCode       = "drcom"
	WiseSysCode        = "wise"
	ElectricitySysCode = "electricity"
)

// AllSysCodes 返回全部已登记的子系统代码。
// 供装配期校验（如绑定注册表的 key 必须属于本集合），避免出现「凭证层不认识」的 sysCode。
func AllSysCodes() []string {
	return []string{
		JwxtSysCode,
		DormSysCode,
		VpnCasSysCode,
		ChaoxingSysCode,
		DrComSysCode,
		WiseSysCode,
		ElectricitySysCode,
	}
}

// ---------- Repo ----------

type SysCredentialRepo struct {
	rc *redis.Client
}

// NewSysCredentialRepo 创建子系统凭证仓库
func NewSysCredentialRepo(client *redis.Client) *SysCredentialRepo {
	return &SysCredentialRepo{rc: client}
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

// credentialLockShards 凭证锁分片数。
const credentialLockShards = 64

var credentialLocks [credentialLockShards]sync.Mutex

// getUserCredMu 返回 userID 对应的分片锁。
// 支持并发调用；同一 userID 恒返回同一把锁（保护本进程内 read-modify-write）。
func getUserCredMu(userID string) *sync.Mutex {
	h := fnv.New32a()
	_, _ = h.Write([]byte(userID))
	return &credentialLocks[h.Sum32()%credentialLockShards]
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
