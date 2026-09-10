package interfaces

import (
	"context"

	"github.com/domye/campus/internal/jwxt/application"
	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
)

// service 教务系统业务服务的消费方接口。
type service interface {
	GetJwxtTextbooks(ctx context.Context, userID string, params application.JwxtTextbookRequest) ([]application.JwxtTextbookItem, error)
	GetJwxtGradesWithPlan(ctx context.Context, userID string, params application.JwxtGradeQueryRequest) ([]application.JwxtGradeResponse, error)
	GetJwxtGradeDetail(ctx context.Context, userID string, params application.JwxtGradeDetailRequest) (*application.JwxtGradeDetailResponse, error)
	GetJwxtExamSchedule(ctx context.Context, userID string, params application.JwxtExamScheduleRequest) ([]application.JwxtExamScheduleResponse, error)
	GetJwxtMySchedule(ctx context.Context, userID string, params application.JwxtClassScheduleRequest) ([]jwxtDomain.JwxtClassScheduleResponse, error)
	GetJwxtClassScheduleQuery(ctx context.Context, userID string, params application.JwxtClassScheduleQueryRequest) ([]jwxtDomain.JwxtScheduleTableItem, error)
	GetJwxtTeacherScheduleQuery(ctx context.Context, userID string, params application.JwxtTeacherScheduleQueryRequest) ([]jwxtDomain.JwxtScheduleTableItem, error)
	GetJwxtClassroomScheduleQuery(ctx context.Context, userID string, params application.JwxtClassroomScheduleQueryRequest) ([]jwxtDomain.JwxtScheduleTableItem, error)
	GetJwxtCourseScheduleQuery(ctx context.Context, userID string, params application.JwxtCourseScheduleQueryRequest) ([]jwxtDomain.JwxtScheduleTableItem, error)
	GetJwxtIdleClassroom(ctx context.Context, userID string, req application.IdleClassroomRequest) ([]application.IdleClassroomResponse, error)
	GetJwxtRankingProof(ctx context.Context, userID string, dyz string) (*application.JwxtRankingProofResponse, error)
	GetJwxtTrainingPlan(ctx context.Context, userID string, filter application.JwxtTrainingPlanFilter) ([]application.JwxtTrainingPlanItem, error)
	QueryJwxtAppGrade(ctx context.Context, userID, semester string) (*application.JwxtAppGradeResult, error)
	QueryJwxtAppSchedule(ctx context.Context, userID, semester string) ([]application.JwxtAppCourse, error)
	QueryJwxtAppIdleClassroom(ctx context.Context, userID string, params map[string]string) ([]application.JwxtAppIdleClassroom, error)
}
