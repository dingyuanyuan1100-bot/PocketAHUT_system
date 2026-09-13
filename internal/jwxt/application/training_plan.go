package application

import (
	"context"
	"strings"
	"time"

	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/timeutil"
)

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

	allItems, err = parser.ParserTrainingPlanBytes(body)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析培养方案失败", err)
	}

	// 3. 写入缓存（24h + 随机偏移防雪崩）；失败仅记录日志，不影响主流程返回。
	if err := s.jwxtCacheRepo.SetTrainingPlan(ctx, userID, allItems, 8*time.Hour+timeutil.AddRandomTimeShift(-2*time.Hour, 2*time.Hour)); err != nil {
		logger.SysError("写入培养方案缓存失败: " + err.Error())
	}

	return filterItems(allItems, filter), nil
}

// filterItems 通用筛选逻辑
func filterItems(items []JwxtTrainingPlanItem, filter JwxtTrainingPlanFilter) []JwxtTrainingPlanItem {
	if filter.isEmpty() {
		return items
	}
	courseNameFilter := strings.ToLower(filter.CourseName)
	var filtered []JwxtTrainingPlanItem
	for _, item := range items {
		if itemMatchesFilter(item, filter, courseNameFilter) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// isEmpty 判断筛选条件是否全部为空（此时无需过滤）。
func (f JwxtTrainingPlanFilter) isEmpty() bool {
	return f.CourseSystem == "" && f.CourseAttr == "" && f.CourseName == "" && f.Semester == ""
}

// itemMatchesFilter 判断单个条目是否满足全部非空筛选条件。
// courseNameFilter 为已小写化的课程名关键字。
func itemMatchesFilter(item JwxtTrainingPlanItem, filter JwxtTrainingPlanFilter, courseNameFilter string) bool {
	if filter.CourseSystem != "" && item.CourseSystem != filter.CourseSystem {
		return false
	}
	if filter.CourseAttr != "" && item.CourseAttr != filter.CourseAttr {
		return false
	}
	if filter.CourseName != "" && !strings.Contains(strings.ToLower(item.CourseName), courseNameFilter) {
		return false
	}
	if filter.Semester != "" && item.Semester != filter.Semester {
		return false
	}
	return true
}
