package domain

// LoginResult 学习通登录结果
type LoginResult struct {
	Success bool              `json:"success"`
	Cookies map[string]string `json:"cookies,omitempty"`
	Message string            `json:"message,omitempty"`
}
