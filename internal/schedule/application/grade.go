package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/mail"
	"github.com/domye/campus/pkg/timeutil"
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
	data, err := json.Marshal(items)
	if err != nil {
		logger.SysError(fmt.Sprintf("成绩快照序列化失败: %v", err))
		return ""
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// errUserNoEmail 表示用户未配置收件邮箱，任务无法投递通知。
var errUserNoEmail = errors.New("用户无邮箱")

// resolveNotifiableUser 读取用户并校验收件邮箱可用。
func (s *Scheduler) resolveNotifiableUser(ctx context.Context, uid string) (*userDB.User, error) {
	user, err := s.userRepo.GetUserByID(ctx, uid)
	if err != nil || user == nil || user.Email == nil || *user.Email == "" {
		return nil, errUserNoEmail
	}
	return user, nil
}

func (s *Scheduler) executeGrade(ctx context.Context, cfg userDB.UserTaskSchedule) error {
	uid := fmt.Sprintf("%d", cfg.UserID)
	semester := timeutil.GetCurrentSemester()

	grades, err := s.fetchGrades(ctx, uid, semester)
	if err != nil {
		return err
	}

	hash := gradeHash(grades)
	cacheKey := fmt.Sprintf("task:grade:snapshot:%d", cfg.UserID)
	oldHash, err := s.cacheRepo.Get(ctx, cacheKey)
	if err != nil {
		if !s.cacheRepo.IsNil(err) {
			return fmt.Errorf("读取成绩缓存失败: %w", err)
		}
		// 首次执行：只落快照、不发通知，避免给新用户补发历史成绩邮件。
		return s.saveGradeSnapshot(ctx, cacheKey, hash)
	}

	if oldHash == hash {
		return nil
	}

	user, err := s.resolveNotifiableUser(ctx, uid)
	if err != nil {
		return err
	}

	if err := s.mailGW.Send(ctx, mail.Message{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 成绩更新提醒",
		Body:        s.renderGradeBody(user, grades, semester),
		ContentType: "text/html",
	}); err != nil {
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	// 只有通知成功后才提交新快照；投递失败时保留旧 hash，让下一次调度继续重试。
	return s.saveGradeSnapshot(ctx, cacheKey, hash)
}

// fetchGrades 带超时地查询成绩，apperror 原样透传。
func (s *Scheduler) fetchGrades(ctx context.Context, uid, semester string) ([]jwxtApp.JwxtGradeResponse, error) {
	// 教务请求超时控制：防止因教务系统无响应导致 goroutine 泄漏，与 client 层统一超时
	reqCtx, cancel := context.WithTimeout(ctx, httputil.DefaultHTTPTimeout)
	defer cancel()

	grades, err := s.jwxtService.GetJwxtGradesWithPlan(reqCtx, uid, jwxtApp.JwxtGradeQueryRequest{
		Semester: semester,
	})
	// 补全源不可用时成绩仍可用于提醒，只记录不阻断；整体失败才放弃本轮调度。
	if err != nil && !apperror.IsPartial(err) {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, fmt.Errorf("成绩查询失败: %w", err)
	}
	if err != nil {
		logger.SysError("成绩补全数据不完整，按已取到的成绩发送提醒: " + err.Error())
	}
	return grades, nil
}

// saveGradeSnapshot 写入成绩快照。
func (s *Scheduler) saveGradeSnapshot(ctx context.Context, cacheKey, hash string) error {
	if err := s.cacheRepo.Set(ctx, cacheKey, hash, 180*24*3600); err != nil {
		return fmt.Errorf("成绩快照写入失败: %w", err)
	}
	return nil
}
