package domain

// ========== 请求/响应结构体 ==========

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username   string `json:"username" binding:"required,min=3,max=20"`
	Password   string `json:"password" binding:"required,min=6,max=20"`
	Email      string `json:"email" binding:"required,email"`
	VerifyCode string `json:"verify_code" binding:"required"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token        string  `json:"token"`
	RefreshToken string  `json:"refresh_token"`
	UserInfo     *UserVO `json:"user_info"`
}

// RefreshTokenRequest 刷新令牌请求
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshTokenResponse 刷新令牌响应
type RefreshTokenResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

// LogoutRequest 登出请求
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// UserVO 用户视图对象
type UserVO struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	StudentId   string `json:"student_id"`
	Email       string `json:"email"`
	WeChatId    string `json:"wechat_id"`
	QQNumber    string `json:"qq_number"`
	HasPassword bool   `json:"has_password"`
	CreatedAt   int64  `json:"created_at"`
	LastLoginAt int64  `json:"last_login_at"`
}

// BindRequest 绑定晚寝系统请求
type BindRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
	SysCode  string `json:"sys_code" binding:"required"`
}

// UnbindRequest 取消绑定请求
type UnbindRequest struct {
	SysCode string `json:"sys_code" binding:"required"`
}

// CheckBindStatusRequest 检查绑定状态请求
type CheckBindStatusRequest struct {
	SysCode string `json:"sys_code" binding:"required"`
}

// WeChatLoginRequest 微信登录请求
type WeChatLoginRequest struct {
	Code string `json:"code" binding:"required"`
}

// WeChatLoginResponse 微信登录响应
type WeChatLoginResponse struct {
	Token        string  `json:"token"`
	RefreshToken string  `json:"refresh_token"`
	UserInfo     *UserVO `json:"user_info"`
	IsNew        bool    `json:"is_new"`
}

// UpdateProfileRequest 更新用户资料请求
type UpdateProfileRequest struct {
	QQNumber string `json:"qq_number"`
	Username string `json:"username"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=20"`
}

// ========== 忘记密码 & 邮箱验证 ==========

// ForgotPasswordSendCodeRequest 忘记密码发送验证码请求
type ForgotPasswordSendCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ForgotPasswordResetRequest 忘记密码重置请求
type ForgotPasswordResetRequest struct {
	Email      string `json:"email" binding:"required,email"`
	VerifyCode string `json:"verify_code" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=20"`
}

// BindEmailRequest 绑定邮箱请求
type BindEmailRequest struct {
	Email      string `json:"email" binding:"required,email"`
	VerifyCode string `json:"verify_code" binding:"required"`
}

// EmailVerifySendToEmailRequest 向指定邮箱发送验证码请求
type EmailVerifySendToEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}
