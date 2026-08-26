package application

import (
	"context"

	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/apperror"
)

// BindCoordinator 跨系统绑定编排器：按系统代码将绑定请求分发到对应模块的 SystemBinder。
type BindCoordinator struct {
	svc     *Service
	binders map[string]domain.SystemBinder
}

// NewBindCoordinator 创建绑定编排器。binders 由 DI 层按 sysCode 注入。
func NewBindCoordinator(svc *Service, binders map[string]domain.SystemBinder) *BindCoordinator {
	return &BindCoordinator{svc: svc, binders: binders}
}

// Bind 按系统代码分发绑定请求。
func (c *BindCoordinator) Bind(ctx context.Context, userID string, req *domain.BindRequest) (any, *apperror.AppError) {
	binder, ok := c.binders[req.SysCode]
	if !ok {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "不支持的系统类型")
	}
	return binder.Bind(ctx, userID, req.Account, req.Password)
}
