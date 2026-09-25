package credential_test

import (
	"context"

	"github.com/domye/campus/internal/credential"
)

// CredsCtx 返回注入了指定子系统凭证的 context（测试专用）。
func CredsCtx(credsMap credential.SystemCredsMap) context.Context {
	return credential.WithSystemCredsMap(context.Background(), credsMap)
}
