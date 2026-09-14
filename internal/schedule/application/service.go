package application

import (
	"context"
	"fmt"
	"github.com/domye/campus/pkg/dbutil"
	htmltemplate "html/template"
	"strconv"
	"sync"

	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/mail"
	dormDB "github.com/domye/campus/storage/database/dorm"
	userDB "github.com/domye/campus/storage/database/user"
	scheduleStorage "github.com/domye/campus/storage/redis/schedule"
)

// SchedulerConfig 调度器配置参数
type SchedulerConfig struct {
	AirThreshold  float64
	RoomThreshold float64
}

type jwxtGradeService interface {
	GetJwxtGradesWithPlan(ctx context.Context, userID string, req jwxtApp.JwxtGradeQueryRequest) ([]jwxtApp.JwxtGradeResponse, error)
}

// electricityBalanceService 电费余额查询能力（由 electricity 模块实现）。
type electricityBalanceService interface {
	GetBalanceByUser(ctx context.Context, userID int) (*electricityApp.BalanceResult, *apperror.AppError)
} // TaskConfigService 处理用户定时任务配置用例。
type TaskConfigService struct {
	userRepo           userDB.UserRepoInterface
	userTaskConfigRepo userDB.UserTaskConfigRepoInterface
	userElecTaskRepo   userDB.UserElectricityTaskConfigRepoInterface
	userGradeTaskRepo  userDB.UserGradeTaskConfigRepoInterface
}

// NewTaskConfigService 创建用户定时任务配置服务。
func NewTaskConfigService(userRepo userDB.UserRepoInterface, userTaskConfigRepo userDB.UserTaskConfigRepoInterface, userElecTaskRepo userDB.UserElectricityTaskConfigRepoInterface, userGradeTaskRepo userDB.UserGradeTaskConfigRepoInterface) *TaskConfigService {
	return &TaskConfigService{
		userRepo:           userRepo,
		userTaskConfigRepo: userTaskConfigRepo,
		userElecTaskRepo:   userElecTaskRepo,
		userGradeTaskRepo:  userGradeTaskRepo,
	}
}

// HasBoundEmail 判断用户是否已绑定邮箱。
func (s *TaskConfigService) HasBoundEmail(ctx context.Context, userID int) (bool, error) {
	user, err := s.userRepo.GetUserByID(ctx, strconv.Itoa(userID))
	if err != nil {
		return false, err
	}
	return user.Email != nil && *user.Email != "", nil
}

// ListTasks 获取用户所有任务配置。
func (s *TaskConfigService) ListTasks(ctx context.Context, userID int) (*ListTasksResponse, error) {
	configs, err := s.userTaskConfigRepo.GetTaskConfigsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	tasks := make([]TaskConfigResponse, 0, len(configs))
	for _, cfg := range configs {
		item := TaskConfigResponse{
			TaskType:             cfg.TaskType,
			Enabled:              cfg.Enabled,
			WindowStartMinute:    cfg.WindowStartMinute,
			WindowEndMinute:      cfg.WindowEndMinute,
			CheckIntervalMinutes: cfg.CheckIntervalMinutes,
		}
		if cfg.TaskType == userDB.TaskTypeElectricity {
			detail, err := s.userElecTaskRepo.GetElectricityTaskConfig(ctx, cfg.ID)
			if err != nil && !dbutil.IsNotFound(err) {
				return nil, err
			}
			// 详情行缺失(如从未设置阈值)时视为未配置,保留空阈值返回,不使整个列表查询失败。
			if detail != nil {
				item.AirRemindThreshold = detail.AirRemindThreshold
				item.RoomRemindThreshold = detail.RoomRemindThreshold
			}
		}
		tasks = append(tasks, item)
	}

	return &ListTasksResponse{Tasks: tasks}, nil
}

// UpsertElectricityTask 创建或更新电费提醒任务配置。
func (s *TaskConfigService) UpsertElectricityTask(ctx context.Context, userID int, req UpsertElectricityRequest) error {
	return s.userElecTaskRepo.UpsertElectricityTask(ctx, userDB.UserElectricityTaskUpdate{
		UserID:               userID,
		Enabled:              req.Enabled,
		WindowStartMinute:    *req.WindowStartMinute,
		WindowEndMinute:      req.WindowEndMinute,
		CheckIntervalMinutes: req.CheckIntervalMinutes,
		AirRemindThreshold:   req.AirRemindThreshold,
		RoomRemindThreshold:  req.RoomRemindThreshold,
	})
}

// UpsertGradeTask 创建或更新成绩提醒任务配置。
func (s *TaskConfigService) UpsertGradeTask(ctx context.Context, userID int, req UpsertGradeRequest) error {
	return s.userGradeTaskRepo.UpsertGradeTask(ctx, userDB.UserGradeTaskUpdate{
		UserID:               userID,
		Enabled:              req.Enabled,
		WindowStartMinute:    *req.WindowStartMinute,
		WindowEndMinute:      req.WindowEndMinute,
		CheckIntervalMinutes: req.CheckIntervalMinutes,
	})
}

// DeleteTask 删除指定类型的任务配置。
func (s *TaskConfigService) DeleteTask(ctx context.Context, userID int, taskType string) error {
	return s.userTaskConfigRepo.DeleteTaskConfig(ctx, userID, taskType)
}

