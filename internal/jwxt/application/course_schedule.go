package application

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	"github.com/domye/campus/pkg/timeutil"
)

// GetJwxtMySchedule 查询当前账号整学期课表
func (s *Service) GetJwxtMySchedule(ctx context.Context, userID string, params JwxtClassScheduleRequest) ([]domain.JwxtClassScheduleResponse, error) {
	body, err := s.JwxtRequest(ctx, userID, "GET", "xskb/xskb_list.do", map[string]string{"xnxq01id": params.Semester})
	if err != nil {
		return nil, err
	}
	return parser.ParseClassSchedule(body)
}

// GetJwxtClassScheduleQuery 查询班级课表
// 通过 kbcx/kbxx_xzb_ifr 接口，POST 表单提交查询指定班级课表。
func (s *Service) GetJwxtClassScheduleQuery(ctx context.Context, userID string, params JwxtClassScheduleQueryRequest) ([]domain.JwxtScheduleTableItem, error) {
	return s.queryScheduleTable(ctx, userID, "kbcx/kbxx_xzb_ifr", params.ToPostParams())
}

// GetJwxtTeacherScheduleQuery 查询教师课表
func (s *Service) GetJwxtTeacherScheduleQuery(ctx context.Context, userID string, params JwxtTeacherScheduleQueryRequest) ([]domain.JwxtScheduleTableItem, error) {
	return s.queryScheduleTable(ctx, userID, "kbcx/kbxx_teacher_ifr", params.ToPostParams())
}

// GetJwxtClassroomScheduleQuery 查询教室课表
func (s *Service) GetJwxtClassroomScheduleQuery(ctx context.Context, userID string, params JwxtClassroomScheduleQueryRequest) ([]domain.JwxtScheduleTableItem, error) {
	return s.queryScheduleTable(ctx, userID, "kbcx/kbxx_classroom_ifr", params.ToPostParams())
}

// GetJwxtCourseScheduleQuery 查询课程课表
func (s *Service) GetJwxtCourseScheduleQuery(ctx context.Context, userID string, params JwxtCourseScheduleQueryRequest) ([]domain.JwxtScheduleTableItem, error) {
	return s.queryScheduleTable(ctx, userID, "kbcx/kbxx_kc_ifr", params.ToPostParams())
}

// queryScheduleTable 公共实体课表查询：POST 请求 + 解析实体×节次网格。
func (s *Service) queryScheduleTable(ctx context.Context, userID, path string, postParams map[string]string) ([]domain.JwxtScheduleTableItem, error) {
	body, err := s.JwxtRequest(ctx, userID, "POST", path, postParams)
	if err != nil {
		return nil, fmt.Errorf("课表查询失败: %w", err)
	}
	items, err := parser.ParseScheduleTable(body)
	if err != nil {
		return nil, fmt.Errorf("解析课表数据失败: %w", err)
	}
	return items, nil
}

// GetJwxtIdleClassroom 查询空教室
// 根据上游传入的日期和节次，查询教室课表后过滤出空教室。
// 教学楼课表按 (campusID, buildingID, semester) 缓存 12h，避免重复请求上游。
func (s *Service) GetJwxtIdleClassroom(ctx context.Context, userID string, req IdleClassroomRequest) ([]IdleClassroomResponse, error) {
	semester := timeutil.GetCurrentSemester()

	// 优先从缓存读取教学楼课表 HTML
	var htmlStr string
	hit := s.jwxtCacheRepo.GetBuildingSchedule(ctx, req.CampusID, req.BuildingID, semester, &htmlStr)
	if hit != nil || htmlStr == "" {
		// 缓存未命中，请求上游
		params := domain.JwxtClassroomScheduleQueryRequest{
			JwxtScheduleFilter: domain.JwxtScheduleFilter{Semester: semester},
			CampusID:            req.CampusID,
			BuildingID:          req.BuildingID,
		}
		body, err := s.JwxtRequest(ctx, userID, "POST", "kbcx/kbxx_classroom_ifr", params.ToPostParams())
		if err != nil {
			return nil, fmt.Errorf("课表查询失败: %w", err)
		}
		htmlStr = string(body)
		_ = s.jwxtCacheRepo.SetBuildingSchedule(ctx, req.CampusID, req.BuildingID, semester, htmlStr, 12*time.Hour)
	}

	weekday := timeutil.DateToWeekday(req.Date)
	if weekday == "" {
		return nil, fmt.Errorf("日期格式错误: %s，需要 2006-01-02", req.Date)
	}
	currentWeek := timeutil.WeekNumberByDate(config.GetConfig().Jwxt.SemesterStartDate, req.Date)

	rooms, err := parser.ParseIdleClassrooms([]byte(htmlStr), weekday, req.Section, currentWeek)
	if err != nil {
		return nil, fmt.Errorf("解析空教室数据失败: %w", err)
	}

	result := make([]IdleClassroomResponse, len(rooms))
	for i, room := range rooms {
		result[i] = IdleClassroomResponse{ClassRoom: room}
	}
	return result, nil
}
