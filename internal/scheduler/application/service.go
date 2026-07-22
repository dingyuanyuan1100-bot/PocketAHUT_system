package application

import (
	"context"
	"fmt"
	htmltemplate "html/template"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	kvCache "github.com/domye/campus/storage/redis/kv"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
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
	}
}

// Start 启动调度器，每分钟 tick 一次
func (s *Scheduler) Start(ctx context.Context) {
	common.SysLog(fmt.Sprintf("scheduler: 已启动（空调阈值=%.1f度, 房间阈值=%.1f度）", s.airThreshold, s.roomThreshold))
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			common.SysLog("scheduler: 已停止")
			return
		case <-ticker.C:
			s.runTick(ctx)
		}
	}
}

func (s *Scheduler) runTick(ctx context.Context) {
	now := time.Now()
	hhmm := fmt.Sprintf("%02d:%02d", now.Hour(), now.Minute())

	// 电费任务：按 push_time 匹配
	cfgs, err := s.userTaskConfigRepo.GetElectricityConfigsByPushTime(ctx, hhmm)
	if err != nil {
		common.SysError("scheduler: 查询电费配置失败: " + err.Error())
	} else {
		for _, cfg := range cfgs {
			s.dispatch(ctx, cfg)
		}
	}

	// 成绩任务：SQL 层过滤已到期的配置，避免全表扫描
	gradeCfgs, err := s.userTaskConfigRepo.GetDueGradeConfigs(ctx, now.Unix())
	if err != nil {
		common.SysError("scheduler: 查询成绩配置失败: " + err.Error())
	} else {
		for _, cfg := range gradeCfgs {
			s.dispatch(ctx, cfg)
		}
	}
}

func (s *Scheduler) dispatch(ctx context.Context, cfg userDB.UserTaskConfig) {
	s.sem <- struct{}{}
	common.Go(func() {
		defer func() { <-s.sem }()

		// 幂等锁：同用户同任务同天只执行一次
		lockKey := fmt.Sprintf("task:lock:%d:%s:%s", cfg.UserID, cfg.TaskType, time.Now().Format("2006-01-02"))
		ok, err := s.kvRepo.SetNX(ctx, lockKey, "1", 2*time.Hour)
		if err != nil || !ok {
			return
		}

		switch cfg.TaskType {
		case "electricity":
			if err := s.executeElectricity(ctx, cfg); err != nil {
				common.SysLog(fmt.Sprintf("scheduler: user=%d 电费: %v", cfg.UserID, err))
			}
		case "grade":
			if err := s.executeGrade(ctx, cfg); err != nil {
				common.SysLog(fmt.Sprintf("scheduler: user=%d 成绩: %v", cfg.UserID, err))
			}
		}
	})
}
