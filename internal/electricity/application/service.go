package application

import (
	"context"

	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/domye/campus/pkg/apperror"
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

// GetDormBuildingList 获取楼栋列表
func (s *Service) GetDormBuildingList(xiaoqu string) ([]BuildingItem, *apperror.AppError) {
	result := &struct {
		Code int            `json:"Code"`
		Msg  string         `json:"Msg"`
		Data []BuildingItem `json:"Data"`
	}{}
	err := s.client.ElectricityRequest("POST", "/Charge/GetAHUTLDSelectService", map[string]string{"xiaoqu": xiaoqu}, result)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取楼栋列表失败，请稍后重试", err)
	}
	if result.Code != 0 {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, result.Msg)
	}
	return result.Data, nil
}

func (s *Service) queryRemainAmp(xiaoqu, ldId, roomNo, etype string) (float64, *apperror.AppError) {
	result := &struct {
		Code int    `json:"Code"`
		Msg  string `json:"Msg"`
		Data *struct {
			RemainAmp float64 `json:"RemainAmp"`
		} `json:"Data"`
	}{}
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

// GetBalanceByUser 根据用户绑定的宿舍查询电费余额
func (s *Service) GetBalanceByUser(ctx context.Context, userID int) (*BalanceResult, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeNotBound, "请先绑定宿舍信息", err)
	}
	if len(binding.RoomNo) != 3 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "房间号必须为3位数字")
	}

	airRemain, appErr := s.queryRemainAmp(binding.Xiaoqu, binding.LdId, binding.RoomNo, "K")
	if appErr != nil {
		return nil, appErr
	}

	roomRemain, appErr := s.queryRemainAmp(binding.Xiaoqu, binding.LdId, binding.RoomNo, "")
	if appErr != nil {
		return nil, appErr
	}

	return &BalanceResult{AirRemainAmp: airRemain, RoomRemainAmp: roomRemain}, nil
}
