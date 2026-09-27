// Package constants 提供跨模块共享的应用级常量（应用身份、上下文字段名）。
// 注意：上游系统的 HTTP 契约常量（base URL / 登录路径 / cookie 名 / UA / 公钥）不在本包，
// 见 internal/client/endpoints.go。
package constants

// contextKey 是一种自定义上下文键类型，用于避免冲突
type contextKey string

// RequestIDContextKey 上下文中的请求ID键
var RequestIDContextKey contextKey = "request-id"

// ContextKeyErrorDetail 监控错误采集的完整错误详情（含 Cause），由 response.FailWithError 写入
var ContextKeyErrorDetail contextKey = "monitor_error_detail"

// ContextKeyErrorCode 监控错误采集的错误码，由 response.FailWithError 写入
var ContextKeyErrorCode contextKey = "monitor_error_code"

// ContextKeySentSysCodes 本次请求前端成功送达的子系统的 sysCode 列表，
// 由 middleware.SystemCredsMiddleware 写入、response.Success 读取并回吐给前端。
var ContextKeySentSysCodes contextKey = "_sentSysCodes"

const (
	RequestIDKey         = "X-Oneapi-Request-Id"
	UpstreamRequestIDKey = "X-Upstream-Request-Id"
)

const (
	ConfigVersion = "1.1.0"
	AppVersion    = "2.0.2"
	SystemName    = "Pocket AHUT"
)
