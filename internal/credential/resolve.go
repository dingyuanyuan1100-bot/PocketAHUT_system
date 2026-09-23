package credential

import "context"

// ResolveCreds 从 context 提取指定子系统的凭证。
// 返回 (account, password, error)；未绑定时返回 errNotBound。
func ResolveCreds(ctx context.Context, sysCode, notBoundMsg string) (account, password string, err error) {
	creds := SystemCredsFromContext(ctx, sysCode)
	if creds == nil {
		return "", "", errNotBound(notBoundMsg)
	}
	return creds.Account, creds.Password, nil
}

// RequireBinding 检查 context 中是否存在指定子系统的凭证。
func RequireBinding(ctx context.Context, sysCode, notBoundMsg string) error {
	if SystemCredsFromContext(ctx, sysCode) != nil {
		return nil
	}
	return errNotBound(notBoundMsg)
}

// GetBinding 从 context 构造绑定元数据。
func GetBinding(ctx context.Context, userID, sysCode string) (*BindingInfo, error) {
	creds := SystemCredsFromContext(ctx, sysCode)
	if creds == nil {
		return nil, errNotBound("未绑定")
	}
	return &BindingInfo{UserID: userID, SysCode: sysCode, Username: creds.Account, VpnEnabled: creds.VpnEnabled}, nil
}
