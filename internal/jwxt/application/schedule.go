package application

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

// ---------- 课表查询 ----------

// GetJwxtClassSchedule 查询课程表（整学期）
func (s *Service) GetJwxtClassSchedule(userID string, params JwxtClassScheduleRequest) (string, error) {
	body, err := s.JwxtRequest(context.Background(), userID, "GET", "xskb/xskb_list.do", map[string]string{"xnxq01id": params.Semester})
	if err != nil {
		return "", err
	}
	return string(body), nil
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
		return nil, fmt.Errorf("解析培养方案失败: %w", err)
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
	var filtered []JwxtTrainingPlanItem
	for _, item := range items {
		if filter.CourseSystem != "" && item.CourseSystem != filter.CourseSystem {
			continue
		}
		if filter.CourseAttr != "" && item.CourseAttr != filter.CourseAttr {
			continue
		}
		if filter.CourseName != "" && !strings.Contains(strings.ToLower(item.CourseName), strings.ToLower(filter.CourseName)) {
			continue
		}
		if filter.Semester != "" && item.Semester != filter.Semester {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}
