package credential

import (
	"context"

	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
)

// Resolver 凭证解析器：从请求上下文提取前端设备注入的子系统凭证。
// 服务端不再存储/解密子系统密码，所有凭证由前端设备持有。
type Resolver struct {
	repo extSysUserDB.ExtUserRepoInterface
}

// NewResolver 创建凭证解析器。repo 仅用于查询绑定元数据（如 VpnEnabled），不读密码。
func NewResolver(repo extSysUserDB.ExtUserRepoInterface) *Resolver {
	return &Resolver{repo: repo}
}

// ResolveByUserID 从 context 提取指定子系统的凭证。
func (r *Resolver) ResolveByUserID(ctx context.Context, _, sysCode, notBoundMsg string) (account, password string, err error) {
	creds := SystemCredsFromContext(ctx, sysCode)
	if creds == nil {
		return "", "", errNotBound(notBoundMsg)
	}
	return creds.Account, creds.Password, nil
}

// ResolveByUsername 从 context 提取指定子系统的凭证。
func (r *Resolver) ResolveByUsername(ctx context.Context, _, sysCode, notBoundMsg string) (account, password string, err error) {
	creds := SystemCredsFromContext(ctx, sysCode)
	if creds == nil {
		return "", "", errNotBound(notBoundMsg)
	}
	return creds.Account, creds.Password, nil
}

// RequireBinding 检查 context 中是否存在指定子系统的凭证。
func (r *Resolver) RequireBinding(ctx context.Context, _, sysCode, notBoundMsg string) error {
	if SystemCredsFromContext(ctx, sysCode) != nil {
		return nil
	}
	return errNotBound(notBoundMsg)
}

// GetBinding 查询绑定元数据（仅用于读取 VpnEnabled 等配置，不读密码）。
func (r *Resolver) GetBinding(ctx context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
	if r.repo == nil {
		return nil, errNotBound("未绑定")
	}
	return r.repo.GetSysUserByUserID(ctx, userID, sysCode)
}
