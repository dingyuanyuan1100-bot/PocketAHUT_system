package application

import "github.com/domye/campus/internal/notification/domain"

// ---------- 域类型别名 ----------

type (
	CreateNotificationReq = domain.CreateNotificationReq
	UpdateNotificationReq = domain.UpdateNotificationReq
)

// ---------- 本地短名视图 ----------

// VO 通知视图
type VO = domain.NotificationVO

// LatestVO 最新通知视图（客户端用）
type LatestVO = domain.LatestNotificationVO

// Query 通知查询参数
type Query struct {
	Page   int
	Size   int
	Status string
}
