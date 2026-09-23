package application

import (
	"context"

	"github.com/domye/campus/pkg/apperror"
)

// ---------- 系统绑定（本地凭证模式） ----------

// ListSysBinds 返回用户绑定列表。
// 服务端不再存储绑定记录，返回空列表（前端用本地凭证判断）。
func (s *Service) ListSysBinds(_ context.Context, _ string) ([]struct{}, error) {
	return []struct{}{}, nil
}

// DeleteSysBind 解绑操作（前端负责清除本地凭证）。
func (s *Service) DeleteSysBind(_ context.Context, _ string, _ string) error {
	return nil
}

// CheckBindStatus 检查绑定状态。
// 服务端不再存储绑定记录，始终返回已绑定（前端用本地凭证判断）。
func (s *Service) CheckBindStatus(_ context.Context, _ string, _ string) error {
	return nil
}

// ToggleVpnEnabled 切换教务系统 VPN 开关（已废弃，前端控制）。
func (s *Service) ToggleVpnEnabled(_ context.Context, _ string, _ bool) error {
	return apperror.NewAppError(apperror.ErrCodeInternal, "VPN 开关已移至前端控制")
}
