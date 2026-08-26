package application

import (
	"context"
	"fmt"

	"github.com/domye/campus/internal/jwxt/domain"
)

// defaultKbjcmsID 固定值：默认节次模式（引用 domain 层常量）
var defaultKbjcmsID = domain.DefaultKbjcmsID

// GetJwxtClassSchedule 查询课程表（整学期）
func (s *Service) GetJwxtClassSchedule(ctx context.Context, userID string, params JwxtClassScheduleRequest) ([]byte, error) {
	body, err := s.JwxtRequest(ctx, userID, "GET", "xskb/xskb_list.do", map[string]string{"xnxq01id": params.Semester})
	if err != nil {
		return nil, err
	}
	return body, nil
}

// GetJwxtClassScheduleQuery 查询班级课表
// 通过 kbcx/kbxx_xzb_ifr 接口，POST 表单提交查询指定班级课表。
func (s *Service) GetJwxtClassScheduleQuery(ctx context.Context, userID string, params JwxtClassScheduleQueryRequest) ([]byte, error) {
	params = withClassScheduleDefaults(params)

	postParams := map[string]string{
		"xnxqh":    params.Semester,
		"kbjcmsid": defaultKbjcmsID,
		"skyx":      params.Department,
		"sknj":      params.Grade,
		"skzy":      params.Major,
		"skbjid":    "",
		"skbj":      params.ClassName,
		"zc1":       params.WeekFrom,
		"zc2":       params.WeekTo,
		"skxq1":     params.WeekdayFrom,
		"skxq2":     params.WeekdayTo,
		"jc1":       params.SectionFrom,
		"jc2":       params.SectionTo,
	}

	body, err := s.JwxtRequest(ctx, userID, "POST", "kbcx/kbxx_xzb_ifr", postParams)
	if err != nil {
		return nil, fmt.Errorf("班级课表查询失败: %w", err)
	}
	return body, nil
}

// withClassScheduleDefaults 填充空字段的默认值。
func withClassScheduleDefaults(p JwxtClassScheduleQueryRequest) JwxtClassScheduleQueryRequest {
	return p
}

// GetJwxtTeacherScheduleQuery 查询教师课表
func (s *Service) GetJwxtTeacherScheduleQuery(ctx context.Context, userID string, params JwxtTeacherScheduleQueryRequest) ([]byte, error) {
	body, err := s.JwxtRequest(ctx, userID, "POST", "kbcx/kbxx_teacher_ifr", params.ToPostParams())
	if err != nil {
		return nil, fmt.Errorf("教师课表查询失败: %w", err)
	}
	return body, nil
}

// GetJwxtClassroomScheduleQuery 查询教室课表
func (s *Service) GetJwxtClassroomScheduleQuery(ctx context.Context, userID string, params JwxtClassroomScheduleQueryRequest) ([]byte, error) {
	body, err := s.JwxtRequest(ctx, userID, "POST", "kbcx/kbxx_classroom_ifr", params.ToPostParams())
	if err != nil {
		return nil, fmt.Errorf("教室课表查询失败: %w", err)
	}
	return body, nil
}

// GetJwxtCourseScheduleQuery 查询课程课表
func (s *Service) GetJwxtCourseScheduleQuery(ctx context.Context, userID string, params JwxtCourseScheduleQueryRequest) ([]byte, error) {
	body, err := s.JwxtRequest(ctx, userID, "POST", "kbcx/kbxx_kc_ifr", params.ToPostParams())
	if err != nil {
		return nil, fmt.Errorf("课程课表查询失败: %w", err)
	}
	return body, nil
}
