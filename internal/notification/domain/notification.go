package domain

// CreateNotificationReq 新增通知请求
type CreateNotificationReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Status  string `json:"status"` // draft / published
}

// UpdateNotificationReq 编辑通知请求
type UpdateNotificationReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

// NotificationVO 通知视图
type NotificationVO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// LatestNotificationVO 最新通知（客户端用）
type LatestNotificationVO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

// NotificationQuery 通知列表查询参数
type NotificationQuery struct {
	Page   int    `form:"page"`
	Size   int    `form:"size"`
	Status string `form:"status"` // draft / published，为空则查全部
}
