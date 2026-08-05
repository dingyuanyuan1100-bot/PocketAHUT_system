package application

import (
	"context"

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

// fetchFloorVOs 按 floorCodes 逐组查询，过滤入住栋+楼层，直接输出 VO。
func (s *Service) fetchFloorVOs(positionId, buildingCode string, floorCodes []string, needFloor bool, floor string, seen map[int]bool) []DeviceVO {
	var items []DeviceVO
	for _, fc := range floorCodes {
		resp, err := s.client.QueryLaundryDevices(positionId, 1, 200, fc)
		if err != nil || resp == nil || resp.Data == nil {
			continue
		}
		for _, dev := range resp.Data.Items {
			if !domain.MatchDeviceBuilding(dev.Name, buildingCode) {
				continue
			}
			if needFloor {
				if f := domain.ExtractFloorFromName(dev.Name); f != "" && f != floor {
					continue
				}
			}
			if seen[dev.Id] {
				continue
			}
			seen[dev.Id] = true
			items = append(items, DeviceVO{Name: dev.Name, State: dev.State, FinishTime: dev.FinishTime})
		}
	}
	return items
}

// QueryByUser 根据用户绑定的宿舍查询洗衣机设备
func (s *Service) QueryByUser(ctx context.Context, userID int) (*DeviceResult, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "请先绑定宿舍信息")
	}
	if len(binding.RoomNo) != 3 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "房间号必须为3位数字")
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
	items := s.fetchFloorVOs(positionId, buildingCode, fcs, needFilter, floor, seen)

	if floor == "1" && (binding.LdId == "23" || binding.LdId == "24" || binding.LdId == "25") {
		items = append(items, s.fetchFloorVOs(j1j3PositionId, buildingCode, fcs, false, "", seen)...)
	}

	if items == nil {
		items = []DeviceVO{}
	}
	return &DeviceResult{Total: len(items), Items: items}, nil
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
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询洗衣机失败", err)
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
		result[floor] = append(result[floor], item)
	}
	return result, nil
}
