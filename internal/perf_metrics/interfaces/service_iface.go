package interfaces

import (
	"context"

	"github.com/domye/campus/internal/perf_metrics/application"
	perfDomain "github.com/domye/campus/internal/perf_metrics/domain"
)

// service 性能监控业务服务的消费方接口。
type service interface {
	QuerySummary(ctx context.Context) (*perfDomain.SummaryResponse, error)
	QueryHourlySummary(ctx context.Context) (*perfDomain.HourlySummaryResponse, error)
	QueryDetail(ctx context.Context, name, dimension string, hours int) (*perfDomain.DetailResponse, error)
	ListMonitoredPaths() ([]application.MonitoredPathItem, error)
	CreateMonitoredPath(path string, enabled, visible bool, note string) (*application.MonitoredPathItem, error)
	UpdateMonitoredPath(id int, path string, enabled, visible *bool, note string) (*application.MonitoredPathItem, error)
	DeleteMonitoredPath(id int) error
}
