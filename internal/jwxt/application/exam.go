package application

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	"github.com/domye/campus/internal/shared"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

// ---------- 考试安排 ----------

// GetJwxtExamSchedule 查询考试安排（缓存 3 小时左右）
func (s *Service) GetJwxtExamSchedule(ctx context.Context, userID string, params JwxtExamScheduleRequest) ([]JwxtExamScheduleResponse, error) {
	var cached []JwxtExamScheduleResponse
	if err := s.jwxtCacheRepo.GetExam(ctx, userID, params.Semester, &cached); err == nil && cached != nil {
		return cached, nil
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type examResp struct {
		body []byte
		err  error
	}
	chC := make(chan examResp, 1)
	chD := make(chan examResp, 1)
	common.Go(func() {
		body, err := s.JwxtRequest(ctx, userID, "GET", "/xsks/xsksap_list", map[string]string{"xnxqid": params.Semester})
		select {
		case chC <- examResp{body, err}:
		case <-ctx.Done():
		}
	})
	common.Go(func() {
		body, err := s.JwxtRequest(ctx, userID, "GET", "/xsks/xsstk_list", map[string]string{"xnxqid": params.Semester})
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

	allList := append(parser.ParseExamSchedule(string(rC.body), domain.CExamSchedule), parser.ParseExamSchedule(string(rD.body), domain.DExamSchedule)...)

	sort.Slice(allList, func(i, j int) bool {
		tI, errI := parseExamTime(allList[i].ExamTime)
		tJ, errJ := parseExamTime(allList[j].ExamTime)
		if errI != nil || errJ != nil {
			return errI == nil && errJ != nil
		}
		return tI.Before(tJ)
	})

	// 过滤今日之前的考试
	today := shared.TodayZero()
	filtered := allList[:0]
	for _, e := range allList {
		t, err := parseExamTime(e.ExamTime)
		if err != nil || !t.Before(today) {
			filtered = append(filtered, e)
		}
	}
	allList = filtered

	if err := s.jwxtCacheRepo.SetExam(ctx, userID, params.Semester, allList, 3*time.Hour+infrastructure.AddRandomTimeShift(-30*time.Minute, 30*time.Minute)); err != nil {
		common.SysError("写入考试安排缓存失败: " + err.Error())
	}

	return allList, nil
}

func parseExamTime(s string) (time.Time, error) {
	if len(s) >= 16 {
		return time.Parse("2006-01-02 15:04", s[:16])
	}
	return time.Time{}, fmt.Errorf("无法解析考试时间: %s", s)
}
