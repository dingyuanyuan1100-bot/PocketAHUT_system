package credential

import "context"

// ctxKeySystemCredsMap 请求上下文中注入的所有子系统凭证（由前端设备持有）。
// middleware 从 X-System-Creds 请求头解析后写入；resolver 按 sysCode 读取。
type ctxKeySystemCredsMap struct{}

// SystemCreds 前端设备持有的子系统凭证。
type SystemCreds struct {
	Account     string `json:"account"`
	Password    string `json:"password"`
	VpnEnabled bool   `json:"vpn_enabled,omitempty"`
}

// SystemCredsMap sysCode → 凭证的映射（一次请求携带所有本地凭证）。
type SystemCredsMap map[string]*SystemCreds

// WithSystemCredsMap 将子系统凭证 map 注入请求上下文。
func WithSystemCredsMap(ctx context.Context, credsMap SystemCredsMap) context.Context {
	return context.WithValue(ctx, ctxKeySystemCredsMap{}, credsMap)
}

// SystemCredsFromContext 从请求上下文提取指定子系统的凭证。
// 无注入或指定 sysCode 不存在时返回 nil（调用方应回退到 DB 或报未绑定）。
func SystemCredsFromContext(ctx context.Context, sysCode string) *SystemCreds {
	credsMap, _ := ctx.Value(ctxKeySystemCredsMap{}).(SystemCredsMap)
	if credsMap == nil {
		return nil
	}
	return credsMap[sysCode]
}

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
