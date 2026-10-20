package application

import (
	"context"
	"strconv"
	"strings"

	"github.com/domye/campus/internal/laundry/domain"
	"github.com/domye/campus/internal/shared/dormbinding"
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
	QueryMachines(ctx context.Context, shopID string, goodsPage, pageSize int) (*domain.QiekjMachineQueryResponse, error)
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

// deviceCollector 累积设备查询的跨数据源去重状态与子查询成败，
// 供调用方判定「全部失败 → 整体报错」还是「部分失败 → 返回已得数据并标记不完整」。
//
// 并发语义：非并发安全，调用方需串行持有整个收集过程。
type deviceCollector struct {
	seen      map[string]bool
	attempted int
	failed    int
	firstErr  error
}

func newDeviceCollector() *deviceCollector {
	return &deviceCollector{seen: make(map[string]bool)}
}

// record 记录一次子查询的结果。仅传输/服务错误计为失败；
// 上游返回空数据（无错误）属「该楼层没有设备」，不算失败。
func (c *deviceCollector) record(err error) {
	c.attempted++
	if err == nil {
		return
	}
	c.failed++
	if c.firstErr == nil {
		c.firstErr = err
	}
}

// add 首次见到该设备名时返回 true，用于跨数据源去重。
func (c *deviceCollector) add(name string) bool {
	if c.seen[name] {
		return false
	}
	c.seen[name] = true
	return true
}

// allFailed 表示已发起的子查询无一成功；未发起任何查询时为 false。
func (c *deviceCollector) allFailed() bool {
	return c.attempted > 0 && c.failed == c.attempted
}

// fetchFloorVOs 按 floorCodes 逐组查询，过滤入住栋+楼层，直接输出 VO。
// 并发语义：调用方需串行持有 collector，且须保证调用顺序决定去重结果。
func (s *Service) fetchFloorVOs(ctx context.Context, positionID, buildingCode string, floorCodes []string, needFloor bool, floor string, col *deviceCollector) []DeviceVO {
	var items []DeviceVO
	for _, fc := range floorCodes {
		resp, err := s.client.QueryLaundryDevices(ctx, positionID, 1, 200, fc)
		col.record(err)
		if err != nil || resp == nil || resp.Data == nil {
			continue
		}
		for _, dev := range resp.Data.Items {
			if !isTargetLaundryDevice(dev.Name, buildingCode, needFloor, floor) || !col.add(dev.Name) {
				continue
			}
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
// 并发语义：调用方需串行持有 collector。
func (s *Service) fetchQiekjVOs(ctx context.Context, xiaoqu, ldID, floor string, col *deviceCollector) []DeviceVO {
	if s.qiekj == nil {
		return nil
	}
	var items []DeviceVO
	for _, shopID := range domain.QiekjShopIDs(xiaoqu, ldID) {
		resp, err := s.qiekj.QueryMachines(ctx, shopID, 1, domain.QiekjMachinePageSize)
		col.record(err)
		if err != nil || resp == nil || resp.Data == nil {
			continue
		}
		for _, m := range resp.Data.Items {
			if !isTargetQiekjDevice(m.GoodsName, xiaoqu, ldID, floor) || !col.add(m.GoodsName) {
				continue
			}
			items = append(items, DeviceVO{Name: m.GoodsName, State: domain.QiekjWorkStatusToState(m.DeviceWorkStatus)})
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
// floor 为空时查询绑定宿舍所在楼层；非空时按指定楼层查询（上下楼层切换）。
// 并发语义：无共享状态（每次创建局部 seen map），支持并发调用。
func (s *Service) QueryByUser(ctx context.Context, userID int, floor string) (*DeviceResult, *apperror.AppError) {
	binding, appErr := s.resolveBinding(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}

	floor, appErr = resolveFloor(floor, string(binding.RoomNo[0]))
	if appErr != nil {
		return nil, appErr
	}

	xiaoqu, ldID := binding.Xiaoqu, binding.LdID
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

	collector := newDeviceCollector()
	items := s.collectHaierDevices(ctx, ldID, floor, positionID, buildingCode, collector)
	items = append(items, s.fetchQiekjVOs(ctx, xiaoqu, ldID, floor, collector)...)

	// 所有子查询都失败：上游整体不可用，不能渲染成「本楼层没有洗衣机」。
	if collector.allFailed() {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "洗衣机服务暂不可用", collector.firstErr)
	}

	if items == nil {
		items = []DeviceVO{}
	}
	result := &DeviceResult{Floor: floor, Total: len(items), Items: items}

	// 部分楼层/片区失败：返回已得数据，同时标记结果可能不完整。
	if collector.failed > 0 {
		return result, apperror.WrapAppError(apperror.ErrCodeUpstreamPartialResult,
			"部分洗衣机数据获取失败，结果可能不完整", collector.firstErr)
	}
	return result, nil
}

// maxQueryFloor 可切换楼层的上界：宿舍楼实际为 1-6 层，用上界拦住无意义查询。
const maxQueryFloor = 6

// resolveFloor 决定本次查询的楼层：未指定时用绑定宿舍楼层，指定时规范化并校验范围。
func resolveFloor(raw, boundFloor string) (string, *apperror.AppError) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return boundFloor, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxQueryFloor {
		return "", apperror.NewAppError(apperror.ErrCodeInvalidParam, "楼层参数无效")
	}
	return strconv.Itoa(n), nil
}

// resolveBinding 读取并校验用户绑定的宿舍信息。
// 未命中与查询失败必须区分，否则 DB 故障会被误报为「请先绑定宿舍」。
func (s *Service) resolveBinding(ctx context.Context, userID int) (*dormDB.DormBinding, *apperror.AppError) {
	return dormbinding.Resolve(ctx, s.dormRepo, userID)
}

// collectHaierDevices 查询海尔平台设备。positionID 为空表示该楼栋不在海尔平台，直接返回 nil。
func (s *Service) collectHaierDevices(ctx context.Context, ldID, floor, positionID, buildingCode string, col *deviceCollector) []DeviceVO {
	if positionID == "" {
		return nil
	}
	fcs := domain.BuildFloorCodes(ldID, floor)
	needFilter := ldID == "05" || ldID == "06"
	items := s.fetchFloorVOs(ctx, positionID, buildingCode, fcs, needFilter, floor, col)

	// J1/J3 的 1 层设备挂在共享 positionID 下，需补充查询
	if isSharedPositionFloor(ldID, floor) {
		items = append(items, s.fetchFloorVOs(ctx, j1j3PositionID, buildingCode, fcs, false, "", col)...)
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
