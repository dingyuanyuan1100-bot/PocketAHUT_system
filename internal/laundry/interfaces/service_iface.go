package interfaces

import (
	"context"

	"github.com/domye/campus/internal/laundry/application"
	"github.com/domye/campus/pkg/apperror"
)

// service 洗衣业务服务的消费方接口。
type service interface {
	QueryByUser(ctx context.Context, userID int) (*application.DeviceResult, *apperror.AppError)
}
