package credential

import "context"

// Resolver 凭证解析器：从请求上下文提取前端设备注入的子系统凭证。
// 服务端不再存储/解密子系统密码，所有凭证由前端设备持有。
type Resolver struct{}

// NewResolver 创建凭证解析器。
func NewResolver() *Resolver {
	return &Resolver{}
}

func (r *Resolver) resolveFromContext(ctx context.Context, _, sysCode, notBoundMsg string) (account, password string, err error) {
	creds := SystemCredsFromContext(ctx, sysCode)
	if creds == nil {
		return "", "", errNotBound(notBoundMsg)
	}
	return creds.Account, creds.Password, nil
}

// ResolveByUserID 从 context 提取指定子系统的凭证。
func (r *Resolver) ResolveByUserID(ctx context.Context, id, sysCode, notBoundMsg string) (string, string, error) {
	return r.resolveFromContext(ctx, id, sysCode, notBoundMsg)
}

// ResolveByUsername 从 context 提取指定子系统的凭证。
func (r *Resolver) ResolveByUsername(ctx context.Context, username, sysCode, notBoundMsg string) (string, string, error) {
	return r.resolveFromContext(ctx, username, sysCode, notBoundMsg)
}

// RequireBinding 检查 context 中是否存在指定子系统的凭证。
func (r *Resolver) RequireBinding(ctx context.Context, _, sysCode, notBoundMsg string) error {
	if SystemCredsFromContext(ctx, sysCode) != nil {
		return nil
	}
	return errNotBound(notBoundMsg)
}

// GetBinding 从 context 构造绑定元数据。不再查询数据库。
func (r *Resolver) GetBinding(ctx context.Context, userID, sysCode string) (*BindingInfo, error) {
	creds := SystemCredsFromContext(ctx, sysCode)
	if creds == nil {
		return nil, errNotBound("未绑定")
	}
	return &BindingInfo{UserID: userID, SysCode: sysCode, Username: creds.Account, VpnEnabled: creds.VpnEnabled}, nil
}
