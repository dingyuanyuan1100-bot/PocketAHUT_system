package ext_sys_user

import "context"

// ExtUserRepoInterface 外部系统用户仓库接口
type ExtUserRepoInterface interface {
	GetSysUserByUserID(ctx context.Context, userID, sysCode string) (*SysUser, error)
	DeleteSysUser(ctx context.Context, userID, sysCode string) error
	ListSysUsersByUserID(ctx context.Context, userID string) ([]SysUser, error)
	UpsertSysUser(ctx context.Context, userID, sysCode, username, password string) error
	GetSysUserByUsername(ctx context.Context, username, sysCode string) (*SysUser, error)
	HasBinding(ctx context.Context, userID, sysCode string) (bool, error)
	UpdateVpnEnabled(ctx context.Context, userID, sysCode string, enabled *bool) error
}
