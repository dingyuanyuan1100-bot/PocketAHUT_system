package service

import (
	"fmt"

	"github.com/domye/campus/client"
	"github.com/domye/campus/types"
)

// ClassroomService 空教室查询业务逻辑
type ClassroomService struct {
	client client.ClassroomClient
}

// NewClassroomService 创建 ClassroomService
func NewClassroomService(c client.ClassroomClient) ClassroomService {
	return ClassroomService{client: c}
}

// QueryFree 查询空教室并返回精简后的教室列表
func (s *ClassroomService) QueryFree(req *types.ClassroomFreeRequest) ([]types.ClassroomRow, error) {
	// 确定实际用于外部查询的 timeSlot
	queryTimeSlot := req.TimeSlot
	isSessionMode := req.Session != ""
	if isSessionMode {
		mapped, ok := types.SessionToTimeSlot[req.Session]
		if !ok {
			return nil, fmt.Errorf("不支持的时段: %s，仅支持 上午、下午、晚上、全天", req.Session)
		}
		queryTimeSlot = mapped
	} else {
		if !types.ValidTimeSlots[req.TimeSlot] {
			return nil, fmt.Errorf("不支持的 timeSlot: %s，仅支持 1-2, 3-4, 5-6, 7-8, 9-10, 11-12", req.TimeSlot)
		}
	}

	// 调用外部 API（使用确定的 timeSlot）
	externalReq := &types.ClassroomFreeRequest{
		XQMC:      req.XQMC,
		LHMC:      req.LHMC,
		QueryDate: req.QueryDate,
		TimeSlot:  queryTimeSlot,
		ZWS:       req.ZWS,
	}
	externalResp, err := s.client.QueryFree(externalReq)
	if err != nil {
		return nil, err
	}

	// 精简响应：仅保留 ZWS 和 JSMC
	rows := make([]types.ClassroomRow, 0, len(externalResp.Rows))

	for _, row := range externalResp.Rows {
		// session 模式：检查附加节次是否有课，有则跳过
		if isSessionMode {
			checkPeriods := types.SessionCheckPeriods[req.Session]
			if hasOccupiedPeriod(row.TimeSlots, checkPeriods) {
				continue
			}
		}

		rows = append(rows, types.ClassroomRow{
			ZWS:  row.ZWS,
			JSMC: row.JSMC,
		})
	}

	return rows, nil
}

// hasOccupiedPeriod 检查 timeSlots 中是否存在任一指定时段有课
func hasOccupiedPeriod(timeSlots map[string]int, periods []string) bool {
	for _, p := range periods {
		if v, ok := timeSlots[p]; ok && v != 0 {
			return true
		}
	}
	return false
}
