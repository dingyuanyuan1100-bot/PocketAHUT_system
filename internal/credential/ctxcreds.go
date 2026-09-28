package credential

import "context"

// ctxKeySystemCredsMap 请求上下文中注入的所有子系统凭证（由前端设备持有）。
// middleware 从 X-System-Creds 请求头解析后写入；resolver 按 sysCode 读取。
type ctxKeySystemCredsMap struct{}

// SystemCreds 前端设备持有的子系统凭证。
type SystemCreds struct {
	Account  string `json:"account"`
	Password string `json:"password"`
}

// SystemCredsMap sysCode → 凭证的映射（一次请求携带所有本地凭证）。
type SystemCredsMap map[string]*SystemCreds

// WithSystemCredsMap 将子系统凭证 map 注入请求上下文。
func WithSystemCredsMap(ctx context.Context, credsMap SystemCredsMap) context.Context {
	return context.WithValue(ctx, ctxKeySystemCredsMap{}, credsMap)
}

// SystemCredsFromContext 从请求上下文提取指定子系统的凭证。
// 无注入或指定 sysCode 不存在时返回 nil——需要「缺失即报错」请用 Require，
// 需要「缺失时留空」请用 AccountPassword。
func SystemCredsFromContext(ctx context.Context, sysCode string) *SystemCreds {
	credsMap, _ := ctx.Value(ctxKeySystemCredsMap{}).(SystemCredsMap)
	if credsMap == nil {
		return nil
	}
	return credsMap[sysCode]
}

// Require 取指定子系统凭证，缺失时返回 NOT_BOUND。
// 「凭证读取即缺失」这一情形下，未绑定错误只在此处构造，文案由 sysCode 派生
// （见 NotBoundMsg），避免各业务层自行拼错导致响应层/前端识别不到；
// 业务层另有前置条件（如缓存 miss）时不受此限。
func Require(ctx context.Context, sysCode string) (*SystemCreds, error) {
	creds := SystemCredsFromContext(ctx, sysCode)
	if creds == nil {
		return nil, errNotBound(NotBoundMsg(sysCode))
	}
	return creds, nil
}

// AccountPassword 取指定子系统的账密，缺失时返回空字符串。
// 用于“有则用、无则走缓存/兜底”的调用方；需要区分缺失请用 Require 或
// SystemCredsFromContext。
func AccountPassword(ctx context.Context, sysCode string) (account, password string) {
	creds := SystemCredsFromContext(ctx, sysCode)
	if creds == nil {
		return "", ""
	}
	return creds.Account, creds.Password
}
