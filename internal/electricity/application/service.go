package application

import (
	"context"
	"fmt"

	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/gopool"
	dormDB "github.com/domye/campus/storage/database/dorm"
)

// Gateway 电费系统查询接口
type Gateway interface {
	ElectricityRequest(method, path string, body map[string]string, result any) error
}

// Service 电费服务
type Service struct {
	client   Gateway
	dormRepo dormDB.DormRepoInterface
}

// NewService 创建电费服务
func NewService(client Gateway, dormRepo dormDB.DormRepoInterface) *Service {
	return &Service{client: client, dormRepo: dormRepo}
}

func (s *Service) queryRemainAmp(xiaoqu, ldId, roomNo, etype string) (float64, *apperror.AppError) {
	result := &elecDomain.ElectricityBalanceResponse{}
	err := s.client.ElectricityRequest("POST", "/Charge/GetIMS_AHUTService", map[string]string{
		"xiaoqu": xiaoqu, "ld_Id": ldId, "Room_No": roomNo, "etype": etype,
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

// GetBalanceByUser 根据用户绑定的宿舍查询电费余额
// 空调余额和照明余额并发查询，总延迟降至单次查询的 max()。
func (s *Service) GetBalanceByUser(ctx context.Context, userID int) (*BalanceResult, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeNotBound, "请先绑定宿舍信息", err)
	}
	if len(binding.RoomNo) != 3 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "房间号必须为3位数字")
	}

	airCh := make(chan balanceQueryResult, 1)
	roomCh := make(chan balanceQueryResult, 1)

	gopool.Go(func() {
		airCh <- runBalanceQuery(func() (float64, *apperror.AppError) {
			return s.queryRemainAmp(binding.Xiaoqu, binding.LdId, binding.RoomNo, "K")
		})
	})
	gopool.Go(func() {
		roomCh <- runBalanceQuery(func() (float64, *apperror.AppError) {
			return s.queryRemainAmp(binding.Xiaoqu, binding.LdId, binding.RoomNo, "")
		})
	})

	air := <-airCh
	if air.err != nil {
		return nil, air.err
	}
	room := <-roomCh
	if room.err != nil {
		return nil, room.err
	}

	return &BalanceResult{AirRemainAmp: air.value, RoomRemainAmp: room.value}, nil
}
