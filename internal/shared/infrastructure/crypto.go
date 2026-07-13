package infrastructure

import (
	"errors"
	"strings"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/crypto"
	"gorm.io/gorm"
)

// EncryptSysPassword 使用 AES-256-GCM 加密子系统密码
func EncryptSysPassword(password string) (string, error) {
	passphrase := config.GetConfig().Database.SysPasswordEncryptKey
	if passphrase == "" {
		return password, nil // 未配置密钥，不加密
	}
	return crypto.EncryptSecret(password, crypto.DeriveKey(passphrase))
}

// DecryptSysPassword 使用 AES-256-GCM 解密子系统密码
func DecryptSysPassword(encrypted string) (string, error) {
	passphrase := config.GetConfig().Database.SysPasswordEncryptKey
	if passphrase == "" {
		return encrypted, nil // 未配置密钥，视为明文
	}
	return crypto.DecryptSecret(encrypted, crypto.DeriveKey(passphrase))
}

// IsDuplicateKeyError 判断是否为数据库唯一键冲突错误
func IsDuplicateKeyError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") ||
		strings.Contains(msg, "1062") ||
		strings.Contains(msg, "unique constraint")
}
