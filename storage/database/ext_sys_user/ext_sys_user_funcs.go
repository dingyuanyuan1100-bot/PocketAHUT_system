package ext_sys_user

import "context"

// ---------- 包级便捷函数（委托到 Default） ----------

func GetSysUserByUserID(ctx context.Context, userID, sysCode string) (*SysUser, error) {
	return Default.GetSysUserByUserID(ctx, userID, sysCode)
}

func DeleteSysUser(ctx context.Context, userID, sysCode string) error {
	return Default.DeleteSysUser(ctx, userID, sysCode)
}

func ListSysUsersByUserID(ctx context.Context, userID string) ([]SysUser, error) {
	return Default.ListSysUsersByUserID(ctx, userID)
}

func GetSysUserByUsername(ctx context.Context, username, sysCode string) (*SysUser, error) {
	return Default.GetSysUserByUsername(ctx, username, sysCode)
}

func UpsertSysUser(ctx context.Context, userID, sysCode, username, password string) error {
	return Default.UpsertSysUser(ctx, userID, sysCode, username, password)
}

// HasBinding 检查是否有某个系统的绑定
func HasBinding(ctx context.Context, userID, sysCode string) (bool, error) {
	return Default.HasBinding(ctx, userID, sysCode)
}
