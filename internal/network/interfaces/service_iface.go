package interfaces

import (
	"context"

	"github.com/domye/campus/internal/network/domain"
)

// service 校园网业务服务的消费方接口。
type service interface {
	GetAccountStatus(ctx context.Context, userID string) (*domain.AccountStatus, error)
	GetBoundDevices(ctx context.Context, userID string) ([]domain.BoundDevice, error)
	GetOnlineDevices(ctx context.Context, userID string) ([]domain.OnlineDevice, error)
	GetLoginHistory(ctx context.Context, userID string) ([]domain.LoginHistoryItem, error)
	ForceOffline(ctx context.Context, userID, sessionID string) (*domain.OfflineResult, error)
}
