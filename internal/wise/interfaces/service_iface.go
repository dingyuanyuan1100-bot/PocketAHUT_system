package interfaces

import (
	"context"

	"github.com/domye/campus/internal/wise/application"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/pkg/apperror"
)

// service 88wise 业务服务的消费方接口。
type service interface {
	ScanDevice(ctx context.Context, userID, headerToken, portalURL string) (*application.DeviceInfo, *apperror.AppError)
	Pay(ctx context.Context, userID, headerToken string, req *application.PayRequest) (*application.PayResult, *apperror.AppError)
	CtrlOrderPort(ctx context.Context, userID, headerToken string, req *wiseDomain.CmdCtrlOrderPortRequest) *apperror.AppError
	TodayOrders(ctx context.Context, userID, headerToken string) ([]application.OrderVO, *apperror.AppError)
}
