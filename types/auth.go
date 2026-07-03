package types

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
