package credential

import (
	"context"
	"errors"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
)

// decryptSysCredPassword 解密子系统绑定密码并统一错误包装。
func decryptSysCredPassword(encrypted string) (string, *apperror.AppError) {
	plain, err := DecryptSysPassword(encrypted)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeInternal, "解密子系统密码失败", err)
	}
	return plain, nil
}

// saveSysCredPassword 加密并保存子系统绑定。
func saveSysCredPassword(ctx context.Context, repo extSysUserDB.ExtUserRepoInterface, userID, sysCode, account, password string) *apperror.AppError {
	encrypted, err := EncryptSysPassword(password)
	if err != nil {
		return apperror.WrapAppError(apperror.ErrCodeInternal, "密码加密失败", err)
	}
	if err := repo.UpsertSysUser(ctx, userID, sysCode, account, encrypted); err != nil {
		return apperror.WrapAppError(apperror.ErrCodeDBError, "保存绑定信息失败", err)
	}
	return nil
}

// resolveCredsByUserID 按 userID 查询绑定凭证并解密。
// notBoundMsg 为未绑定时的完整错误文案。
func resolveCredsByUserID(ctx context.Context, repo extSysUserDB.ExtUserRepoInterface, userID, sysCode, notBoundMsg string) (account, password string, err error) {
	return resolveCreds(ctx, repo.GetSysUserByUserID, userID, sysCode, notBoundMsg)
}

// resolveCredsByUsername 按 username 查询绑定凭证并解密。
func resolveCredsByUsername(ctx context.Context, repo extSysUserDB.ExtUserRepoInterface, username, sysCode, notBoundMsg string) (account, password string, err error) {
	return resolveCreds(ctx, repo.GetSysUserByUsername, username, sysCode, notBoundMsg)
}

// resolveCreds 通用凭证解析：按 finder 查询绑定记录并解密。
// 未命中才报「未绑定」；查询本身失败必须报 DBError，否则 DB 故障会被误报为未绑定。
type sysUserFinder func(ctx context.Context, identifier, sysCode string) (*extSysUserDB.SysUser, error)

func resolveCreds(ctx context.Context, finder sysUserFinder, identifier, sysCode, notBoundMsg string) (account, password string, err error) {
	rec, err := finder(ctx, identifier, sysCode)
	if errors.Is(err, dbutil.ErrNotFound) {
		return "", "", apperror.NewAppError(apperror.ErrCodeNotBound, notBoundMsg)
	}
	if err != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeDBError, "查询绑定信息失败", err)
	}
	return ResolveSysUserCreds(rec)
}

// ResolveSysUserCreds 从已查询的绑定记录解密账号密码。
func ResolveSysUserCreds(rec *extSysUserDB.SysUser) (account, password string, err error) {
	plain, derr := decryptSysCredPassword(rec.Password)
	if derr != nil {
		return "", "", derr
	}
	return rec.Username, plain, nil
}
