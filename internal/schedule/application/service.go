package application

import (
	"fmt"
	htmltemplate "html/template"
	"sync"
	"time"

	"github.com/domye/campus/client"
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
	sem                chan struct{}
	electricityTmpl    *htmltemplate.Template
	gradeTmpl          *htmltemplate.Template
	kvRepo             *kvCache.KvRepo
	userRepo           userDB.UserRepoInterface
	userTaskConfigRepo userDB.UserTaskConfigRepoInterface
	dormRepo           dormDB.DormRepoInterface
	extSysUserRepo     extSysUserDB.ExtUserRepoInterface

	mu       sync.Mutex
	queue    schedulerTaskHeap
	tasks    map[int]*schedulerTask
	wakeCh   chan struct{}
	versions map[int]int64
}

type schedulerTask struct {
	schedule userDB.UserTaskSchedule
	nextRun  time.Time
	index    int
	version  int64
}

type schedulerTaskHeap []*schedulerTask

func (h schedulerTaskHeap) Len() int { return len(h) }

func (h schedulerTaskHeap) Less(i, j int) bool {
	if h[i].nextRun.Equal(h[j].nextRun) {
		return h[i].schedule.TaskConfigID < h[j].schedule.TaskConfigID
	}
	return h[i].nextRun.Before(h[j].nextRun)
}

func (h schedulerTaskHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *schedulerTaskHeap) Push(x any) {
	task := x.(*schedulerTask)
	task.index = len(*h)
	*h = append(*h, task)
}

func (h *schedulerTaskHeap) Pop() any {
	old := *h
	n := len(old)
	task := old[n-1]
	task.index = -1
	*h = old[:n-1]
	return task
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

// NewScheduler 创建调度器
func NewScheduler(cfg SchedulerConfig, electricityService *electricityApp.Service, jwxtService *jwxtApp.Service, mailGW client.MailGateway, kvRepo *kvCache.KvRepo, userRepo userDB.UserRepoInterface, userTaskConfigRepo userDB.UserTaskConfigRepoInterface, dormRepo dormDB.DormRepoInterface, extSysUserRepo extSysUserDB.ExtUserRepoInterface) *Scheduler {
	return &Scheduler{
		electricityService: electricityService,
		jwxtService:        jwxtService,
		mailGW:             mailGW,
		airThreshold:       cfg.AirThreshold,
		roomThreshold:      cfg.RoomThreshold,
		gradeDisableDays:   cfg.AutoDisableGradeDays,
		elecDisableDays:    cfg.AutoDisableElectricityDays,
		sem:                make(chan struct{}, 10),
		kvRepo:             kvRepo,
		userRepo:           userRepo,
		userTaskConfigRepo: userTaskConfigRepo,
		dormRepo:           dormRepo,
		extSysUserRepo:     extSysUserRepo,
		queue:              schedulerTaskHeap{},
		tasks:              make(map[int]*schedulerTask),
		wakeCh:             make(chan struct{}, 1),
		versions:           make(map[int]int64),
	}
}
