package application

import (
	"context"
	"fmt"
	htmltemplate "html/template"
	"strconv"
	"sync"
	"time"

	"github.com/domye/campus/internal/client"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
	kvCache "github.com/domye/campus/storage/redis/kv"
)

// SchedulerConfig 调度器配置参数
type SchedulerConfig struct {
	AirThreshold               float64
	RoomThreshold              float64
	AutoDisableGradeDays       int
	AutoDisableElectricityDays int
	GradeTimeoutSeconds        int // 教务请求超时(秒),0 时默认 30s
}

// TaskConfigService 处理用户定时任务配置用例。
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
		tasks = append(tasks, TaskConfigResponse{
			TaskType:             cfg.TaskType,
			Enabled:              cfg.Enabled,
			WindowStartMinute:    cfg.WindowStartMinute,
			WindowEndMinute:      cfg.WindowEndMinute,
			CheckIntervalMinutes: cfg.CheckIntervalMinutes,
		})
	}

	return &ListTasksResponse{Tasks: tasks}, nil
}

// UpsertElectricityTask 创建或更新电费提醒任务配置。
func (s *TaskConfigService) UpsertElectricityTask(ctx context.Context, userID int, req UpsertElectricityRequest) error {
	return s.userElecTaskRepo.UpsertElectricityTask(ctx, userDB.UserElectricityTaskUpdate{
		UserID:               userID,
		Enabled:              req.Enabled,
		WindowStartMinute:    req.WindowStartMinute,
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
		WindowStartMinute:    req.WindowStartMinute,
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

// Scheduler 定时任务调度器
type Scheduler struct {
	electricityService *electricityApp.Service
	jwxtService        *jwxtApp.Service
	mailGW             client.MailGateway
	airThreshold       float64
	roomThreshold      float64
	gradeDisableDays   int
	elecDisableDays    int
	gradeTimeout       time.Duration
	sem                chan struct{}
	semCap             int
	electricityTmpl    *htmltemplate.Template
	gradeTmpl          *htmltemplate.Template
	kvRepo             *kvCache.KvRepo
	userRepo           userDB.UserRepoInterface
	userTaskConfigRepo userDB.UserTaskConfigRepoInterface
	userElecTaskRepo   userDB.UserElectricityTaskConfigRepoInterface
	dormRepo           dormDB.DormRepoInterface
	extSysUserRepo     extSysUserDB.ExtUserRepoInterface

	mu       sync.Mutex
	queue    schedulerTaskHeap
	tasks    map[int]*schedulerTask
	wakeCh   chan struct{}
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
	ElectricityService *electricityApp.Service
	JwxtService        *jwxtApp.Service
	MailGW             client.MailGateway
	KvRepo             *kvCache.KvRepo
	UserRepo           userDB.UserRepoInterface
	UserTaskConfigRepo userDB.UserTaskConfigRepoInterface
	UserElecTaskRepo   userDB.UserElectricityTaskConfigRepoInterface
	DormRepo           dormDB.DormRepoInterface
	ExtSysUserRepo     extSysUserDB.ExtUserRepoInterface
}

// NewScheduler 创建调度器
func NewScheduler(cfg SchedulerConfig, deps SchedulerDeps) *Scheduler {
	gradeTimeout := time.Duration(cfg.GradeTimeoutSeconds) * time.Second
	if gradeTimeout <= 0 {
		gradeTimeout = 30 * time.Second
	}
	const semCap = 10
	return &Scheduler{
		electricityService: deps.ElectricityService,
		jwxtService:        deps.JwxtService,
		mailGW:             deps.MailGW,
		airThreshold:       cfg.AirThreshold,
		roomThreshold:      cfg.RoomThreshold,
		gradeDisableDays:   cfg.AutoDisableGradeDays,
		elecDisableDays:    cfg.AutoDisableElectricityDays,
		gradeTimeout:       gradeTimeout,
		sem:                make(chan struct{}, semCap),
		semCap:             semCap,
		kvRepo:             deps.KvRepo,
		userRepo:           deps.UserRepo,
		userTaskConfigRepo: deps.UserTaskConfigRepo,
		userElecTaskRepo:   deps.UserElecTaskRepo,
		dormRepo:           deps.DormRepo,
		extSysUserRepo:     deps.ExtSysUserRepo,
		queue:              schedulerTaskHeap{},
		tasks:              make(map[int]*schedulerTask),
		wakeCh:             make(chan struct{}, 1),
		versions:           make(map[int]int64),
	}
}
