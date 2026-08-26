package domain

import (
	"context"

	"github.com/domye/campus/pkg/apperror"
)

// SystemBinder 外部系统绑定能力，由各业务模块实现。
// BindCoordinator 按 sysCode 分发，不依赖具体模块。
type SystemBinder interface {
	Bind(ctx context.Context, userID, account, password string) (any, *apperror.AppError)
}
