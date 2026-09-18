package domain

import "context"

// userIDKey 承载调用方用户标识（字符串，与 sys_cred 键一致）。
// dpai 上游适配层据此把请求转发到该用户的智慧校园 VPN 隧道；
// 直连模式（上下文无 userID）不读取该键，保持直连语义。
type userIDKey struct{}

// WithUserID 把 userID 注入上下文。
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey{}, userID)
}

// UserIDFromContext 读取上下文中的 userID；缺失或为空时返回 false。
func UserIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(userIDKey{}).(string)
	return v, ok && v != ""
}
