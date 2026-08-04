package application

import (
	"context"
	"errors"

	userDB "github.com/domye/campus/storage/database/user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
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
	return s.extSysUserRepo.DeleteSysUser(ctx, userID, sysCode)
}

// CheckBindStatus returns an error if the user is not bound to the given system.
func (s *Service) CheckBindStatus(ctx context.Context, userID, sysCode string) error {
	_, err := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, sysCode)
	if err != nil {
		return errors.New("未绑定")
	}
	return nil
}

// ToggleVpnEnabled 切换教务系统 VPN 开关
func (s *Service) ToggleVpnEnabled(ctx context.Context, userID string, enabled bool) error {
	v := enabled
	return s.extSysUserRepo.UpdateVpnEnabled(ctx, userID, extSysUserCache.JwxtSysCode, &v)
}
