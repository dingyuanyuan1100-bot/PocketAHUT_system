package application

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	htmltemplate "html/template"
	"sort"
	"strconv"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/internal/shared"
	kvCache "github.com/domye/campus/storage/redis/kv"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
)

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
func NewScheduler(cfg *config.Config, electricityService *electricityApp.Service, jwxtService *jwxtApp.Service, mailGW client.MailGateway, kvRepo *kvCache.KvRepo, userRepo userDB.UserRepoInterface, userTaskConfigRepo userDB.UserTaskConfigRepoInterface, dormRepo dormDB.DormRepoInterface, extSysUserRepo extSysUserDB.ExtUserRepoInterface) *Scheduler {
	return &Scheduler{
		electricityService: electricityService,
		jwxtService:        jwxtService,
		mailGW:             mailGW,
		airThreshold:       cfg.Scheduler.AirThreshold,
		roomThreshold:      cfg.Scheduler.RoomThreshold,
		gradeDisableDays:   cfg.Scheduler.AutoDisableGradeDays,
		elecDisableDays:    cfg.Scheduler.AutoDisableElectricityDays,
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

// ---------- 电费任务 ----------

func (s *Scheduler) executeElectricity(ctx context.Context, cfg userDB.UserTaskConfig) error {
	balance, appErr := s.electricityService.GetBalanceByUser(ctx, cfg.UserID)
	if appErr != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("电费查询失败: %w", appErr)
	}

	if balance.AirRemainAmp >= s.airThreshold && balance.RoomRemainAmp >= s.roomThreshold {
		s.checkAutoDisable(ctx, cfg.UserID, cfg.TaskType, s.elecDisableDays)
		return fmt.Errorf("电量充足(空调=%.2f, 房间=%.2f)", balance.AirRemainAmp, balance.RoomRemainAmp)
	}

	user, err := s.userRepo.GetUserByID(ctx, fmt.Sprintf("%d", cfg.UserID))
	if err != nil || user.Email == nil || *user.Email == "" {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("用户无邮箱")
	}

	dorm, err := s.dormRepo.GetDormBindingByUserID(ctx, cfg.UserID)
	if err != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("获取宿舍绑定失败: %w", err)
	}

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 电费低余额提醒",
		Body:        s.renderElectricityBody(user, dorm, balance),
		ContentType: "text/html",
	}); err != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
	return nil
}

// ---------- 成绩任务 ----------

func (s *Scheduler) executeGrade(ctx context.Context, cfg userDB.UserTaskConfig) error {
	if ok, _ := s.extSysUserRepo.HasBinding(ctx, fmt.Sprintf("%d", cfg.UserID), "jwxt"); !ok {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("用户未绑定教务系统")
	}

	uid := fmt.Sprintf("%d", cfg.UserID)

	// 教务请求超时控制：防止因教务系统无响应导致 goroutine 泄漏
	reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	grades, err := s.jwxtService.GetJwxtGradesWithPlan(reqCtx, uid, jwxtApp.JwxtGradeQueryRequest{
		Semester: shared.GetCurrentSemester(),
	})
	if err != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("成绩查询失败: %w", err)
	}

	hash := gradeHash(grades)
	cacheKey := fmt.Sprintf("task:grade:snapshot:%d", cfg.UserID)
	oldHash, err := s.kvRepo.Get(ctx, cacheKey)
	if err != nil {
		if s.kvRepo.IsNil(err) {
			if err := s.kvRepo.Set(ctx, cacheKey, hash, 180*24*time.Hour); err != nil {
				return fmt.Errorf("成绩快照写入失败: %w", err)
			}
			s.checkAutoDisable(ctx, cfg.UserID, cfg.TaskType, s.gradeDisableDays)
			_ = s.userTaskConfigRepo.UpdateTaskConfigCheckTime(ctx, cfg.ID)
			return fmt.Errorf("成绩缓存已初始化")
		}
		return fmt.Errorf("读取成绩缓存失败: %w", err)
	}

	if oldHash == hash {
		s.checkAutoDisable(ctx, cfg.UserID, cfg.TaskType, s.gradeDisableDays)
		_ = s.userTaskConfigRepo.UpdateTaskConfigCheckTime(ctx, cfg.ID)
		return fmt.Errorf("成绩无变化")
	}

	if err := s.kvRepo.Set(ctx, cacheKey, hash, 180*24*time.Hour); err != nil {
		return fmt.Errorf("成绩快照写入失败: %w", err)
	}

	user, err := s.userRepo.GetUserByID(ctx, uid)
	if err != nil || user.Email == nil || *user.Email == "" {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("用户无邮箱")
	}

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 成绩更新提醒",
		Body:        s.renderGradeBody(user, grades, shared.GetCurrentSemester()),
		ContentType: "text/html",
	}); err != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
	_ = s.userTaskConfigRepo.UpdateTaskConfigCheckTime(ctx, cfg.ID)
	return nil
}

