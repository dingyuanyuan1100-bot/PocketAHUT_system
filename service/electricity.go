package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/domye/campus/model"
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
func (s ElectricityService) GetDormBuildingList(xiaoqu string) ([]types.DormBuildingItem, error) {
	result := &types.DormBuildingListResponse{}
	err := s.electricity_client.ElectricityRequest("POST", "/Charge/GetAHUTLDSelectService", map[string]string{"xiaoqu": xiaoqu}, result)
	if err != nil {
		return nil, fmt.Errorf("获取楼栋列表失败: %w", err)
	}

	if result.Code != 0 {
		return nil, errors.New(result.Msg)
	}

	return result.Data, nil
}

// queryRemainAmp 查询指定类型的剩余电量
func (s ElectricityService) queryRemainAmp(xiaoqu, ldId, roomNo, etype string) (float64, error) {
	result := &types.ElectricityBalanceResponse{}
	err := s.electricity_client.ElectricityRequest("POST", "/Charge/GetIMS_AHUTService", map[string]string{
		"xiaoqu":  xiaoqu,
		"ld_Id":   ldId,
		"Room_No": roomNo,
		"etype":   etype,
	}, result)
	if err != nil {
		return 0, err
	}

	if result.Code != 0 {
		return 0, errors.New(result.Msg)
	}

	if result.Data == nil {
		return 0, errors.New("无数据返回")
	}

	return result.Data.RemainAmp, nil
}

// GetElectricityBalanceByUser 根据用户绑定的宿舍查询电费余额
func (s ElectricityService) GetElectricityBalanceByUser(ctx context.Context, userID int) (*types.ElectricityBalanceResult, error) {
	binding, err := model.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("请先绑定宿舍信息")
	}

	if len(binding.RoomNo) != 3 {
		return nil, errors.New("房间号必须为3位数字")
	}

	airRemain, err := s.queryRemainAmp(binding.Xiaoqu, binding.LdId, binding.RoomNo, "K")
	if err != nil {
		return nil, fmt.Errorf("查询空调电量失败: %w", err)
	}

	roomRemain, err := s.queryRemainAmp(binding.Xiaoqu, binding.LdId, binding.RoomNo, "")
	if err != nil {
		return nil, fmt.Errorf("查询房间电量失败: %w", err)
	}

	return &types.ElectricityBalanceResult{
		AirRemainAmp:  airRemain,
		RoomRemainAmp: roomRemain,
	}, nil
}
