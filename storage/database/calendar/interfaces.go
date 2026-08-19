package calendar

import "context"

// RepoInterface 校历仓储接口，供 application 层依赖。
type RepoInterface interface {
	// ListPublished 获取已发布活动，按开始日期升序。
	ListPublished(ctx context.Context) ([]CalendarEvent, error)
	// AdminList 获取全部活动，按开始日期降序。
	AdminList(ctx context.Context) ([]CalendarEvent, error)
	// Get 按 ID 查询活动。
	Get(ctx context.Context, id int) (*CalendarEvent, error)
	// Save 创建或更新活动（ID==0 创建）。
	Save(ctx context.Context, row *CalendarEvent) error
	// Delete 按 ID 删除活动。
	Delete(ctx context.Context, id int) error
	// Count 活动总数，供种子初始化判断。
	Count(ctx context.Context) (int64, error)
}
