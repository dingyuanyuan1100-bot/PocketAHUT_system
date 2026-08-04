package application

import (
	"context"
	"strings"
	"time"

	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/randutil"
)

// ---------- 成绩查询 ----------

// GetJwxtGrades 查询成绩，返回原始 HTML bytes
func (s *Service) GetJwxtGrades(ctx context.Context, userID string, params JwxtGradeQueryRequest) ([]byte, error) {
	body, err := s.JwxtRequest(ctx, userID, "GET", "/kscj/cjcx_list", map[string]string{
		"kksj": params.Semester,
		"kcxz": params.Type,
		"kcmc": params.Course,
	})
	if err != nil {
		return nil, err
	}
	return body, nil
}

// buildPlanScoreMapFromItems 从培养方案条目构建课程名到成绩的映射。
func buildPlanScoreMapFromItems(items []JwxtTrainingPlanItem) map[string]string {
	result := make(map[string]string, len(items))
	for _, item := range items {
		if !strings.HasPrefix(item.Completion, "已修(") || !strings.HasSuffix(item.Completion, ")") {
			continue
		}
		score := strings.TrimSuffix(strings.TrimPrefix(item.Completion, "已修("), ")")
		if score != "" {
			result[item.CourseName] = score
		}
	}
	return result
}

// buildPlanScoreMap 从培养方案缓存或教务系统构建课程名到成绩的映射。
func (s *Service) buildPlanScoreMap(ctx context.Context, userID string) map[string]string {
	var items []JwxtTrainingPlanItem
	if err := s.jwxtCacheRepo.GetTrainingPlan(ctx, userID, &items); err != nil || items == nil {
		planCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		var err error
		items, err = s.GetJwxtTrainingPlan(planCtx, userID, JwxtTrainingPlanFilter{})
		if err != nil {
			logger.SysError("buildPlanScoreMap 拉取培养方案失败: " + err.Error())
			return nil
		}
	}
	return buildPlanScoreMapFromItems(items)
}

// GetJwxtGradesWithPlan 查询成绩，空分数优先用 jwxtapp，失败时回退培养方案。
// 主数据源为 jwxt HTML 解析；两个补全数据源均不覆盖已有成绩。
func (s *Service) GetJwxtGradesWithPlan(ctx context.Context, userID string, params JwxtGradeQueryRequest) ([]JwxtGradeResponse, error) {
	body, err := s.GetJwxtGrades(ctx, userID, params)
	if err != nil {
		return nil, err
	}

	grades, err := parser.ParserJwxtGradesBytes(body)
	if err != nil {
		return nil, err
	}

	scores := s.buildAppScoreMap(ctx, userID, params.Semester)
	if len(scores) == 0 {
		scores = s.buildPlanScoreMap(ctx, userID)
	}
	for i := range grades {
		if score, ok := scores[grades[i].CourseName]; ok && grades[i].Score == "" {
			grades[i].Score = score
		}
	}
	return grades, nil
}

// buildAppScoreMap 从 jwxtapp 成绩（termGPA JSON）构建课程名到成绩的映射。
func (s *Service) buildAppScoreMap(ctx context.Context, userID, semester string) map[string]string {
	result, err := s.QueryJwxtAppGrade(ctx, userID, semester)
	if err != nil || result == nil {
		return nil
	}
	m := make(map[string]string, len(result.Achievement))
	for _, item := range result.Achievement {
		if item.Fraction != "" {
			m[item.CourseName] = item.Fraction
		}
	}
	return m
}

// GetJwxtGradeDetail 查询成绩明细
func (s *Service) GetJwxtGradeDetail(ctx context.Context, userID string, params JwxtGradeDetailRequest) (*JwxtGradeDetailResponse, error) {
	body, err := s.JwxtRequest(ctx, userID, "GET", "/kscj/pscj_list.do", map[string]string{
		"jx0404id": params.Jx0404id,
		"cj0708id": params.Cj0708id,
		"zcj":      params.Zcj,
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询成绩明细失败", err)
	}

	detail, err := parser.ParserJwxtGradeDetailBytes(body)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析成绩明细失败", err)
	}
	return detail, nil
}

// GetJwxtRankingProof 查询成绩排名证明（PDF 解析为结构化 JSON，缓存 4 小时）。
// 路由: /dzqd/cjpmzmdy.do?dyz=0
func (s *Service) GetJwxtRankingProof(ctx context.Context, userID string, dyz string) (*JwxtRankingProofResponse, error) {
	var cached JwxtRankingProofResponse
	if err := s.jwxtCacheRepo.GetRankingProof(ctx, userID, &cached); err == nil {
		return &cached, nil
	}

	body, err := s.JwxtRequest(ctx, userID, "GET", "dzqd/cjpmzmdy.do", map[string]string{"dyz": dyz})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询排名证明失败", err)
	}

	text, err := parser.ExtractPDFText(body)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "PDF 文本提取失败", err)
	}

	result, err := parser.ParseRankingProof(text)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "排名数据解析失败", err)
	}

	if err := s.jwxtCacheRepo.SetRankingProof(ctx, userID, result, 4*time.Hour+randutil.AddRandomTimeShift(-1*time.Hour, 1*time.Hour)); err != nil {
		logger.SysError("写入排名证明缓存失败: " + err.Error())
	}
	return result, nil
}