// GetTaskConfig 获取用户指定类型的任务配置。
func (s *TaskConfigService) GetTaskConfig(ctx context.Context, userID int, taskType string) (*userDB.UserTaskConfig, error) {
	return s.userTaskConfigRepo.GetTaskConfig(ctx, userID, taskType)
}

// GetTaskConfigID 仅返回用户指定类型的任务配置 ID(刷新调度队列的轻量查询)。
func (s *TaskConfigService) GetTaskConfigID(ctx context.Context, userID int, taskType string) (int, error) {
	return s.userTaskConfigRepo.GetTaskConfigID(ctx, userID, taskType)
}

// schedulerUserRepo Scheduler 消费的用户查询窄接口：只暴露调度器实际使用的方法，
// 避免测试被迫实现全量 UserRepoInterface。
type schedulerUserRepo interface {
	GetUserByID(ctx context.Context, id string) (*userDB.User, error)
}

// schedulerTaskRepo Scheduler 消费的任务仓储窄接口（同上，只含 UseCase 路径方法）。
type schedulerTaskRepo interface {
	ListEnabledTaskSchedules(ctx context.Context) ([]userDB.UserTaskSchedule, error)
	GetTaskScheduleByID(ctx context.Context, taskConfigID int) (*userDB.UserTaskSchedule, error)
	EnsureTaskRuntimes(ctx context.Context, seeds []userDB.TaskRuntimeSeed) error
	UpdateTaskRuntimeNextRunAt(ctx context.Context, taskConfigID int, nextRunAt int64) error
	UpdateTaskRuntimeAfterRun(ctx context.Context, input userDB.TaskRuntimeUpdate) error
	// ClaimTaskRun 原子领取一次执行权（多实例互斥），false 表示已被其他实例领取。
	ClaimTaskRun(ctx context.Context, taskConfigID int, expectedNextRunAt, newNextRunAt int64) (bool, error)
	DisableTaskConfig(ctx context.Context, taskConfigID int) error
}

// schedulerDormRepo Scheduler 消费的寝室绑定窄接口。
type schedulerDormRepo interface {
	GetDormBindingByUserID(ctx context.Context, userID int) (*dormDB.DormBinding, error)
}

// Scheduler 定时任务调度器
type Scheduler struct {
	electricityService electricityBalanceService
	jwxtService        jwxtGradeService
	mailGW             mail.Gateway
	airThreshold       float64
	roomThreshold      float64
	sem                chan struct{}
	electricityTmpl    *htmltemplate.Template
	gradeTmpl          *htmltemplate.Template
	cacheRepo          scheduleStorage.CacheRepoInterface
	userRepo           schedulerUserRepo
	userTaskConfigRepo schedulerTaskRepo
	dormRepo           schedulerDormRepo

	mu       sync.Mutex
	queue    schedulerTaskHeap
	tasks    map[int]*schedulerTask
	wakeCh   chan struct{}
	done     chan struct{}
	versions map[int]int64
	wg       sync.WaitGroup // 在途任务计数,优雅关闭时等待 finishTask 落库
}

// SetElectricityTemplate 设置电费提醒邮件模板
func (s *Scheduler) SetElectricityTemplate(tmplBytes []byte) error {
	t, err := htmltemplate.New("low_electricity").Parse(string(tmplBytes))
	if err != nil {
		return fmt.Errorf("解析电费邮件模板失败: %w", err)
	}
	s.electricityTmpl = t
	return nil
}

// SetGradeTemplate 设置成绩更新邮件模板
func (s *Scheduler) SetGradeTemplate(tmplBytes []byte) error {
	t, err := htmltemplate.New("grade_update").Parse(string(tmplBytes))
	if err != nil {
		return fmt.Errorf("解析成绩邮件模板失败: %w", err)
	}
	s.gradeTmpl = t
	return nil
}

// SchedulerDeps 调度器依赖注入参数，避免 NewScheduler 参数过多。
type SchedulerDeps struct {
	ElectricityService electricityBalanceService
	JwxtService        jwxtGradeService
	MailGW             mail.Gateway
	CacheRepo          scheduleStorage.CacheRepoInterface
	UserRepo           schedulerUserRepo
	UserTaskConfigRepo schedulerTaskRepo
	DormRepo           schedulerDormRepo
}

// NewScheduler 创建调度器
func NewScheduler(cfg SchedulerConfig, deps SchedulerDeps) *Scheduler {
	const semCap = 10
	return &Scheduler{
		electricityService: deps.ElectricityService,
		jwxtService:        deps.JwxtService,
		mailGW:             deps.MailGW,
		airThreshold:       cfg.AirThreshold,
		roomThreshold:      cfg.RoomThreshold,
		sem:                make(chan struct{}, semCap),
		cacheRepo:          deps.CacheRepo,
		userRepo:           deps.UserRepo,
		userTaskConfigRepo: deps.UserTaskConfigRepo,
		dormRepo:           deps.DormRepo,
		queue:              schedulerTaskHeap{},
		tasks:              make(map[int]*schedulerTask),
		wakeCh:             make(chan struct{}, 1),
		done:               make(chan struct{}),
		versions:           make(map[int]int64),
	}
}

// Done 在调度器完成停止与在途任务回收后关闭。
func (s *Scheduler) Done() <-chan struct{} {
	return s.done
}
