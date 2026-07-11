package types

import "github.com/domye/campus/internal/notification/domain"

// 通知类型 — 别名指向 domain 层

type (
	CreateNotificationReq   = domain.CreateNotificationReq
	UpdateNotificationReq   = domain.UpdateNotificationReq
	NotificationVO          = domain.NotificationVO
	LatestNotificationVO    = domain.LatestNotificationVO
	NotificationQuery       = domain.NotificationQuery
)
