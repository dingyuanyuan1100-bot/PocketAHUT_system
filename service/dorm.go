package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/dao"
	"github.com/domye/campus/model"
)

// BindDorm 绑定晚寝系统
func BindDorm(userID, username, password string) (*model.DormBindResponse, error) {
	loginResp, err := client.DormLogin(username, password)
	if err != nil {
		return nil, err
	}

	sysUser := &model.SysUser{
		UserID:   userID,
		SysCode:  common.DormSysCode,
		Username: username,
		Password: password,
	}
	if existing, _ := dao.GetSysUserByUserID(userID, common.DormSysCode); existing != nil {
		existing.Username = username
		existing.Password = password
		if err := dao.UpdateSysUser(existing); err != nil {
			return nil, fmt.Errorf("更新密码失败: %w", err)
		}
	} else {
		if err := dao.CreateSysUser(sysUser); err != nil {
			return nil, fmt.Errorf("保存密码失败: %w", err)
		}
	}

	return &model.DormBindResponse{
		SysCode:  common.DormSysCode,
		Username: loginResp.Username,
		NickName: loginResp.NickName,
		BindTime: int64(loginResp.ExpiresIn),
	}, nil
}

// GetDormTaskInfo 获取宿舍任务信息
func GetDormTaskInfo(userID, signDate string) (*model.DormTaskResponse, error) {
	var result model.DormTaskResponse
	err := client.DormRequest(userID, "GET", "/api/flySource-yxgl/dormSignTask/getTaskByIdForApp", map[string]string{
		"taskId":   common.DormTaskID,
		"signDate": signDate,
	}, nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// DoDormSign 执行签到
func DoDormSign(userID, signDate string) (*model.DormSignResponse, error) {
	// 1. 获取系统用户信息（晚寝系统）
	sysUser, err := dao.GetSysUserByUserID(userID, common.DormSysCode)
	if err != nil {
		return nil, fmt.Errorf("未绑定晚寝系统: %w", err)
	}

	// 2. 获取任务信息
	taskInfo, err := GetDormTaskInfo(userID, signDate)
	if err != nil {
		return nil, fmt.Errorf("获取任务信息失败: %w", err)
	}

	// 3. 获取微信签名配置
	_, err = client.GetDormWechatConfig(userID, sysUser.Username)
	if err != nil {
		return nil, fmt.Errorf("获取微信签名配置失败: %w", err)
	}

	// 4. 构造签到数据
	roomID := taskInfo.Data.DormitoryRegisterVO.RoomID
	latitude := taskInfo.Data.DormitoryRegisterVO.LocationLat
	longitude := taskInfo.Data.DormitoryRegisterVO.LocationLng

	// stuTaskId = MD5(JSON.stringify({latitude, longitude, locationAccuracy, signDate, taskId, fileId: ""}))
	locationAccuracy := "194.7"
	stuTaskIdData := map[string]any{
		"latitude":         latitude,
		"longitude":        longitude,
		"locationAccuracy": locationAccuracy,
		"signDate":         signDate,
		"taskId":           common.DormTaskID,
		"fileId":           "",
	}
	stuTaskIdJSON, _ := json.Marshal(stuTaskIdData)
	stuTaskID := common.MD5Hash(string(stuTaskIdJSON))

	// signCode = MD5(当前时间戳字符串)
	timestamp := time.Now().UnixMilli()
	signCode := common.MD5Hash(fmt.Sprintf("%d", timestamp))

	signData := map[string]any{
		"signType":         0,
		"taskId":           common.DormTaskID,
		"signLat":          latitude,
		"signLng":          longitude,
		"locationAccuracy": locationAccuracy,
		"stuTaskId":        stuTaskID,
		"scanCode":         "",
		"scanType":         "",
		"roomId":           roomID,
		"signKey":          roomID,
		"signCode":         signCode,
	}

	// 5. 执行签到
	result, err := client.DoDormSign(userID, signData)
	if err != nil {
		return nil, fmt.Errorf("签到失败: %w", err)
	}

	// 6. 发送API日志
	_ = client.SendDormApiLog(userID)

	return result, nil
}
