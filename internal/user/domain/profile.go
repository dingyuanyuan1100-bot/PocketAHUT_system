package domain

// UserVO 用户视图对象
type UserVO struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	StudentID   string `json:"student_id"`
	Email       string `json:"email"`
	WeChatID    string `json:"wechat_id"`
	QQNumber    string `json:"qq_number"`
	HasPassword bool   `json:"has_password"`
	CreatedAt   int64  `json:"created_at"`
	LastLoginAt int64  `json:"last_login_at"`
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
