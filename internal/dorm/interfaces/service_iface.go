package interfaces

import (
	"context"

	"github.com/domye/campus/internal/dorm/application"
	sharedDomain "github.com/domye/campus/internal/shared/domain"
	"github.com/domye/campus/pkg/apperror"
)

// service 宿舍业务服务的消费方接口。
type service interface {
	GetBuildings(xiaoqu string) []sharedDomain.BuildingItem
	DoDormSign(ctx context.Context, userID string) (*application.DormSignResult, *apperror.AppError)
	GetDormTaskInfo(ctx context.Context, userID string) (*application.DormTaskInfo, *apperror.AppError)
	GetDormSignRecords(ctx context.Context, userID string) ([]application.DormSignRecordItem, *apperror.AppError)
	GetDormSignStatus(ctx context.Context, userID string) (*application.DormSignStatus, *apperror.AppError)
	BindDormRoom(ctx context.Context, userID int, req *application.DormBindingRequest) (*application.DormBindingResponse, *apperror.AppError)
	GetDormBinding(ctx context.Context, userID int) (*application.DormBindingVO, *apperror.AppError)
	DeleteDormBindingService(ctx context.Context, userID int) *apperror.AppError
}
