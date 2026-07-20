package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/timeutil"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- 成绩任务 ----------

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
		Semester: timeutil.GetCurrentSemester(),
	})
	if err != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return appErr
		}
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
		Body:        s.renderGradeBody(user, grades, timeutil.GetCurrentSemester()),
		ContentType: "text/html",
	}); err != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
	_ = s.userTaskConfigRepo.UpdateTaskConfigCheckTime(ctx, cfg.ID)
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
