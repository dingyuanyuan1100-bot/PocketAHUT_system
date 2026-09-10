package interfaces

import (
	"context"

	"github.com/domye/campus/internal/status/domain"
	"github.com/domye/campus/pkg/httputil"
)

// service 状态查询业务服务的消费方接口。
type service interface {
	GetLoginLogs(ctx context.Context, q *domain.LoginLogQuery) (*httputil.PaginatedRows, error)
	GetOperationLogs(ctx context.Context, q *domain.OperationLogQuery) (*httputil.PaginatedRows, error)
}
