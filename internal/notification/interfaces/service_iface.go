package interfaces

import (
	"context"

	"github.com/domye/campus/internal/notification/application"
	notifDomain "github.com/domye/campus/internal/notification/domain"
	"github.com/domye/campus/pkg/httputil"
)

// service 通知业务服务的消费方接口。
type service interface {
	Create(ctx context.Context, req *notifDomain.CreateNotificationReq) (*application.VO, error)
	Update(ctx context.Context, id int, req *notifDomain.UpdateNotificationReq) (*application.VO, error)
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, q *application.Query) (*httputil.PaginatedRows, error)
	GetLatest(ctx context.Context, since string) (*application.LatestVO, error)
}
