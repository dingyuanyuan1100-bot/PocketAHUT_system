package interfaces

import (
	"context"

	"github.com/domye/campus/internal/chaoxing/domain"
)

// service 学习通业务服务的消费方接口。
type service interface {
	GetCourses(ctx context.Context, userID string) (*domain.CoursesResponse, error)
	GetCourseWorks(ctx context.Context, userID, courseID, clazzID, cpi string) (*domain.CourseWorkDetail, error)
	GetWorks(ctx context.Context, userID string) (*domain.WorksResponse, error)
	GetUnfinishedWorks(ctx context.Context, userID string) (*domain.WorksResponse, error)
}