// ---------- 测试辅助接口（调用内部方法，保留 force 参数） ----------

// TestExecuteElectricity 手动触发电费提醒测试
func (s *Scheduler) TestExecuteElectricity(ctx context.Context, userID int) error {
	if err := s.executeElectricity(ctx, userDB.UserTaskConfig{UserID: userID, TaskType: "electricity"}); err != nil {
		return err
	}
	return nil
}

// TestExecuteGrade 手动触发成绩提醒测试
// force=true 时强制发送（跳过 hash 比对）
func (s *Scheduler) TestExecuteGrade(ctx context.Context, userID int, force bool) error {
	if ok, _ := s.extSysUserRepo.HasBinding(ctx, fmt.Sprintf("%d", userID), "jwxt"); !ok {
		return fmt.Errorf("用户 %d 未绑定教务系统", userID)
	}

	if force {
		// 强制模式：清掉缓存，走标准 executeGrade 会视为首次运行并发送邮件
		_ = s.kvRepo.Del(ctx, fmt.Sprintf("task:grade:snapshot:%d", userID))
	}

	// 非强制：走标准 executeGrade 逻辑；强制模式通过清缓存确保发送
	if err := s.executeGrade(ctx, userDB.UserTaskConfig{UserID: userID, TaskType: "grade"}); err != nil {
		return err
	}
	return nil
}

type gradeHashItem struct {
	CourseName string `json:"course_name"`
	Score      string `json:"score"`
	Credit     string `json:"credit"`
}

