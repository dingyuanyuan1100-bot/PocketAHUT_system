package application

import "github.com/domye/campus/internal/notification/domain"

// ---------- 域类型别名 ----------

type (
	CreateNotificationReq = domain.CreateNotificationReq
	UpdateNotificationReq = domain.UpdateNotificationReq
)

// ---------- 本地短名视图 ----------

// VO 通知视图
type VO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// LatestVO 最新通知视图（客户端用）
type LatestVO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

// Query 通知查询参数
type Query struct {
	Page   int
	Size   int
	Status string
}
