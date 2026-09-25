package credential

// BindingInfo 子系统绑定元数据（不包含密码）。
// 替代 extSysUserDB.SysUser，消除对数据库存储的依赖。
type BindingInfo struct {
	UserID    string
	SysCode   string
	Username  string
	VpnEnabled bool
}
