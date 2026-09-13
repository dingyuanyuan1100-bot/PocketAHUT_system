package credential

import (
	"context"
	"errors"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
)

// Resolver 凭证解析器：封装 extSysUserRepo 依赖，提供统一的凭证解析接口。
// 各业务模块通过 seam 依赖此 module，而非直接调用裸函数。
type Resolver struct {
	repo extSysUserDB.ExtUserRepoInterface
}

// NewResolver 创建凭证解析器。
func NewResolver(repo extSysUserDB.ExtUserRepoInterface) *Resolver {
	return &Resolver{repo: repo}
}

// ResolveByUserID 按 userID 查询绑定凭证并解密。
func (r *Resolver) ResolveByUserID(ctx context.Context, userID, sysCode, notBoundMsg string) (account, password string, err error) {
	return resolveCredsByUserID(ctx, r.repo, userID, sysCode, notBoundMsg)
}

// ResolveByUsername 按 username 查询绑定凭证并解密。
func (r *Resolver) ResolveByUsername(ctx context.Context, username, sysCode, notBoundMsg string) (account, password string, err error) {
	return resolveCredsByUsername(ctx, r.repo, username, sysCode, notBoundMsg)
}

// Save 加密并保存子系统绑定。
func (r *Resolver) Save(ctx context.Context, userID, sysCode, account, password string) *apperror.AppError {
	return saveSysCredPassword(ctx, r.repo, userID, sysCode, account, password)
}

// GetBinding 按 userID 查询子系统绑定记录（不解密，用于读取 vpnEnabled 等配置状态）。
func (r *Resolver) GetBinding(ctx context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
	return r.repo.GetSysUserByUserID(ctx, userID, sysCode)
}

// RequireBinding 验证用户仍绑定指定系统，不解密凭证。
// 缓存/session 只能在该 authority check 通过后复用。
func (r *Resolver) RequireBinding(ctx context.Context, userID, sysCode, notBoundMsg string) error {
	_, err := r.repo.GetSysUserByUserID(ctx, userID, sysCode)
	if errors.Is(err, dbutil.ErrNotFound) {
		return apperror.NewAppError(apperror.ErrCodeNotBound, notBoundMsg)
	}
	if err != nil {
		return apperror.WrapAppError(apperror.ErrCodeDBError, "查询绑定状态失败", err)
	}
	return nil
}
