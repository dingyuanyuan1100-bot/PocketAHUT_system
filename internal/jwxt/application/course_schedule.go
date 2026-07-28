package application

import (
	"context"
)

// GetJwxtClassSchedule 查询课程表（整学期）
func (s *Service) GetJwxtClassSchedule(ctx context.Context, userID string, params JwxtClassScheduleRequest) ([]byte, error) {
	body, err := s.JwxtRequest(ctx, userID, "GET", "xskb/xskb_list.do", map[string]string{"xnxq01id": params.Semester})
	if err != nil {
		return nil, err
	}
	return body, nil
}
