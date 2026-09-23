package domain

// BindRequest 绑定子系统请求
type BindRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
	SysCode  string `json:"sys_code" binding:"required"`
}
