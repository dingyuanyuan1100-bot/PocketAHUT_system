package infrastructure

import (
	"context"
	"errors"
	"strings"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/crypto"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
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

// DecryptSysCredPassword 解密子系统绑定密码并统一错误包装（各模块凭证解析复用）。
func DecryptSysCredPassword(encrypted string) (string, *apperror.AppError) {
	plain, err := DecryptSysPassword(encrypted)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeInternal, "解密子系统密码失败", err)
	}
	return plain, nil
}

// SaveSysCredPassword 加密并保存子系统绑定（统一错误语义，各模块 Bind 复用）。
func SaveSysCredPassword(ctx context.Context, repo extSysUserDB.ExtUserRepoInterface, userID, sysCode, account, password string) *apperror.AppError {
	encrypted, err := EncryptSysPassword(password)
	if err != nil {
		return apperror.WrapAppError(apperror.ErrCodeInternal, "密码加密失败", err)
	}
	if err := repo.UpsertSysUser(ctx, userID, sysCode, account, encrypted); err != nil {
		return apperror.WrapAppError(apperror.ErrCodeDBError, "保存绑定信息失败", err)
	}
	return nil
}

// ResolveCredsByUserID 按 userID 查询绑定凭证并解密（各模块凭证解析复用）。
// notBoundMsg 为未绑定时的完整错误文案，如 "智慧校园未绑定"。
func ResolveCredsByUserID(ctx context.Context, repo extSysUserDB.ExtUserRepoInterface, userID, sysCode, notBoundMsg string) (account, password string, err error) {
	rec, err := repo.GetSysUserByUserID(ctx, userID, sysCode)
	if err != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeNotBound, notBoundMsg, err)
	}
	return ResolveSysUserCreds(rec)
}

// ResolveCredsByUsername 按 username 查询绑定凭证并解密。
func ResolveCredsByUsername(ctx context.Context, repo extSysUserDB.ExtUserRepoInterface, username, sysCode, notBoundMsg string) (account, password string, err error) {
	rec, err := repo.GetSysUserByUsername(ctx, username, sysCode)
	if err != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeNotBound, notBoundMsg, err)
	}
	return ResolveSysUserCreds(rec)
}

// ResolveSysUserCreds 从已查询的绑定记录解密账号密码。
func ResolveSysUserCreds(rec *extSysUserDB.SysUser) (account, password string, err error) {
	plain, derr := DecryptSysCredPassword(rec.Password)
	if derr != nil {
		return "", "", derr
	}
	return rec.Username, plain, nil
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
