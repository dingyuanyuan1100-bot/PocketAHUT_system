package domain

// BindRequest 绑定晚寝系统请求
type BindRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
	SysCode  string `json:"sys_code" binding:"required"`
}

// VpnToggleRequest 教务系统 VPN 开关切换请求
type VpnToggleRequest struct {
	Enabled bool `json:"enabled"`
}

// UnbindRequest 取消绑定请求
type UnbindRequest struct {
	SysCode string `json:"sys_code" binding:"required"`
}

// CheckBindStatusRequest 检查绑定状态请求
type CheckBindStatusRequest struct {
	SysCode string `json:"sys_code" form:"sys_code" binding:"required"`
}
