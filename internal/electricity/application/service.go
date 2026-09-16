package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/gopool"
	dormDB "github.com/domye/campus/storage/database/dorm"
)

// Gateway 电费系统查询接口
// 支持并发调用：各方法内部自带登录与重登。凭证为**用户维度**（各用户的智慧校园账号）。
type Gateway interface {
	ElectricityRequest(ctx context.Context, userID int, method, path string, body map[string]string, result any) error
	GetRoomChargeInfo(ctx context.Context, userID int, xiaoqu, ldID, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, error)
	CreateIMSOrder(ctx context.Context, userID int, amt float64, xiaoqu, roomID string) (string, error)
	GetWeChatPayURL(ctx context.Context, userID int, orderNo string) (string, error)
	GetChargeOrderStatus(ctx context.Context, userID int, orderNo string) (string, error)
	GetChargeOrderDetail(ctx context.Context, userID int, orderNo string) (*elecDomain.PayHistoryDetailData, error)
}

// Service 电费服务
type Service struct {
	client   Gateway
	dormRepo dormDB.DormRepoInterface
	// queryTimeout 并发查询等待上界；NewService 默认 balanceQueryTimeout，测试可注入缩短。
	queryTimeout time.Duration
}

// NewService 创建电费服务
func NewService(client Gateway, dormRepo dormDB.DormRepoInterface) *Service {
	return &Service{client: client, dormRepo: dormRepo, queryTimeout: balanceQueryTimeout}
}

func (s *Service) queryRemainAmp(ctx context.Context, userID int, xiaoqu, ldID, roomNo, etype string) (float64, *apperror.AppError) {
	result := &elecDomain.ElectricityBalanceResponse{}
	err := s.client.ElectricityRequest(ctx, userID, "POST", "/Charge/GetIMS_AHUTService", map[string]string{
		"xiaoqu": xiaoqu, "ld_Id": ldID, "Room_No": roomNo, "etype": etype,
	}, result)
	if err != nil {
		return 0, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询电量失败，请稍后重试", err)
	}
	if result.Code != 0 {
		return 0, apperror.NewAppError(apperror.ErrCodeUpstreamError, result.Msg)
	}
	if result.Data == nil {
		return 0, apperror.NewAppError(apperror.ErrCodeUpstreamError, "未查询到电量数据")
	}
	return result.Data.RemainAmp, nil
}

type balanceQueryResult struct {
	value float64
	err   *apperror.AppError
}

// balanceQueryTimeout 电费查询等待上界。
const balanceQueryTimeout = 15 * time.Second

// runBalanceQuery 执行一次电费查询并把 panic 转为业务错误，供并发协程安全调用。
func runBalanceQuery(query func() (float64, *apperror.AppError)) (result balanceQueryResult) {
	defer func() {
		if r := recover(); r != nil {
			result = balanceQueryResult{0, apperror.NewAppError(apperror.ErrCodeInternal, fmt.Sprintf("panic: %v", r))}
		}
	}()
	value, err := query()
	return balanceQueryResult{value, err}
}

// resolveDormBinding 读取并校验用户绑定的宿舍信息。
// 未命中与查询失败必须区分，否则 DB 故障会被误报为「请先绑定宿舍」。
func (s *Service) resolveDormBinding(ctx context.Context, userID int) (*dormDB.DormBinding, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if errors.Is(err, dbutil.ErrNotFound) {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "请先绑定宿舍信息")
	}
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "查询宿舍绑定失败", err)
	}
	if len(binding.RoomNo) != 3 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "房间号必须为3位数字")
	}
	return binding, nil
}

// GetBalanceByUser 根据用户绑定的宿舍查询电费余额
// 空调余额和照明余额并发查询，总延迟降至单次查询的 max()。
func (s *Service) GetBalanceByUser(ctx context.Context, userID int) (*BalanceResult, *apperror.AppError) {
	binding, appErr := s.resolveDormBinding(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}

	airCh, roomCh := s.dispatchBalanceQueries(ctx, userID, binding)

	air, room, appErr := awaitBalanceResults(airCh, roomCh, s.queryTimeout)
	if appErr != nil {
		return nil, appErr
	}
	if air.err != nil {
		return nil, air.err
	}
	if room.err != nil {
		return nil, room.err
	}

	return &BalanceResult{AirRemainAmp: air.value, RoomRemainAmp: room.value}, nil
}

// dispatchBalanceQueries 并发发起空调（K）与照明两路余额查询。
// 两路各自向缓冲为 1 的 channel 写结果，因此调用方超时后协程也不会阻塞。
func (s *Service) dispatchBalanceQueries(ctx context.Context, userID int, binding *dormDB.DormBinding) (<-chan balanceQueryResult, <-chan balanceQueryResult) {
	airCh := make(chan balanceQueryResult, 1)
	roomCh := make(chan balanceQueryResult, 1)

	gopool.Go(func() {
		airCh <- runBalanceQuery(func() (float64, *apperror.AppError) {
			return s.queryRemainAmp(ctx, userID, binding.Xiaoqu, binding.LdID, binding.RoomNo, "K")
		})
	})
	gopool.Go(func() {
		roomCh <- runBalanceQuery(func() (float64, *apperror.AppError) {
			return s.queryRemainAmp(ctx, userID, binding.Xiaoqu, binding.LdID, binding.RoomNo, "")
		})
	})
	return airCh, roomCh
}