// gradeHash 基于稳定字段计算成绩快照 hash，降低因 HTML 链接参数、行顺序抖动导致的误判
func gradeHash(grades []jwxtApp.JwxtGradeResponse) string {
	items := make([]gradeHashItem, 0, len(grades))
	for _, g := range grades {
		items = append(items, gradeHashItem{
			CourseName: g.CourseName,
			Score:      g.Score,
			Credit:     g.Credit,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CourseName < items[j].CourseName
	})
	data, _ := json.Marshal(items)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// ---------- 模板渲染 ----------

type electricityTmplData struct {
	Username               string
	DormAddr               string
	AirRemainAmp           float64
	AirRemainAmpFormatted  string
	RoomRemainAmp          float64
	RoomRemainAmpFormatted string
	ThresholdAir           float64
	ThresholdAirFormatted  string
	ThresholdRoom          float64
	ThresholdRoomFormatted string
	Email                  string
	Year                   int
}

type gradeCourseItem struct {
	Name       string
	Credit     string
	Score      string
	ScoreColor string
}

type gradeTmplData struct {
	Username  string
	Semester  string
	QueryTime string
	Courses   []gradeCourseItem
	Email     string
	Year      int
}

func (s *Scheduler) renderElectricityBody(user *userDB.User, dorm *dormDB.DormBinding, balance *electricityApp.BalanceResult) string {
	data := electricityTmplData{
		Username:               user.Username,
		DormAddr:               fmt.Sprintf("%s-%s-%s", dorm.Xiaoqu, dorm.LdId, dorm.RoomNo),
		AirRemainAmp:           balance.AirRemainAmp,
		AirRemainAmpFormatted:  fmt.Sprintf("%.2f", balance.AirRemainAmp),
		RoomRemainAmp:          balance.RoomRemainAmp,
		RoomRemainAmpFormatted: fmt.Sprintf("%.2f", balance.RoomRemainAmp),
		ThresholdAir:           s.airThreshold,
		ThresholdAirFormatted:  fmt.Sprintf("%.1f", s.airThreshold),
		ThresholdRoom:          s.roomThreshold,
		ThresholdRoomFormatted: fmt.Sprintf("%.1f", s.roomThreshold),
		Email:                  *user.Email,
		Year:                   time.Now().Year(),
	}

	if s.electricityTmpl != nil {
		var buf bytes.Buffer
		if err := s.electricityTmpl.Execute(&buf, data); err == nil {
			return buf.String()
		}
	}

	// 降级：纯文本
	return fmt.Sprintf("电费低余额提醒\n\n宿舍 %s 电费余额较低：\n空调用电：%s 度（阈值：%s）\n房间用电：%s 度（阈值：%s）",
		data.DormAddr, data.AirRemainAmpFormatted, data.ThresholdAirFormatted, data.RoomRemainAmpFormatted, data.ThresholdRoomFormatted)
}

func (s *Scheduler) renderGradeBody(user *userDB.User, grades []jwxtApp.JwxtGradeResponse, semester string) string {
	items := make([]gradeCourseItem, 0, len(grades))
	for _, g := range grades {
		color := "#27ae60"
		score := g.Score
		scoreFloat, parseErr := strconv.ParseFloat(score, 64)
		if parseErr != nil || score == "" || score == "-" {
			color = "#6b85a6"
		} else if scoreFloat < 60 {
			color = "#c0392b"
		} else if scoreFloat >= 90 {
			color = "#0f4c97"
		}
		items = append(items, gradeCourseItem{
			Name:       g.CourseName,
			Credit:     g.Credit,
			Score:      g.Score,
			ScoreColor: color,
		})
	}

	data := gradeTmplData{
		Username:  user.Username,
		Semester:  semester,
		QueryTime: time.Now().Format("2006-01-02 15:04"),
		Courses:   items,
		Email:     *user.Email,
		Year:      time.Now().Year(),
	}

	if s.gradeTmpl != nil {
		var buf bytes.Buffer
		if err := s.gradeTmpl.Execute(&buf, data); err == nil {
			return buf.String()
		}
	}

	// 降级：纯文本
	rows := ""
	for _, g := range grades {
		rows += fmt.Sprintf("%s\t%s\t%s\n", g.CourseName, g.Credit, g.Score)
	}
	return fmt.Sprintf("成绩更新提醒\n\n当前学期：%s\n查询时间：%s\n\n课程\t学分\t成绩\n%s", semester, data.QueryTime, rows)
}

// ---------- 自动关闭逻辑 ----------

func (s *Scheduler) lastSentKey(userID int, taskType string) string {
	return fmt.Sprintf("task:last_sent:%d:%s", userID, taskType)
}

func (s *Scheduler) updateLastSent(ctx context.Context, userID int, taskType string) {
	_ = s.kvRepo.Set(ctx, s.lastSentKey(userID, taskType), fmt.Sprintf("%d", time.Now().Unix()), 0)
}

// checkAutoDisable 检查是否长时间未触发提醒，若是则自动关闭任务并发送通知
func (s *Scheduler) checkAutoDisable(ctx context.Context, userID int, taskType string, maxDays int) {
	if maxDays <= 0 {
		return
	}

	key := s.lastSentKey(userID, taskType)
	val, err := s.kvRepo.Get(ctx, key)
	if err != nil {
		// 从未发送过提醒，开始计时
		_ = s.kvRepo.Set(ctx, key, fmt.Sprintf("%d", time.Now().Unix()), 0)
		return
	}

	lastSentUnix, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return
	}

	elapsed := time.Since(time.Unix(lastSentUnix, 0))
	if elapsed < time.Duration(maxDays)*24*time.Hour {
		return
	}

	// 超过最大天数 → 自动关闭
	_ = s.userTaskConfigRepo.DeleteTaskConfig(ctx, userID, taskType)
	_ = s.kvRepo.Del(ctx, key)

	// 发送关闭通知邮件
	user, _ := s.userRepo.GetUserByID(ctx, fmt.Sprintf("%d", userID))
	if user == nil || user.Email == nil || *user.Email == "" {
		return
	}

	var taskName, daysStr string
	switch taskType {
	case "electricity":
		taskName = "电费低余额提醒"
		daysStr = fmt.Sprintf("%d", maxDays)
	case "grade":
		taskName = "成绩更新提醒"
		daysStr = fmt.Sprintf("%d", maxDays)
	}

	body := fmt.Sprintf(`<h2>定时任务已自动关闭</h2>
<p>你好：</p>
<p>由于过去 <strong>%s</strong> 天内未触发任何提醒，你的「%s」定时任务已被自动关闭。</p>
<p>如需继续使用，请前往应用重新启用。</p>
<hr>
<p style="color:#6b85a6;font-size:12px">这是一封系统自动发送的邮件，请勿直接回复。</p>`,
		daysStr, taskName)

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 定时任务已自动关闭",
		Body:        body,
		ContentType: "text/html",
	}); err != nil {
		common.SysError(fmt.Sprintf("scheduler: user=%d %s 自动关闭通知邮件发送失败: %v", userID, taskType, err))
	}

	common.SysLog(fmt.Sprintf("scheduler: user=%d %s 自动关闭（%d天未触发）", userID, taskType, maxDays))
}
