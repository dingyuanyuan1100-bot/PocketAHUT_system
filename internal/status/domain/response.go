package domain

// LoginLogRow 登录日志行
type LoginLogRow struct {
	ID         int64  `json:"id"`
	UserID     string `json:"user_id"`
	Username   string `json:"username"`
	IP         string `json:"ip"`
	UserAgent  string `json:"user_agent"`
	Type       int    `json:"type"`
	Success    int    `json:"success"`
	FailReason string `json:"fail_reason"`
	CreatedAt  string `json:"created_at"`
}

// OperationLogRow 操作日志行
type OperationLogRow struct {
	ID           int64  `json:"id"`
	UserID       string `json:"user_id"`
	Username     string `json:"username"`
	IP           string `json:"ip"`
	Type         int    `json:"type"`
	Action       string `json:"action"`
	Detail       string `json:"detail"`
	Success      int    `json:"success"`
	ErrorMessage string `json:"error_message,omitempty"`
	CreatedAt    string `json:"created_at"`
}
