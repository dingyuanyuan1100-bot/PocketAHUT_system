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

// RequireBindingRow 验证用户仍绑定指定系统并返回该行（不解密凭证）。
// 未绑定时返回 NOT_BOUND，查询本身失败返回 DB_ERROR；
// 需要同时读取绑定字段（如 vpnEnabled）做路由决策时用它，避免再查一次库。
func (r *Resolver) RequireBindingRow(ctx context.Context, userID, sysCode, notBoundMsg string) (*extSysUserDB.SysUser, *apperror.AppError) {
	rec, err := r.repo.GetSysUserByUserID(ctx, userID, sysCode)
	if errors.Is(err, dbutil.ErrNotFound) {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, notBoundMsg)
	}
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "查询绑定状态失败", err)
	}
	return rec, nil
}

// RequireBinding 验证用户仍绑定指定系统，不解密凭证。
// 缓存/session 只能在该 authority check 通过后复用。
func (r *Resolver) RequireBinding(ctx context.Context, userID, sysCode, notBoundMsg string) error {
	// 注意：不得直接 `return err`，typed-nil 的 *AppError 会让调用方误判为非 nil。
	if _, appErr := r.RequireBindingRow(ctx, userID, sysCode, notBoundMsg); appErr != nil {
		return appErr
	}
	return nil
}
