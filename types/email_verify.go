package types

// EmailVerifySendToEmailRequest 向指定邮箱发送验证码请求
type EmailVerifySendToEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}
