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

	"github.com/domye/campus/internal/client"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/timeutil"
	userDB "github.com/domye/campus/storage/database/user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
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

func (s *Scheduler) executeGrade(ctx context.Context, cfg userDB.UserTaskSchedule) error {
	if ok, _ := s.extSysUserRepo.HasBinding(ctx, fmt.Sprintf("%d", cfg.UserID), extSysUserCache.JwxtSysCode); !ok {
		return fmt.Errorf("用户未绑定教务系统")
	}

	uid := fmt.Sprintf("%d", cfg.UserID)

	// 教务请求超时控制：防止因教务系统无响应导致 goroutine 泄漏，与 client 层统一超时
	reqCtx, cancel := context.WithTimeout(ctx, httputil.DefaultHTTPTimeout)
	defer cancel()

	grades, err := s.jwxtService.GetJwxtGradesWithPlan(reqCtx, uid, jwxtApp.JwxtGradeQueryRequest{
		Semester: timeutil.GetCurrentSemester(),
	})
	if err != nil {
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
			return nil
		}
		return fmt.Errorf("读取成绩缓存失败: %w", err)
	}

	if oldHash == hash {
		return nil
	}

	if err := s.kvRepo.Set(ctx, cacheKey, hash, 180*24*time.Hour); err != nil {
		return fmt.Errorf("成绩快照写入失败: %w", err)
	}

	user, err := s.userRepo.GetUserByID(ctx, uid)
	if err != nil || user.Email == nil || *user.Email == "" {
		return fmt.Errorf("用户无邮箱")
	}

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 成绩更新提醒",
		Body:        s.renderGradeBody(user, grades, timeutil.GetCurrentSemester()),
		ContentType: "text/html",
	}); err != nil {
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	return nil
}