// awaitBalanceResults 并行等待两路结果：任一先完成即先消费，
// 整体延迟取 max(air, room) 而非串行累加；超时返回 upstream 错误。
func awaitBalanceResults(airCh, roomCh <-chan balanceQueryResult, timeout time.Duration) (air, room balanceQueryResult, appErr *apperror.AppError) {
	var airDone, roomDone bool
	deadline := time.After(timeout)
	for !airDone || !roomDone {
		select {
		case air = <-airCh:
			airDone = true
		case room = <-roomCh:
			roomDone = true
		case <-deadline:
			// 超时：已完成的直接使用，未完成的返回超时错误。
			// 注意：超时后协程仍在 gopool 运行，但 channel 缓冲为 1，发送不会阻塞，无泄漏。
			return air, room, apperror.NewAppError(apperror.ErrCodeUpstreamError, "查询电费余额超时，请稍后重试")
		}
	}
	return air, room, nil
}

// maxChargeAmount 单笔充值金额上限（元），防御性约束，平台页面允许自定义金额。
const maxChargeAmount = 500.0

// mapChargeType 将业务充值类型映射为平台 etype 参数。
func mapChargeType(chargeType string) (string, bool) {
	switch chargeType {
	case elecDomain.ChargeTypeRoom, "":
		return "", true
	case elecDomain.ChargeTypeAir:
		return "K", true
	default:
		return "", false
	}
}

// queryRoomInfo 查询房间充值信息（含 room_id），房间无效时返回业务错误。
func (s *Service) queryRoomInfo(ctx context.Context, userID int, xiaoqu, ldID, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, *apperror.AppError) {
	info, err := s.client.GetRoomChargeInfo(ctx, userID, xiaoqu, ldID, roomNo, etype)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询房间信息失败", err)
	}
	if info == nil || info.RoomID == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "未查询到房间信息")
	}
	return info, nil
}

// CreateChargeOrder 创建电费充值订单并获取微信支付链接。
// 流程：宿舍绑定 → 查房间 room_id（校验房间有效）→ 建单 → 微信 Native 支付链接。
// 支持并发调用：客户端内部统一登录与重登。
func (s *Service) CreateChargeOrder(ctx context.Context, userID int, amt float64, chargeType string) (*elecDomain.CreateChargeOrderResult, *apperror.AppError) {
	if amt <= 0 || amt > maxChargeAmount {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "充值金额需大于0且不超过500元")
	}
	// 金额最多两位小数：乘以 100 后应接近整数（容忍浮点表示误差，避免直接取整比较的精度陷阱）
	if math.Abs(amt*100-math.Round(amt*100)) > 1e-6 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "充值金额最多两位小数")
	}
	etype, ok := mapChargeType(chargeType)
	if !ok {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "充值类型仅支持 room 或 air")
	}

	binding, appErr := s.resolveDormBinding(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}

	roomInfo, appErr := s.queryRoomInfo(ctx, userID, binding.Xiaoqu, binding.LdID, binding.RoomNo, etype)
	if appErr != nil {
		return nil, appErr
	}

	orderNo, err := s.client.CreateIMSOrder(ctx, userID, amt, binding.Xiaoqu, roomInfo.RoomID)
	if err != nil {
		return nil, apperror.WrapUpstreamOutcome("创建订单失败", err)
	}

	// From this point the upstream order is confirmed and its reconciliation
	// handle is known. Do not discard it if the secondary pay-URL lookup fails.
	partial := &elecDomain.CreateChargeOrderResult{OrderNo: orderNo, Amount: amt}
	payURL, err := s.client.GetWeChatPayURL(ctx, userID, orderNo)
	if err != nil {
		return partial, apperror.WrapAppError(
			apperror.ErrCodeUpstreamPartialResult,
			"订单已创建，但支付链接获取失败；请保留订单号并查询订单状态，勿重新创建订单",
			err,
		)
	}
	partial.WeChatPayURL = payURL
	return partial, nil
}

// GetChargeOrderStatus 查询充值订单支付状态。
// 支持并发调用：客户端内部统一登录与重登。
func (s *Service) GetChargeOrderStatus(ctx context.Context, userID int, orderNo string) (*elecDomain.ChargeOrderStatus, *apperror.AppError) {
	if orderNo == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "订单号不能为空")
	}
	state, err := s.client.GetChargeOrderStatus(ctx, userID, orderNo)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询订单状态失败", err)
	}
	return &elecDomain.ChargeOrderStatus{OrderNo: orderNo, TradeState: state, Paid: state == "S"}, nil
}

// GetChargeOrderDetail 查询充值订单支付明细。
// 支持并发调用：客户端内部统一登录与重登。
func (s *Service) GetChargeOrderDetail(ctx context.Context, userID int, orderNo string) (*elecDomain.ChargeOrderDetail, *apperror.AppError) {
	if orderNo == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "订单号不能为空")
	}
	detail, err := s.client.GetChargeOrderDetail(ctx, userID, orderNo)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询支付明细失败", err)
	}
	return &elecDomain.ChargeOrderDetail{
		TranNo:     detail.TranNo,
		PayWayName: detail.PayWayName,
		SpecName:   detail.SpecName,
		TranAmt:    detail.TranAmt,
		TranDate:   detail.TranDate,
		TranTitle:  detail.TranTitle,
		Paid:       detail.TranNo != "",
	}, nil
}
