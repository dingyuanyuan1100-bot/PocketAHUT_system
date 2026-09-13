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
	QueryLaundryDevices(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error)
}

// QiekjGateway qiekj 洗衣机查询接口
// 并发语义：实现须支持并发调用
type QiekjGateway interface {
	QueryMachines(ctx context.Context, shopID string, page, pageSize int) (*domain.QiekjMachineQueryResponse, error)
}

// Service 洗衣机服务
// 并发语义：QueryByUser 无共享状态，支持并发调用
type Service struct {
	client   Gateway
	qiekj    QiekjGateway
	dormRepo dormDB.DormRepoInterface
}

// NewService 创建洗衣机服务
func NewService(client Gateway, qiekj QiekjGateway, dormRepo dormDB.DormRepoInterface) *Service {
	return &Service{client: client, qiekj: qiekj, dormRepo: dormRepo}
}

const j1j3PositionID = "5269"

// fetchFloorVOs 按 floorCodes 逐组查询，过滤入住栋+楼层，直接输出 VO。
// 并发语义：调用方需串行持有 seen map（非并发安全），且须保证调用顺序决定去重结果。
func (s *Service) fetchFloorVOs(ctx context.Context, positionID, buildingCode string, floorCodes []string, needFloor bool, floor string, seen map[string]bool) []DeviceVO {
	var items []DeviceVO
	for _, fc := range floorCodes {
		resp, err := s.client.QueryLaundryDevices(ctx, positionID, 1, 200, fc)
		if err != nil || resp == nil || resp.Data == nil {
			continue
		}
		for _, dev := range resp.Data.Items {
			if !isTargetLaundryDevice(dev.Name, buildingCode, needFloor, floor) {
				continue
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

// isTargetLaundryDevice 判断海尔设备是否属于目标楼栋；needFloor 时还需楼层匹配
// （设备名无明确楼层时不参与过滤，与调用方语义一致）。
func isTargetLaundryDevice(name, buildingCode string, needFloor bool, floor string) bool {
	if !domain.MatchDeviceBuilding(name, buildingCode) {
		return false
	}
	if !needFloor {
		return true
	}
	f := domain.ExtractFloorFromName(name)
	return f == "" || f == floor
}

// fetchQiekjVOs 从 qiekj 覆盖片区查询设备，过滤本栋+本楼层，与海尔结果按设备名去重合并。
// 并发语义：调用方需串行持有 seen map（非并发安全）。
func (s *Service) fetchQiekjVOs(ctx context.Context, xiaoqu, ldID, floor string, seen map[string]bool) []DeviceVO {
	if s.qiekj == nil {
		return nil
	}
	var items []DeviceVO
	for _, shopID := range domain.QiekjShopIDs(xiaoqu, ldID) {
		resp, err := s.qiekj.QueryMachines(ctx, shopID, 1, 200)
		if err != nil || resp == nil || resp.Data == nil {
			continue
		}
		for _, m := range resp.Data.Items {
			if !isTargetQiekjDevice(m.Name, xiaoqu, ldID, floor) {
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

// isTargetQiekjDevice 判断 qiekj 设备是否属于本栋；楼层标识明确时还需匹配。
func isTargetQiekjDevice(name, xiaoqu, ldID, floor string) bool {
	if !domain.MatchQiekjBuilding(name, xiaoqu, ldID) {
		return false
	}
	f := domain.ExtractQiekjFloor(name)
	return f == "" || f == floor
}

// QueryByUser 根据用户绑定的宿舍查询洗衣机设备（海尔 + qiekj 双数据源合并）。
// 并发语义：无共享状态（每次创建局部 seen map），支持并发调用。
func (s *Service) QueryByUser(ctx context.Context, userID int) (*DeviceResult, *apperror.AppError) {
	binding, appErr := s.resolveBinding(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}

	xiaoqu, ldID := binding.Xiaoqu, binding.LdID
	floor := string(binding.RoomNo[0])
	qiekjShops := domain.QiekjShopIDs(xiaoqu, ldID)

	// 海尔平台无此楼栋（如山上6/7号楼）时，若 qiekj 可覆盖则跳过海尔，否则报错
	positionID, err := domain.GetMapVal(xiaoqu, ldID+"/p")
	if err != nil && len(qiekjShops) == 0 {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "洗衣机服务暂不可用", err)
	}
	buildingCode, err := domain.GetMapVal(xiaoqu, ldID)
	if err != nil && len(qiekjShops) == 0 {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "洗衣机服务暂不可用", err)
	}

	seen := make(map[string]bool)
	items := s.collectHaierDevices(ctx, ldID, floor, positionID, buildingCode, seen)
	items = append(items, s.fetchQiekjVOs(ctx, xiaoqu, ldID, floor, seen)...)

	if items == nil {
		items = []DeviceVO{}
	}
	return &DeviceResult{Total: len(items), Items: items}, nil
}

// resolveBinding 读取并校验用户绑定的宿舍信息。
func (s *Service) resolveBinding(ctx context.Context, userID int) (*dormDB.DormBinding, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "请先绑定宿舍信息")
	}
	if len(binding.RoomNo) != 3 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "房间号必须为3位数字")
	}
	return binding, nil
}

// collectHaierDevices 查询海尔平台设备。positionID 为空表示该楼栋不在海尔平台，直接返回 nil。
func (s *Service) collectHaierDevices(ctx context.Context, ldID, floor, positionID, buildingCode string, seen map[string]bool) []DeviceVO {
	if positionID == "" {
		return nil
	}
	fcs := domain.BuildFloorCodes(ldID, floor)
	needFilter := ldID == "05" || ldID == "06"
	items := s.fetchFloorVOs(ctx, positionID, buildingCode, fcs, needFilter, floor, seen)

	// J1/J3 的 1 层设备挂在共享 positionID 下，需补充查询
	if isSharedPositionFloor(ldID, floor) {
		items = append(items, s.fetchFloorVOs(ctx, j1j3PositionID, buildingCode, fcs, false, "", seen)...)
	}
	return items
}

// isSharedPositionFloor 判断是否属于共享 positionID 的楼栋首层（J1/J3）。
func isSharedPositionFloor(ldID, floor string) bool {
	if floor != "1" {
		return false
	}
	return ldID == "23" || ldID == "24" || ldID == "25"
}
