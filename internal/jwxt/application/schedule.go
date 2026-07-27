package application

import (
	"context"
	"sort"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/timeutil"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

// ---------- 课表查询 ----------

// GetJwxtClassSchedule 查询课程表（整学期）
func (s *Service) GetJwxtClassSchedule(ctx context.Context, userID string, params JwxtClassScheduleRequest) (string, error) {
	body, err := s.JwxtRequest(ctx, userID, "GET", "xskb/xskb_list.do", map[string]string{"xnxq01id": params.Semester})
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// ---------- 考试安排 ----------

// GetJwxtExamSchedule 查询考试安排（缓存 3 小时左右）
func (s *Service) GetJwxtExamSchedule(ctx context.Context, userID string, params JwxtExamScheduleRequest) ([]JwxtExamScheduleResponse, error) {
	var cached []JwxtExamScheduleResponse
	if err := s.jwxtCacheRepo.GetExam(ctx, userID, params.Semester, &cached); err == nil && cached != nil {
		return cached, nil
	}

	results, err := s.fetchExamSchedules(ctx, userID, params.Semester)
	if err != nil {
		return nil, err
	}

	results = sortAndFilterExams(results)

	if err := s.jwxtCacheRepo.SetExam(ctx, userID, params.Semester, results, 3*time.Hour+infrastructure.AddRandomTimeShift(-30*time.Minute, 30*time.Minute)); err != nil {
		common.SysError("写入考试安排缓存失败: " + err.Error())
	}

	return results, nil
}

// fetchExamSchedules 并发拉取正考和补考安排并解析
func (s *Service) fetchExamSchedules(ctx context.Context, userID string, semester string) ([]JwxtExamScheduleResponse, error) {
	// 加超时防止上游卡死
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	type examResp struct {
		body []byte
		err  error
	}
	chC := make(chan examResp, 1)
	chD := make(chan examResp, 1)
	common.Go(func() {
		body, err := s.JwxtRequest(ctx, userID, "GET", "/xsks/xsksap_list", map[string]string{"xnxqid": semester})
		select {
		case chC <- examResp{body, err}:
		case <-ctx.Done():
		}
	})
	common.Go(func() {
		body, err := s.JwxtRequest(ctx, userID, "GET", "/xsks/xsstk_list", map[string]string{"xnxqid": semester})
		select {
		case chD <- examResp{body, err}:
		case <-ctx.Done():
		}
	})

	rC := <-chC
	if rC.err != nil {
		cancel()
		return nil, rC.err
	}
	rD := <-chD
	if rD.err != nil {
		cancel()
		return nil, rD.err
	}

	rCList, errC := parser.ParseExamSchedule(string(rC.body), domain.CExamSchedule)
	if errC != nil {
		cancel()
		return nil, errC
	}
	rDList, errD := parser.ParseExamSchedule(string(rD.body), domain.DExamSchedule)
	if errD != nil {
		cancel()
		return nil, errD
	}
	return append(rCList, rDList...), nil
}

// sortAndFilterExams 一次解析全部时间，排序后过滤已过期的考试
func sortAndFilterExams(schedules []JwxtExamScheduleResponse) []JwxtExamScheduleResponse {
	type parsedExam struct {
		item  JwxtExamScheduleResponse
		time  time.Time
		valid bool
	}
	today := timeutil.TodayZero()
	parsed := make([]parsedExam, 0, len(schedules))
	for _, item := range schedules {
		t, err := parseExamTime(item.ExamTime)
		parsed = append(parsed, parsedExam{item: item, time: t, valid: err == nil})
	}

	// 按时间升序，无效时间排最后
	sort.Slice(parsed, func(i, j int) bool {
		if !parsed[i].valid {
			return false
		}
		if !parsed[j].valid {
			return true
		}
		return parsed[i].time.Before(parsed[j].time)
	})

	// 过滤今日之前的考试
	result := make([]JwxtExamScheduleResponse, 0, len(parsed))
	for _, p := range parsed {
		if !p.valid || !p.time.Before(today) {
			result = append(result, p.item)
		}
	}
	return result
}

func parseExamTime(s string) (time.Time, error) {
	if len(s) >= 16 {
		return time.Parse("2006-01-02 15:04", s[:16])
	}
	return time.Time{}, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无法解析考试时间: "+s)
}
