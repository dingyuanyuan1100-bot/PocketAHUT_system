package service

import (
	"context"

	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/domye/campus/types"
)

// ElectricityGateway 电费系统查询接口
type ElectricityGateway interface {
	ElectricityRequest(method, path string, body map[string]string, result any) error
}

// ElectricityService 电费服务
type ElectricityService struct {
	electricity_client ElectricityGateway
}

// NewElectricityService 新建电费服务
func NewElectricityService(electricity_client ElectricityGateway) ElectricityService {
	return ElectricityService{electricity_client: electricity_client}
}

// GetDormBuildingList 获取楼栋列表
func (s ElectricityService) GetDormBuildingList(xiaoqu string) ([]types.DormBuildingItem, *types.AppError) {
	result := &types.DormBuildingListResponse{}
	err := s.electricity_client.ElectricityRequest("POST", "/Charge/GetAHUTLDSelectService", map[string]string{"xiaoqu": xiaoqu}, result)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeUpstreamError, "获取楼栋列表失败，请稍后重试", err)
	}
	if result.Code != 0 {
		return nil, types.NewAppError(types.ErrCodeUpstreamError, result.Msg)
	}
	return result.Data, nil
}

// queryRemainAmp 查询指定类型的剩余电量
func (s ElectricityService) queryRemainAmp(xiaoqu, ldId, roomNo, etype string) (float64, *types.AppError) {
	result := &types.ElectricityBalanceResponse{}
	err := s.electricity_client.ElectricityRequest("POST", "/Charge/GetIMS_AHUTService", map[string]string{
		"xiaoqu":  xiaoqu,
		"ld_Id":   ldId,
		"Room_No": roomNo,
		"etype":   etype,
	}, result)
	if err != nil {
		return 0, types.WrapAppError(types.ErrCodeUpstreamError, "查询电量失败，请稍后重试", err)
	}
	if result.Code != 0 {
		return 0, types.NewAppError(types.ErrCodeUpstreamError, result.Msg)
	}
	if result.Data == nil {
		return 0, types.NewAppError(types.ErrCodeUpstreamError, "未查询到电量数据")
	}
	return result.Data.RemainAmp, nil
}

// GetElectricityBalanceByUser 根据用户绑定的宿舍查询电费余额
func (s ElectricityService) GetElectricityBalanceByUser(ctx context.Context, userID int) (*types.ElectricityBalanceResult, *types.AppError) {
	binding, err := dormDB.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeNotBound, "请先绑定宿舍信息", err)
	}
	if len(binding.RoomNo) != 3 {
		return nil, types.NewAppError(types.ErrCodeInvalidParam, "房间号必须为3位数字")
	}

	airRemain, appErr := s.queryRemainAmp(binding.Xiaoqu, binding.LdId, binding.RoomNo, "K")
	if appErr != nil {
		return nil, appErr
	}

	var roomRemain float64
	roomRemain, appErr = s.queryRemainAmp(binding.Xiaoqu, binding.LdId, binding.RoomNo, "")
	if appErr != nil {
		return nil, appErr
	}

	return &types.ElectricityBalanceResult{
		AirRemainAmp:  airRemain,
		RoomRemainAmp: roomRemain,
	}, nil
}
