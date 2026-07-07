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
func (s *ClassroomService) QueryFree(req *types.ClassroomFreeRequest) ([]types.ClassroomRow, *types.AppError) {
	// 校验 timeSlot
	if !types.ValidTimeSlots[req.TimeSlot] {
		return nil, types.NewAppError(types.ErrCodeInvalidParam, fmt.Sprintf("不支持的 timeSlot: %s，仅支持 1-2, 3-4, 5-6, 7-8, 1-4, 5-8, 9-11, 1-11", req.TimeSlot))
	}

	// 确定实际用于外部查询的 timeSlot
	queryTimeSlot := req.TimeSlot
	var checkPeriods []string
	if ct, ok := types.CompoundTimeSlots[req.TimeSlot]; ok {
		queryTimeSlot = ct.QueryTimeSlot
		checkPeriods = ct.CheckPeriods
	}

	// 调用外部 API
	externalReq := &types.ClassroomFreeRequest{
		XQMC:      req.XQMC,
		LHMC:      req.LHMC,
		QueryDate: req.QueryDate,
		TimeSlot:  queryTimeSlot,
		ZWS:       req.ZWS,
	}
	externalResp, extErr := s.client.QueryFree(externalReq)
	if extErr != nil {
		return nil, types.WrapAppError(types.ErrCodeUpstreamError, "查询空教室失败", extErr)
	}

	// 精简响应：仅保留 ZWS 和 JSMC
	rows := make([]types.ClassroomRow, 0, len(externalResp.Rows))

	for _, row := range externalResp.Rows {
		// 复合时间段：检查附加节次是否有课
		if len(checkPeriods) > 0 && hasOccupiedPeriod(row.TimeSlots, checkPeriods) {
			continue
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
