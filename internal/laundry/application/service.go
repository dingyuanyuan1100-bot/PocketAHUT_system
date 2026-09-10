package application

import (
	"context"

	"github.com/domye/campus/internal/laundry/domain"
	"github.com/domye/campus/pkg/apperror"
	dormDB "github.com/domye/campus/storage/database/dorm"
)

// Gateway 海尔洗衣机查询接口
// 并发语义：实现须支持并发调用
type Gateway interface {
	QueryLaundryDevices(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error)
}

// QiekjGateway qiekj 洗衣机查询接口
// 并发语义：实现须支持并发调用
type QiekjGateway interface {
	QueryMachines(ctx context.Context, shopId string, page, pageSize int) (*domain.QiekjMachineQueryResponse, error)
}

// Service 洗衣机服务
// 并发语义：QueryByUser/QueryByFloor 无共享状态，支持并发调用
type Service struct {
	client   Gateway
	qiekj    QiekjGateway
	dormRepo dormDB.DormRepoInterface
}

// NewService 创建洗衣机服务
func NewService(client Gateway, qiekj QiekjGateway, dormRepo dormDB.DormRepoInterface) *Service {
	return &Service{client: client, qiekj: qiekj, dormRepo: dormRepo}
}

const j1j3PositionId = "5269"

// fetchFloorVOs 按 floorCodes 逐组查询，过滤入住栋+楼层，直接输出 VO。
// 并发语义：调用方需串行持有 seen map（非并发安全），且须保证调用顺序决定去重结果。
func (s *Service) fetchFloorVOs(ctx context.Context, positionId, buildingCode string, floorCodes []string, needFloor bool, floor string, seen map[string]bool) []DeviceVO {
	var items []DeviceVO
	for _, fc := range floorCodes {
		resp, err := s.client.QueryLaundryDevices(ctx, positionId, 1, 200, fc)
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
			if seen[dev.Name] {
				continue
			}
			seen[dev.Name] = true
			items = append(items, DeviceVO{Name: dev.Name, State: dev.State, FinishTime: dev.FinishTime})
		}
	}
	return items
}

// fetchQiekjVOs 从 qiekj 覆盖片区查询设备，过滤本栋+本楼层，与海尔结果按设备名去重合并。
// 并发语义：调用方需串行持有 seen map（非并发安全）。
func (s *Service) fetchQiekjVOs(ctx context.Context, xiaoqu, ldId, floor string, seen map[string]bool) []DeviceVO {
	if s.qiekj == nil {
		return nil
	}
	var items []DeviceVO
	for _, shopId := range domain.QiekjShopIDs(xiaoqu, ldId) {
		resp, err := s.qiekj.QueryMachines(ctx, shopId, 1, 200)
		if err != nil || resp == nil || resp.Data == nil {
			continue
		}
		for _, m := range resp.Data.Items {
			if !domain.MatchQiekjBuilding(m.Name, xiaoqu, ldId) {
				continue
			}
			if f := domain.ExtractQiekjFloor(m.Name); f != "" && f != floor {
				continue
			}
			if seen[m.Name] {
				continue
			}
			seen[m.Name] = true
			items = append(items, DeviceVO{Name: m.Name, State: domain.QiekjStatusToState(m.Status)})
		}
	}
	return items
}

// QueryByUser 根据用户绑定的宿舍查询洗衣机设备（海尔 + qiekj 双数据源合并）。
// 并发语义：无共享状态（每次创建局部 seen map），支持并发调用。
func (s *Service) QueryByUser(ctx context.Context, userID int) (*DeviceResult, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "请先绑定宿舍信息")
	}
	if len(binding.RoomNo) != 3 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "房间号必须为3位数字")
	}

	xiaoqu := binding.Xiaoqu
	ldId := binding.LdId
	floor := string(binding.RoomNo[0])
	qiekjShops := domain.QiekjShopIDs(xiaoqu, ldId)

	// 海尔平台无此楼栋（如山上6/7号楼）时，若 qiekj 可覆盖则跳过海尔，否则报错
	positionId, err := domain.GetMapVal(xiaoqu, ldId+"/p")
	if err != nil && len(qiekjShops) == 0 {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "洗衣机服务暂不可用", err)
	}
	buildingCode, err := domain.GetMapVal(xiaoqu, ldId)
	if err != nil && len(qiekjShops) == 0 {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "洗衣机服务暂不可用", err)
	}

	seen := make(map[string]bool)
	var items []DeviceVO
	if positionId != "" {
		fcs := domain.BuildFloorCodes(ldId, floor)
		needFilter := ldId == "05" || ldId == "06"
		items = s.fetchFloorVOs(ctx, positionId, buildingCode, fcs, needFilter, floor, seen)
		if floor == "1" && (ldId == "23" || ldId == "24" || ldId == "25") {
			items = append(items, s.fetchFloorVOs(ctx, j1j3PositionId, buildingCode, fcs, false, "", seen)...)
		}
	}
	items = append(items, s.fetchQiekjVOs(ctx, xiaoqu, ldId, floor, seen)...)

	if items == nil {
		items = []DeviceVO{}
	}
	return &DeviceResult{Total: len(items), Items: items}, nil
}

// QueryByFloor 按楼栋查询所有楼层设备（无需绑定）。
// 并发语义：无共享状态，支持并发调用。
func (s *Service) QueryByFloor(ctx context.Context, xiaoqu, ldId string) (map[string][]DeviceItem, error) {
	positionId, err := domain.GetMapVal(xiaoqu, ldId+"/p")
	if err != nil {
		return nil, err
	}
	buildingCode, err := domain.GetMapVal(xiaoqu, ldId)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.QueryLaundryDevices(ctx, positionId, 1, 200, "")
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
