package application

import (
	"context"
	"errors"

	"github.com/domye/campus/pkg/apperror"
	userDB "github.com/domye/campus/storage/database/user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	"gorm.io/gorm"
)

// ---------- 系统绑定 ----------

// ListSysBinds returns all system bindings for the given user.
func (s *Service) ListSysBinds(ctx context.Context, userID string) ([]userDB.SysUserVO, error) {
	sysUsers, err := s.extSysUserRepo.ListSysUsersByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	vos := make([]userDB.SysUserVO, 0, len(sysUsers))
	for _, su := range sysUsers {
		vos = append(vos, userDB.SysUserVO{
			UserID:      su.UserID,
			SysCode:     su.SysCode,
			Username:    su.Username,
			VpnEnabled:  su.VpnEnabled,
			CreatedAt:   su.CreatedAt,
			LastLoginAt: su.LastLoginAt,
		})
	}
	return vos, nil
}

// DeleteSysBind removes a system binding.
func (s *Service) DeleteSysBind(ctx context.Context, userID string, sysCode string) error {
	if err := s.extSysUserRepo.DeleteSysUser(ctx, userID, sysCode); err != nil {
		return apperror.WrapAppError(apperror.ErrCodeDBError, "解绑失败", err)
	}
	return nil
}

// CheckBindStatus returns an error if the user is not bound to the given system.
func (s *Service) CheckBindStatus(ctx context.Context, userID, sysCode string) error {
	_, err := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, sysCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.NewAppError(apperror.ErrCodeNotBound, "未绑定")
		}
		return apperror.WrapAppError(apperror.ErrCodeDBError, "获取绑定状态失败", err)
	}
	return nil
}

// ToggleVpnEnabled 切换教务系统 VPN 开关
func (s *Service) ToggleVpnEnabled(ctx context.Context, userID string, enabled bool) error {
	v := enabled
	if err := s.extSysUserRepo.UpdateVpnEnabled(ctx, userID, extSysUserCache.JwxtSysCode, &v); err != nil {
		return apperror.WrapAppError(apperror.ErrCodeDBError, "切换失败", err)
	}
	return nil
}
