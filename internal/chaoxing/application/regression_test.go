package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestResolveChaoxingCredsSuccess 回归用例：DecryptSysCredPassword 成功时返回 nil *AppError，
// 若误用 `:=` 复用外层 error 类型，nil 指针装箱后 `err != nil` 恒真，成功路径也会被判定为失败。
// 修复前 GetCourses 等所有业务接口因该 bug 永远返回错误。
func TestResolveChaoxingCredsSuccess(t *testing.T) {
	userRepo := &stubExtUserRepo{user: boundChaoxingUser(t)}
	svc := newChaoxingService(&stubChaoxingGateway{}, userRepo, newStubSysCredRepo())

	username, password, err := svc.resolveChaoxingCreds(context.Background(), "u1")

	require.NoError(t, err)
	require.Equal(t, "stu", username)
	require.Equal(t, "secret", password)
}
