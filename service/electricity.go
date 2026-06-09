package service

import (
	"errors"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/types"
)

// ElectricityLogin 电费系统登录（使用公共账号）
func ElectricityLogin() (*types.ElectricityLoginResult, error) {
	// 检查是否配置了公共账号
	if common.ElectricityUsername == "" || common.ElectricityPassword == "" {
		return nil, errors.New("电费系统公共账号未配置")
	}

	// 调用登录接口
	result, err := client.ElectricityLogin(common.ElectricityUsername, common.ElectricityPassword)
	if err != nil {
		return nil, err
	}

	// 登录成功，保存凭证到 Redis
	if result.Success {
		if err := common.SetElectricityCredential(result.Cookies); err != nil {
			return nil, errors.New("保存登录凭证失败")
		}
	}

	return result, nil
}

// queryRemainAmp 查询指定类型的剩余电量
func queryRemainAmp(req *types.ElectricityBalanceRequest, etype string) (float64, error) {
	body := map[string]string{
		"xiaoqu":   req.Xiaoqu,
		"ld_Name":  req.LdName,
		"ld_Id":    req.LdId,
		"Room_No":  req.RoomNo,
		"etype":    etype,
	}

	result := &types.ElectricityBalanceResponse{}
	err := client.ElectricityRequestWithRetry("POST", "/Charge/GetIMS_AHUTService", nil, body, result)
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

// GetElectricityBalance 查询电费余额（空调+房间）
func GetElectricityBalance(req *types.ElectricityBalanceRequest) (*types.ElectricityBalanceResult, error) {
	// 验证房间号（必须3位数字）
	if len(req.RoomNo) != 3 {
		return nil, errors.New("房间号必须为3位数字")
	}

	// 查询空调剩余电量（etype=K）
	airRemain, err := queryRemainAmp(req, "K")
	if err != nil {
		return nil, errors.New("查询空调电量失败: " + err.Error())
	}

	// 查询房间剩余电量（etype=空）
	roomRemain, err := queryRemainAmp(req, "")
	if err != nil {
		return nil, errors.New("查询房间电量失败: " + err.Error())
	}

	return &types.ElectricityBalanceResult{
		AirRemainAmp:  airRemain,
		RoomRemainAmp: roomRemain,
	}, nil
}