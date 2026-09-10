package interfaces

import (
	"context"

	"github.com/domye/campus/internal/calendar/application"
)

// service 校历业务服务的消费方接口——仅声明 handler 实际使用的方法。
type service interface {
	ListPublished(ctx context.Context) ([]application.CalendarVO, error)
	AdminList(ctx context.Context) ([]application.CalendarVO, error)
	Save(ctx context.Context, req *application.SaveEventRequest) (*application.CalendarVO, error)
	Delete(ctx context.Context, id int) error
}
