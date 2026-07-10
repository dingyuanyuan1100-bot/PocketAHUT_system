package mail

// SendToEmailRequest 向指定邮箱发送验证码请求
type SendToEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ForgotPasswordSendCodeRequest 忘记密码发送验证码请求
type ForgotPasswordSendCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}
