package application

import (
	"context"
	"strings"
	"time"

	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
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

// buildPlanScoreMap 从培养方案缓存（或拉取）构建课程名→分数映射
func (s *Service) buildPlanScoreMap(ctx context.Context, userID string) map[string]string {
	var items []JwxtTrainingPlanItem
	if err := s.jwxtCacheRepo.GetTrainingPlan(ctx, userID, &items); err != nil || items == nil {
		// 缓存未命中，用超时 context 拉取（防 HTTP 断开导致取消，且不无限等待上游）
		bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var err error
		items, err = s.GetJwxtTrainingPlan(bgCtx, userID, JwxtTrainingPlanFilter{})
		if err != nil {
			logger.SysError("buildPlanScoreMap 拉取培养方案失败: " + err.Error())
		}
	}
	if len(items) == 0 {
		return nil
	}
	m := make(map[string]string, len(items))
	for _, item := range items {
		if !strings.HasPrefix(item.Completion, "已修(") || !strings.HasSuffix(item.Completion, ")") {
			continue
		}
		score := strings.TrimSuffix(strings.TrimPrefix(item.Completion, "已修("), ")")
		if score != "" {
			m[item.CourseName] = score
		}
	}
	return m
}

// GetJwxtGradesWithPlan 查询成绩，空分数用培养方案数据交叉填充
func (s *Service) GetJwxtGradesWithPlan(ctx context.Context, userID string, params JwxtGradeQueryRequest) ([]JwxtGradeResponse, error) {
	body, err := s.GetJwxtGrades(ctx, userID, params)
	if err != nil {
		return nil, err
	}

	grades, err := parser.ParserJwxtGradesBytes(body)
	if err != nil {
		return nil, err
	}

	// 先检查是否全都有分数，避免不必要的培养方案拉取
	planScores := s.buildPlanScoreMap(ctx, userID)
	if len(planScores) == 0 {
		return grades, nil
	}

	// 一遍完成 enrichment：同时填充空分数
	for i := range grades {
		if grades[i].Score == "" {
			if score, ok := planScores[grades[i].CourseName]; ok {
				grades[i].Score = score
			}
		}
	}
	return grades, nil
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

	body, err := s.JwxtRequestTimeout(ctx, userID, "GET", "dzqd/cjpmzmdy.do", map[string]string{"dyz": dyz}, 60*time.Second)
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

	_ = s.jwxtCacheRepo.SetRankingProof(ctx, userID, result, 4*time.Hour+infrastructure.AddRandomTimeShift(-1*time.Hour, 1*time.Hour))
	return result, nil
}
