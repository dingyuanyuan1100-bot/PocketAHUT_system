package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	htmltemplate "html/template"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	electricityService *ElectricityService
	jwxtService        *JwxtService
	mailGW             client.MailGateway
	airThreshold       float64
	roomThreshold      float64
	sem                chan struct{}
	electricityTmpl    *htmltemplate.Template
	gradeTmpl          *htmltemplate.Template
}

// setElectricityTemplate 设置电费提醒邮件模板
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

func NewScheduler(electricityService *ElectricityService, jwxtService *JwxtService, mailGW client.MailGateway) *Scheduler {
	return &Scheduler{
		electricityService: electricityService,
		jwxtService:        jwxtService,
		mailGW:             mailGW,
		airThreshold:       config.AirThreshold(),
		roomThreshold:      config.RoomThreshold(),
		sem:                make(chan struct{}, 10),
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
	cfgs, err := model.GetElectricityConfigsByPushTime(ctx, hhmm)
	if err != nil {
		common.SysError("scheduler: 查询电费配置失败: " + err.Error())
	} else {
		for _, cfg := range cfgs {
			s.dispatch(ctx, cfg)
		}
	}

	// 成绩任务：按 check_offset 匹配
	offset := (now.Hour()*60 + now.Minute()) % 240
	cfgs, err = model.GetGradeConfigsByOffset(ctx, offset)
	if err != nil {
		common.SysError("scheduler: 查询成绩配置失败: " + err.Error())
	} else {
		for _, cfg := range cfgs {
			s.dispatch(ctx, cfg)
		}
	}
}

func (s *Scheduler) dispatch(ctx context.Context, cfg model.UserTaskConfig) {
	s.sem <- struct{}{}
	go func() {
		defer func() {
			<-s.sem
			if r := recover(); r != nil {
				common.SysError(fmt.Sprintf("scheduler: panic user=%d type=%s: %v", cfg.UserID, cfg.TaskType, r))
			}
		}()

		// 幂等锁：同用户同任务同天只执行一次
		if common.RedisEnabled && common.RDB != nil {
			lockKey := fmt.Sprintf("task:lock:%d:%s:%s", cfg.UserID, cfg.TaskType, time.Now().Format("2006-01-02"))
			ok, err := common.RDB.SetNX(ctx, lockKey, "1", 2*time.Hour).Result()
			if err != nil || !ok {
				return
			}
		}

		switch cfg.TaskType {
		case "electricity":
			s.executeElectricity(ctx, cfg)
		case "grade":
			s.executeGrade(ctx, cfg)
		}
	}()
}

// ---------- 电费任务 ----------

func (s *Scheduler) executeElectricity(ctx context.Context, cfg model.UserTaskConfig) {
	if !model.UserHasDormBinding(ctx, cfg.UserID) {
		return
	}

	balance, err := s.electricityService.GetElectricityBalanceByUser(ctx, cfg.UserID)
	if err != nil {
		common.SysLog(fmt.Sprintf("scheduler: user=%d 电费查询失败: %v", cfg.UserID, err))
		return
	}

	if balance.AirRemainAmp >= s.airThreshold && balance.RoomRemainAmp >= s.roomThreshold {
		return
	}

	user, _ := model.GetUserByID(ctx, fmt.Sprintf("%d", cfg.UserID))
	if user == nil || user.Email == nil || *user.Email == "" {
		return
	}

	dorm, err := model.GetDormBindingByUserID(ctx, cfg.UserID)
	if err != nil {
		return
	}

	body := s.renderElectricityBody(user, dorm, balance)

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 电费低余额提醒",
		Body:        body,
		ContentType: "text/html",
	}); err != nil {
		common.SysError(fmt.Sprintf("scheduler: user=%d 电费邮件发送失败: %v", cfg.UserID, err))
	}
}

// ---------- 成绩任务 ----------

func (s *Scheduler) executeGrade(ctx context.Context, cfg model.UserTaskConfig) {
	uid := fmt.Sprintf("%d", cfg.UserID)

	if !model.UserHasJwxtBinding(ctx, cfg.UserID) {
		return
	}

	grades, err := s.jwxtService.GetJwxtGradesWithPlan(ctx, uid, types.JwxtGradeQueryRequest{
			Semester: common.GetCurrentSemester(),
		})
	if err != nil {
		common.SysLog(fmt.Sprintf("scheduler: user=%d 成绩查询失败: %v", cfg.UserID, err))
		return
	}

	hash := gradeHash(grades)

	cacheKey := fmt.Sprintf("task:grade:snapshot:%d", cfg.UserID)
	oldHash, err := common.RedisGet(ctx, cacheKey)
	if err != nil {
		// 首次运行，缓存但不发邮件
		_ = common.RedisSet(ctx, cacheKey, hash, 0)
		return
	}

	if oldHash == hash {
		return
	}

	_ = common.RedisSet(ctx, cacheKey, hash, 0)

	user, _ := model.GetUserByID(ctx, uid)
	if user == nil || user.Email == nil || *user.Email == "" {
		return
	}

	semester := common.GetCurrentSemester()
	body := s.renderGradeBody(user, grades, semester)

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 成绩更新提醒",
		Body:        body,
		ContentType: "text/html",
	}); err != nil {
		common.SysError(fmt.Sprintf("scheduler: user=%d 成绩邮件发送失败: %v", cfg.UserID, err))
	}
}

