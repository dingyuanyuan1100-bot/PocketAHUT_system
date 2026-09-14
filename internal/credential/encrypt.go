package credential

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/crypto"
)

const sysPasswordCipherPrefix = "enc:v1:"

var ErrSysPasswordEncryptKeyMissing = errors.New("database.sys_password_encrypt_key 未配置")

type StoredPasswordFormat string

const (
	PasswordFormatV1               StoredPasswordFormat = "v1"
	PasswordFormatLegacyCiphertext StoredPasswordFormat = "legacy_ciphertext"
	PasswordFormatLegacyPlaintext  StoredPasswordFormat = "legacy_plaintext"
)

// derivedKeyCache 按 passphrase 缓存派生密钥。
// sysPasswordKey 位于每次凭证加解密路径上，重复做 SHA-256 派生（及配置复制）是纯开销；
// 按 passphrase 为键同时保证测试/多配置场景下不同密钥互不串用。
var derivedKeyCache sync.Map // passphrase string -> []byte

// sysPasswordKey 返回当前配置对应的 AES-256 密钥（只读，调用方不得修改）。
func sysPasswordKey() ([]byte, error) {
	passphrase := strings.TrimSpace(config.GetConfig().Database.SysPasswordEncryptKey)
	if passphrase == "" {
		return nil, ErrSysPasswordEncryptKeyMissing
	}
	if cached, ok := derivedKeyCache.Load(passphrase); ok {
		key, ok := cached.([]byte)
		if ok {
			return key, nil
		}
	}
	key := crypto.DeriveKey(passphrase)
	derivedKeyCache.Store(passphrase, key)
	return key, nil
}

// EncryptSysPassword 使用带版本前缀的 AES-256-GCM 加密子系统密码。
// 前缀将 current ciphertext 与历史裸密文/明文明确区分，便于迁移和严格校验。
func EncryptSysPassword(password string) (string, error) {
	key, err := sysPasswordKey()
	if err != nil {
		return "", err
	}
	ciphertext, err := crypto.EncryptSecret(password, key)
	if err != nil {
		return "", err
	}
	return sysPasswordCipherPrefix + ciphertext, nil
}

// inspectStoredSysPassword 分类并解密数据库中的历史/current password 值。
// current v1 ciphertext 必须通过 GCM authentication；认证失败绝不降级为明文。
func inspectStoredSysPassword(stored string) (string, StoredPasswordFormat, error) {
	key, err := sysPasswordKey()
	if err != nil {
		return "", "", err
	}

	if strings.HasPrefix(stored, sysPasswordCipherPrefix) {
		plain, err := crypto.DecryptSecret(strings.TrimPrefix(stored, sysPasswordCipherPrefix), key)
		if err != nil {
			return "", PasswordFormatV1, fmt.Errorf("v1 子系统密码认证失败: %w", err)
		}
		return plain, PasswordFormatV1, nil
	}

	// 2026-08-22 之前/迁移期写入的 AES-GCM 值没有版本前缀。
	if plain, err := crypto.DecryptSecret(stored, key); err == nil {
		return plain, PasswordFormatLegacyCiphertext, nil
	}

	// 最早历史数据可能是明文。仅无前缀值允许此兼容路径；migration 工具会将其升级为 v1。
	return stored, PasswordFormatLegacyPlaintext, nil
}

// DecryptSysPassword 解密子系统密码。
// legacy 无前缀值暂时兼容；v1 值严格认证，不允许 corruption/tampering 回退为明文。
func DecryptSysPassword(stored string) (string, error) {
	plain, _, err := inspectStoredSysPassword(stored)
	return plain, err
}

// InspectStoredSysPassword 只返回格式，不暴露明文，用于 migration/report tooling。
func InspectStoredSysPassword(stored string) (StoredPasswordFormat, error) {
	_, format, err := inspectStoredSysPassword(stored)
	return format, err
}

// UpgradeStoredSysPassword 将 legacy 裸密文或明文升级为 current v1 ciphertext。
// 已是 v1 时只验证 authentication 并原样返回。
func UpgradeStoredSysPassword(stored string) (upgraded string, format StoredPasswordFormat, changed bool, err error) {
	plain, format, err := inspectStoredSysPassword(stored)
	if err != nil {
		return "", format, false, err
	}
	if format == PasswordFormatV1 {
		return stored, format, false, nil
	}
	upgraded, err = EncryptSysPassword(plain)
	if err != nil {
		return "", format, false, err
	}
	return upgraded, format, true, nil
}
