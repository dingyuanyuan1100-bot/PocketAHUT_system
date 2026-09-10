package interfaces

import (
	"context"

	"github.com/domye/campus/internal/schedule/application"
	userDB "github.com/domye/campus/storage/database/user"
)

// scheduler 定时调度器的消费方接口。
type scheduler interface {
	RefreshTask(ctx context.Context, taskConfigID int) error
	RemoveTask(taskConfigID int)
}

// taskConfigService 用户定时任务配置的消费方接口。
type taskConfigService interface {
	HasBoundEmail(ctx context.Context, userID int) (bool, error)
	ListTasks(ctx context.Context, userID int) (*application.ListTasksResponse, error)
	UpsertElectricityTask(ctx context.Context, userID int, req application.UpsertElectricityRequest) error
	UpsertGradeTask(ctx context.Context, userID int, req application.UpsertGradeRequest) error
	DeleteTask(ctx context.Context, userID int, taskType string) error
	GetTaskConfig(ctx context.Context, userID int, taskType string) (*userDB.UserTaskConfig, error)
	GetTaskConfigID(ctx context.Context, userID int, taskType string) (int, error)
}
