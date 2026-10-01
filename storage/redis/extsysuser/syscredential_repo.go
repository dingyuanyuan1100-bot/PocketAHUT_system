package extsysuser

import (
	"context"
	"fmt"
	"hash/fnv"
	"sync"
	"time"

	cryptoUtil "github.com/domye/campus/pkg/crypto"
	"github.com/domye/campus/pkg/strutil"
	"github.com/domye/campus/storage/redis"
)

// SysCredential 子系统凭证
type SysCredential struct {
	Token     string `json:"token"`
	UpdatedAt int64  `json:"updated_at"`
}

// SysCredentials 用户所有子系统凭证
type SysCredentials map[string]*SysCredential

const (
	SysCredentialKeyPrefix  = "campus:sys_cred:"
	SysCredentialExpiration = 7 * 24 * time.Hour
)

// 子系统代码（sysCode）定义在 internal/credential——本包只是按该 key 持久化，
// 不做命名。

// ---------- Repo ----------

type SysCredentialRepo struct {
	rc     *redis.Client
	aesKey []byte // AES-GCM 密钥，nil 时不加密（测试场景）
}

// NewSysCredentialRepo 创建子系统凭证仓库。
// encryptionSecret 为加密密钥原文，传空字符串时跳过加密（兼容测试环境）。
func NewSysCredentialRepo(client *redis.Client, encryptionSecret string) *SysCredentialRepo {
	var key []byte
	if encryptionSecret != "" {
		key = cryptoUtil.DeriveKey(encryptionSecret)
	}
	return &SysCredentialRepo{rc: client, aesKey: key}
}

func sysCredentialKey(userID string) string {
	return strutil.Build(SysCredentialKeyPrefix, userID)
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
	sc := creds[sysCode]
	if sc == nil {
		return nil, nil
	}
	if r.aesKey != nil {
		plaintext, err := cryptoUtil.DecryptSecret(sc.Token, r.aesKey)
		if err != nil {
			// 不得静默返回密文：密钥轮换/数据损坏时 base64 密文会被当成明文 token
			// 送去上游认证，全量失败且无法定位。
			return nil, fmt.Errorf("凭证解密失败: %w", err)
		}
		sc.Token = plaintext
	}
	return sc, nil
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
		creds[sysCode] = &SysCredential{}
	}
	storeToken := token
	if r.aesKey != nil {
		encrypted, err := cryptoUtil.EncryptSecret(token, r.aesKey)
		if err != nil {
			return err
		}
		storeToken = encrypted
	}
	creds[sysCode].Token = storeToken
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
