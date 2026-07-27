package application

import (
	"context"
	"strings"
	"time"

	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

// ---------- 教材查询 ----------

// GetJwxtTextbooks 查询教材（缓存 6 小时 + 随机偏移）
func (s *Service) GetJwxtTextbooks(ctx context.Context, userID string, params JwxtTextbookRequest) ([]JwxtTextbookItem, error) {
	var cached []JwxtTextbookItem
	if err := s.jwxtCacheRepo.GetTextbook(ctx, userID, params.Xnxqid, &cached); err == nil && cached != nil {
		return cached, nil
	}

	body, err := s.JwxtRequest(ctx, userID, "POST", "/nxsjc/xsjcqr", map[string]string{
		"xnxqid": params.Xnxqid,
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询教材失败", err)
	}

	items, err := parser.ParseJwxtTextbooks(string(body))
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析教材数据失败", err)
	}
	if items == nil {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "教材数据为空")
	}

	_ = s.jwxtCacheRepo.SetTextbook(ctx, userID, params.Xnxqid, items, 6*time.Hour+infrastructure.AddRandomTimeShift(-1*time.Hour, 1*time.Hour))
	return items, nil
}

// GetJwxtTrainingPlan 查询培养方案，支持缓存和筛选
// 返回全量筛选后的数据，分页由 caller 处理
func (s *Service) GetJwxtTrainingPlan(ctx context.Context, userID string, filter JwxtTrainingPlanFilter) ([]JwxtTrainingPlanItem, error) {
	// 1. 尝试读缓存
	var allItems []JwxtTrainingPlanItem
	if err := s.jwxtCacheRepo.GetTrainingPlan(ctx, userID, &allItems); err == nil && allItems != nil {
		// 缓存命中，直接筛选
		return filterItems(allItems, filter), nil
	}

	// 2. 缓存未命中，从教务系统抓取
	body, err := s.JwxtRequest(ctx, userID, "GET", "/pyfa/topyfamx", nil)
	if err != nil {
		return nil, err
	}

	allItems, err = parser.ParserTrainingPlan(string(body))
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析培养方案失败", err)
	}

	// 3. 写入缓存（24h + 随机偏移防雪崩）
	_ = s.jwxtCacheRepo.SetTrainingPlan(ctx, userID, allItems, 8*time.Hour+infrastructure.AddRandomTimeShift(-2*time.Hour, 2*time.Hour))

	return filterItems(allItems, filter), nil
}

// filterItems 通用筛选逻辑
func filterItems(items []JwxtTrainingPlanItem, filter JwxtTrainingPlanFilter) []JwxtTrainingPlanItem {
	if filter.CourseSystem == "" && filter.CourseAttr == "" && filter.CourseName == "" && filter.Semester == "" {
		return items
	}
	courseNameFilter := strings.ToLower(filter.CourseName)
	var filtered []JwxtTrainingPlanItem
	for _, item := range items {
		if filter.CourseSystem != "" && item.CourseSystem != filter.CourseSystem {
			continue
		}
		if filter.CourseAttr != "" && item.CourseAttr != filter.CourseAttr {
			continue
		}
		if filter.CourseName != "" && !strings.Contains(strings.ToLower(item.CourseName), courseNameFilter) {
			continue
		}
		if filter.Semester != "" && item.Semester != filter.Semester {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}
