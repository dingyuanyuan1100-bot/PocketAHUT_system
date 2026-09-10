package interfaces

import (
	"context"

	"github.com/domye/campus/internal/electricity/application"
	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/pkg/apperror"
)

// service 电费业务服务的消费方接口。
type service interface {
	GetBalanceByUser(ctx context.Context, userID int) (*application.BalanceResult, *apperror.AppError)
	CreateChargeOrder(ctx context.Context, userID int, amt float64, chargeType string) (*elecDomain.CreateChargeOrderResult, *apperror.AppError)
	GetChargeOrderStatus(ctx context.Context, orderNo string) (*elecDomain.ChargeOrderStatus, *apperror.AppError)
	GetChargeOrderDetail(ctx context.Context, orderNo string) (*elecDomain.ChargeOrderDetail, *apperror.AppError)
}
