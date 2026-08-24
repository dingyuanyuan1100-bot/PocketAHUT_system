package credential

import (
	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/crypto"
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
