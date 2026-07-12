package application

import (
	"context"
	"fmt"

	"github.com/domye/campus/internal/laundry/domain"
	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/domye/campus/pkg/apperror"
)

// Gateway 洗衣机查询接口
type Gateway interface {
	QueryLaundryDevices(positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error)
}

// Service 洗衣机服务
type Service struct {
	client   Gateway
	dormRepo dormDB.DormRepoInterface
}

// NewService 创建洗衣机服务
func NewService(client Gateway, dormRepo dormDB.DormRepoInterface) *Service {
	return &Service{client: client, dormRepo: dormRepo}
}



const j1j3PositionId = "5269"

func (s *Service) fetchAndFilter(positionId string, floorCodes []string, buildingCode string, seen map[int]bool, needFloorFilter bool, floor string) []DeviceItem {
	var matched []DeviceItem
	for _, fc := range floorCodes {
		resp, err := s.client.QueryLaundryDevices(positionId, 1, 200, fc)
		if err != nil || resp == nil || resp.Data == nil {
			continue
		}
		for _, item := range resp.Data.Items {
			if !domain.MatchDeviceBuilding(item.Name, buildingCode) {
				continue
			}
			if needFloorFilter {
				if itemFloor := domain.ExtractFloorFromName(item.Name); itemFloor != "" && itemFloor != floor {
					continue
				}
			}
			if seen[item.Id] {
				continue
			}
			seen[item.Id] = true
			matched = append(matched, DeviceItem{
				Id: item.Id, Name: item.Name, Imei: item.Imei,
				FloorCode: item.FloorCode, State: item.State,
				EnableReserve: item.EnableReserve, ReserveState: item.ReserveState,
				LastMaintenanceTime: item.LastMaintenanceTime,
				FinishTime:          item.FinishTime,
				DeviceId:            item.DeviceId,
			})
		}
	}
	return matched
}

// QueryByUser 根据用户绑定的宿舍查询洗衣机设备
func (s *Service) QueryByUser(ctx context.Context, userID int) (*DeviceResult, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "请先绑定宿舍信息")
	}

	positionId, mapErr := domain.GetMapVal(binding.Xiaoqu, binding.LdId+"/p")
	if mapErr != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, mapErr.Error(), mapErr)
	}
	buildingCode, mapErr := domain.GetMapVal(binding.Xiaoqu, binding.LdId)
	if mapErr != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, mapErr.Error(), mapErr)
	}

	floor := string(binding.RoomNo[0])
	fcs := domain.BuildFloorCodes(binding.LdId, floor)
	needFilter := binding.LdId == "05" || binding.LdId == "06"

	seen := make(map[int]bool)
	matched := s.fetchAndFilter(positionId, fcs, buildingCode, seen, needFilter, floor)

	if floor == "1" && (binding.LdId == "23" || binding.LdId == "24" || binding.LdId == "25") {
		matched = append(matched, s.fetchAndFilter(j1j3PositionId, fcs, buildingCode, seen, false, "")...)
	}

	if matched == nil {
		matched = []DeviceItem{}
	}

	voItems := make([]DeviceVO, len(matched))
	for i, item := range matched {
		voItems[i] = DeviceVO{Name: item.Name, State: item.State, FinishTime: item.FinishTime}
	}
	return &DeviceResult{Total: len(matched), Items: voItems}, nil
}

// QueryByFloor 按楼栋查询所有楼层设备（无需绑定）
func (s *Service) QueryByFloor(xiaoqu, ldId string) (map[string][]DeviceItem, error) {
	positionId, err := domain.GetMapVal(xiaoqu, ldId+"/p")
	if err != nil {
		return nil, err
	}
	buildingCode, err := domain.GetMapVal(xiaoqu, ldId)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.QueryLaundryDevices(positionId, 1, 200, "")
	if err != nil {
		return nil, fmt.Errorf("查询洗衣机失败: %w", err)
	}
	if resp == nil || resp.Data == nil {
		return map[string][]DeviceItem{}, nil
	}

	result := make(map[string][]DeviceItem)
	for _, item := range resp.Data.Items {
		if !domain.MatchDeviceBuilding(item.Name, buildingCode) {
			continue
		}
		floor := domain.ExtractFloorFromName(item.Name)
		di := DeviceItem{
			Id: item.Id, Name: item.Name, Imei: item.Imei,
			FloorCode: item.FloorCode, State: item.State,
			EnableReserve: item.EnableReserve, ReserveState: item.ReserveState,
			LastMaintenanceTime: item.LastMaintenanceTime,
			FinishTime:          item.FinishTime,
			DeviceId:            item.DeviceId,
		}
		result[floor] = append(result[floor], di)
	}
	return result, nil
}
