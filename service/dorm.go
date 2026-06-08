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

// generateStuTaskId 生成学生任务ID（与 TS 保持一致：字符串直接拼接，accuracy 固定为 194.7）
func generateStuTaskId(lat, lng, date, taskId string) string {
	type StuTask struct {
		Latitude         string `json:"latitude"`
		Longitude        string `json:"longitude"`
		LocationAccuracy string `json:"locationAccuracy"`
		SignDate         string `json:"signDate"`
		TaskId           string `json:"taskId"`
		FileId           string `json:"fileId"`
	}

	// 直接赋值，不用拼接字符串
	data := StuTask{
		Latitude:         lat,
		Longitude:        lng,
		LocationAccuracy: "194.7", // 固定值
		SignDate:         date,
		TaskId:           taskId,
		FileId:           "",
	}

	// 序列化为 JSON
	jsonBytes, _ := json.Marshal(data)

	// MD5 加密
	return common.MD5Hash(string(jsonBytes))
}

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

// dormTaskInfoRaw 用于解析原始API响应的嵌套结构
type dormTaskInfoRaw struct {
	DormitoryRegisterVO struct {
		BedId       string `json:"bedId"`
		UserId      string `json:"userId"`
		DormId      string `json:"dormId"`
		DormNo      string `json:"dormNo"`
		DormName    string `json:"dormName"`
		RoomId      string `json:"roomId"`
		RoomNo      string `json:"roomNo"`
		LocationLat string `json:"locationLat"`
		LocationLng string `json:"locationLng"`
	} `json:"dormitoryRegisterVO"`
}

// dormTaskResponseRaw 用于解析原始API响应
type dormTaskResponseRaw struct {
	Data dormTaskInfoRaw `json:"data"`
}

// GetDormTaskInfo 获取宿舍任务信息
func GetDormTaskInfo(userID string) (*model.DormTaskInfo, error) {
	// 自动使用当前日期
	signDate := time.Now().Format("2006-01-02")

	var rawResp dormTaskResponseRaw
	err := client.DormRequest(userID, "GET", "/api/flySource-yxgl/dormSignTask/getTaskByIdForApp", map[string]string{
		"taskId":   common.DormTaskID,
		"signDate": signDate,
	}, nil, &rawResp)
	if err != nil {
		return nil, err
	}
	// 转换为扁平结构
	return &model.DormTaskInfo{
		BedId:       rawResp.Data.DormitoryRegisterVO.BedId,
		UserId:      rawResp.Data.DormitoryRegisterVO.UserId,
		DormId:      rawResp.Data.DormitoryRegisterVO.DormId,
		DormNo:      rawResp.Data.DormitoryRegisterVO.DormNo,
		DormName:    rawResp.Data.DormitoryRegisterVO.DormName,
		RoomId:      rawResp.Data.DormitoryRegisterVO.RoomId,
		RoomNo:      rawResp.Data.DormitoryRegisterVO.RoomNo,
		LocationLat: rawResp.Data.DormitoryRegisterVO.LocationLat,
		LocationLng: rawResp.Data.DormitoryRegisterVO.LocationLng,
	}, nil
}

// DoDormSign 执行签到
func DoDormSign(userID string) (*model.DormSignResponse, error) {
	// 自动使用当前日期
	signDate := time.Now().Format("2006-01-02")

	// 1. 获取任务信息
	taskInfo, err := GetDormTaskInfo(userID)
	if err != nil {
		return nil, fmt.Errorf("获取任务信息失败: %w", err)
	}

	// 2. 发送API日志（签到前）
	_ = client.SendDormApiLog(userID)

	// 3. 获取微信签名配置
	_, err = client.GetDormWechatConfig(userID)
	if err != nil {
		return nil, fmt.Errorf("获取微信签名配置失败: %w", err)
	}

	// 4. 构造签到数据
	roomID := taskInfo.RoomId

	latStr := taskInfo.LocationLat
	lngStr := taskInfo.LocationLng

	stuTaskId := generateStuTaskId(latStr, lngStr, signDate, common.DormTaskID)

	signData := map[string]any{
		"signType":         0,
		"taskId":           common.DormTaskID,
		"signLat":          latStr,
		"signLng":          lngStr,
		"locationAccuracy": 194.7,
		"stuTaskId":        stuTaskId,
		"scanCode":         "",
		"scanType":         "",
		"roomId":           roomID,
		"signCode":         roomID,
	}

	// 5. 执行签到
	result, err := client.DoDormSign(userID, signData)
	if err != nil {
		return nil, fmt.Errorf("签到失败: %w", err)
	}

	return result, nil
}

// SendApiLog 发送API日志
func SendApiLog(userID string) error {
	return client.SendDormApiLog(userID)
}

// GetWechatConfig 获取微信签名配置
func GetWechatConfig(userID string) (*model.DormWechatConfigResponse, error) {
	return client.GetDormWechatConfig(userID)
}
