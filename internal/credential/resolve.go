package credential

import (
	"context"

	"github.com/domye/campus/pkg/apperror"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
)

// DecryptSysCredPassword 解密子系统绑定密码并统一错误包装。
func DecryptSysCredPassword(encrypted string) (string, *apperror.AppError) {
	plain, err := DecryptSysPassword(encrypted)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeInternal, "解密子系统密码失败", err)
	}
	return plain, nil
}

// SaveSysCredPassword 加密并保存子系统绑定。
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

// ResolveCredsByUserID 按 userID 查询绑定凭证并解密。
// notBoundMsg 为未绑定时的完整错误文案。
func ResolveCredsByUserID(ctx context.Context, repo extSysUserDB.ExtUserRepoInterface, userID, sysCode, notBoundMsg string) (account, password string, err error) {
	return resolveCreds(ctx, repo.GetSysUserByUserID, userID, sysCode, notBoundMsg)
}

// ResolveCredsByUsername 按 username 查询绑定凭证并解密。
func ResolveCredsByUsername(ctx context.Context, repo extSysUserDB.ExtUserRepoInterface, username, sysCode, notBoundMsg string) (account, password string, err error) {
	return resolveCreds(ctx, repo.GetSysUserByUsername, username, sysCode, notBoundMsg)
}

// resolveCreds 通用凭证解析：按 finder 查询绑定记录并解密。
type sysUserFinder func(ctx context.Context, identifier, sysCode string) (*extSysUserDB.SysUser, error)

func resolveCreds(ctx context.Context, finder sysUserFinder, identifier, sysCode, notBoundMsg string) (account, password string, err error) {
	rec, err := finder(ctx, identifier, sysCode)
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
