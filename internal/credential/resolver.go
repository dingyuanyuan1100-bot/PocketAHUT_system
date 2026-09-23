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

// GetBinding 查询绑定元数据。DB 有记录时返回（含 VpnEnabled 等配置），
// DB 无记录但 context 有凭证时构造最小绑定记录。
func (r *Resolver) GetBinding(ctx context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
	// 优先查 DB（保留 VpnEnabled 等元数据）
	if r.repo != nil {
		if rec, err := r.repo.GetSysUserByUserID(ctx, userID, sysCode); err == nil {
			return rec, nil
		}
	}
	// DB 无记录但 context 有凭证 → 前端已绑定
	if creds := SystemCredsFromContext(ctx, sysCode); creds != nil {
		return &extSysUserDB.SysUser{UserID: userID, SysCode: sysCode, Username: creds.Account}, nil
	}
	return nil, errNotBound("未绑定")
}
