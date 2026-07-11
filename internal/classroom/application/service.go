package application

import (
	"fmt"

	"github.com/domye/campus/client"
	classroomDomain "github.com/domye/campus/internal/classroom/domain"
	"github.com/domye/campus/pkg/apperror"
)

// Service 空教室查询业务逻辑
type Service struct {
	client client.ClassroomClient
}

// NewService 创建空教室查询服务
func NewService(c client.ClassroomClient) *Service {
	return &Service{client: c}
}

// QueryFree 查询空教室并返回精简后的教室列表
func (s *Service) QueryFree(req *FreeRequest) ([]FreeRow, *apperror.AppError) {
	if !ValidTimeSlots[req.TimeSlot] {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam,
			fmt.Sprintf("不支持的 timeSlot: %s，仅支持 1-2, 3-4, 5-6, 7-8, 1-4, 5-8, 9-11, 1-11", req.TimeSlot))
	}

	queryTimeSlot := req.TimeSlot
	var checkPeriods []string
	if ct, ok := CompoundTimeSlots[req.TimeSlot]; ok {
		queryTimeSlot = ct.QueryTimeSlot
		checkPeriods = ct.CheckPeriods
	}

	externalReq := &classroomDomain.ClassroomFreeRequest{
		XQMC: req.XQMC, LHMC: req.LHMC,
		QueryDate: req.QueryDate, TimeSlot: queryTimeSlot, ZWS: req.ZWS,
	}
	externalResp, extErr := s.client.QueryFree(externalReq)
	if extErr != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询空教室失败", extErr)
	}

	rows := make([]FreeRow, 0, len(externalResp.Rows))
	for _, row := range externalResp.Rows {
		if len(checkPeriods) > 0 && hasOccupiedPeriod(row.TimeSlots, checkPeriods) {
			continue
		}
		rows = append(rows, FreeRow{ZWS: row.ZWS, JSMC: row.JSMC})
	}
	return rows, nil
}

func hasOccupiedPeriod(timeSlots map[string]int, periods []string) bool {
	for _, p := range periods {
		if v, ok := timeSlots[p]; ok && v != 0 {
			return true
		}
	}
	return false
}