// ---------- 测试辅助接口（复用完全相同逻辑，带错误返回） ----------

// TestExecuteElectricity 手动触发电费提醒测试（跳过幂等锁），返回执行结果/错误
func (s *Scheduler) TestExecuteElectricity(ctx context.Context, userID int) error {
	if !model.UserHasDormBinding(ctx, userID) {
		return fmt.Errorf("用户 %d 未绑定宿舍", userID)
	}

	balance, err := s.electricityService.GetElectricityBalanceByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("电费查询失败: %w", err)
	}

	if balance.AirRemainAmp >= s.airThreshold && balance.RoomRemainAmp >= s.roomThreshold {
		return fmt.Errorf("电量充足(空调=%.2f, 房间=%.2f)，高于阈值(空调=%.1f, 房间=%.1f)，无需提醒",
			balance.AirRemainAmp, balance.RoomRemainAmp, s.airThreshold, s.roomThreshold)
	}

	user, err := model.GetUserByID(ctx, fmt.Sprintf("%d", userID))
	if err != nil {
		return fmt.Errorf("获取用户信息失败: %w", err)
	}
	if user.Email == nil || *user.Email == "" {
		return fmt.Errorf("用户 %d 未绑定邮箱", userID)
	}

	dorm, err := model.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("获取宿舍绑定失败: %w", err)
	}

	body := s.renderElectricityBody(user, dorm, balance)

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 电费低余额提醒",
		Body:        body,
		ContentType: "text/html",
	}); err != nil {
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	return nil
}

// TestExecuteGrade 手动触发成绩提醒测试（跳过幂等锁），返回执行结果/错误
// force 为 true 时将强制发送邮件（跳过 hash 比较），用于测试
func (s *Scheduler) TestExecuteGrade(ctx context.Context, userID int, force bool) error {
	uid := fmt.Sprintf("%d", userID)

	if !model.UserHasJwxtBinding(ctx, userID) {
		return fmt.Errorf("用户 %d 未绑定教务系统", userID)
	}

	grades, err := s.jwxtService.GetJwxtGradesWithPlan(ctx, uid, types.JwxtGradeQueryRequest{
			Semester: common.GetCurrentSemester(),
		})
	if err != nil {
		return fmt.Errorf("成绩查询失败: %w", err)
	}

	if !force {
		hash := gradeHash(grades)
		cacheKey := fmt.Sprintf("task:grade:snapshot:%d", userID)
		oldHash, err := common.RedisGet(ctx, cacheKey)
		if err != nil {
			_ = common.RedisSet(ctx, cacheKey, hash, 0)
			return fmt.Errorf("成绩缓存已初始化（首次运行），下次检测到变化时会发邮件")
		}
		if oldHash == hash {
			return fmt.Errorf("成绩无变化，无需发送")
		}
		_ = common.RedisSet(ctx, cacheKey, hash, 0)
	}

	user, err := model.GetUserByID(ctx, uid)
	if err != nil {
		return fmt.Errorf("获取用户信息失败: %w", err)
	}
	if user.Email == nil || *user.Email == "" {
		return fmt.Errorf("用户 %d 未绑定邮箱", userID)
	}

	semester := common.GetCurrentSemester()
	body := s.renderGradeBody(user, grades, semester)

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 成绩更新提醒",
		Body:        body,
		ContentType: "text/html",
	}); err != nil {
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	return nil
}

func gradeHash(grades []types.JwxtGradeResponse) string {
	data, _ := json.Marshal(grades)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// ---------- 模板渲染 ----------

type electricityTmplData struct {
	Username             string
	DormAddr             string
	AirRemainAmp         float64
	AirRemainAmpFormatted string
	RoomRemainAmp        float64
	RoomRemainAmpFormatted string
	ThresholdAir          float64
	ThresholdAirFormatted   string
	ThresholdRoom         float64
	ThresholdRoomFormatted  string
	Email                string
	Year                 int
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

func (s *Scheduler) renderElectricityBody(user *model.User, dorm *model.DormBinding, balance *types.ElectricityBalanceResult) string {
	data := electricityTmplData{
		Username:              user.Username,
		DormAddr:              fmt.Sprintf("%s-%s-%s", dorm.Xiaoqu, dorm.LdId, dorm.RoomNo),
		AirRemainAmp:          balance.AirRemainAmp,
		AirRemainAmpFormatted: fmt.Sprintf("%.2f", balance.AirRemainAmp),
		RoomRemainAmp:         balance.RoomRemainAmp,
		RoomRemainAmpFormatted: fmt.Sprintf("%.2f", balance.RoomRemainAmp),
		ThresholdAir:             s.airThreshold,
		ThresholdAirFormatted:    fmt.Sprintf("%.1f", s.airThreshold),
		ThresholdRoom:            s.roomThreshold,
		ThresholdRoomFormatted:   fmt.Sprintf("%.1f", s.roomThreshold),
		Email:                 *user.Email,
		Year:                  time.Now().Year(),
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

func (s *Scheduler) renderGradeBody(user *model.User, grades []types.JwxtGradeResponse, semester string) string {
	items := make([]gradeCourseItem, 0, len(grades))
	for _, g := range grades {
		color := "#27ae60"
		score := g.Score
		if score == "" || score == "-" {
			color = "#6b85a6"
		} else if score < "60" {
			color = "#c0392b"
		} else if score >= "90" {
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
