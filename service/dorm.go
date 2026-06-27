package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/logger"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"

	"github.com/domye/campus/common"
)

// ========== 宿舍绑定服务 ==========

type DormService struct {
	dorm_client DormGateway
}

// NewDormService 新建宿舍服务
func NewDormService(dorm_client DormGateway) DormService {
	return DormService{
		dorm_client: dorm_client,
	}
}

type DormGateway interface {
	DormLogin(sysUserAccount string, password string) (*types.DormLoginResponse, error)
	DormRequest(sysUserAccount, password, method, path string, params map[string]string, body any, result any) error
	GetDormWechatConfig(sysUserAccount, password string) (*types.DormWechatConfigResponse, error)
	SendDormApiLog(sysUserAccount, password string) error
	DoDormSign(sysUserAccount, password string, signData *types.DormSignRequest) (*types.DormSignResponse, error)
}

// BindDormRoom 绑定宿舍（用于电费查询）
func BindDormRoom(ctx context.Context, userID int, req *types.DormBindingRequest) (*types.DormBindingResponse, error) {
	if len(req.RoomNo) != 3 {
		return nil, fmt.Errorf("房间号必须为3位数字")
	}

	existing, err := model.GetDormBindingByUserID(ctx, userID)
	if err == nil && existing != nil {
		existing.Xiaoqu = req.Xiaoqu
		existing.LdId = req.LdId
		existing.RoomNo = req.RoomNo
		if err := model.UpdateDormBinding(ctx, existing); err != nil {
			return nil, fmt.Errorf("更新宿舍绑定失败: %w", err)
		}
	} else {
		binding := &model.DormBinding{
			UserID: userID,
			Xiaoqu: req.Xiaoqu,
			LdId:   req.LdId,
			RoomNo: req.RoomNo,
		}
		if err := model.CreateDormBinding(ctx, binding); err != nil {
			return nil, fmt.Errorf("创建宿舍绑定失败: %w", err)
		}
	}

	return &types.DormBindingResponse{
		Xiaoqu: req.Xiaoqu,
		LdId:   req.LdId,
		RoomNo: req.RoomNo,
	}, nil
}

// GetDormBinding 获取用户宿舍绑定
func GetDormBinding(ctx context.Context, userID int) (*types.DormBindingResponse, error) {
	binding, err := model.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("未绑定宿舍")
	}

	return &types.DormBindingResponse{
		Xiaoqu: binding.Xiaoqu,
		LdId:   binding.LdId,
		RoomNo: binding.RoomNo,
	}, nil
}

// DeleteDormBindingService 删除用户宿舍绑定
func DeleteDormBindingService(ctx context.Context, userID int) error {
	return model.DeleteDormBinding(ctx, userID)
}

// ========== 晚寝签到服务 ==========

// generateStuTaskId 生成签到任务id
func generateStuTaskId(lat, lng, accuracyStr, date, taskId string) string {
	type stuTask struct {
		Latitude         string `json:"latitude"`
		Longitude        string `json:"longitude"`
		LocationAccuracy string `json:"locationAccuracy"`
		SignDate         string `json:"signDate"`
		TaskId           string `json:"taskId"`
		FileId           string `json:"fileId"`
	}
	data := stuTask{
		Latitude:         lat,
		Longitude:        lng,
		LocationAccuracy: accuracyStr, // 固定值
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
func (s DormService) BindDorm(ctx context.Context, userID, sysUserAccount, password string) (*types.DormBindResponse, error) {
	loginResp, err := s.dorm_client.DormLogin(sysUserAccount, password)
	if err != nil {
		logger.Push(model.LoginLog{
			UserID:     userID,
			Username:   sysUserAccount,
			Type:       model.LoginTypeDorm,
			Success:    0,
			FailReason: common.StringPtr(err.Error()),
		})
		return nil, err
	}

	logger.Push(model.LoginLog{
		UserID:   userID,
		Username: sysUserAccount,
		Type:     model.LoginTypeDorm,
		Success:  1,
	})

	encryptedPwd, err := encryptSysPassword(password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}
	if err := model.UpsertSysUser(ctx, userID, common.DormSysCode, sysUserAccount, encryptedPwd); err != nil {
		return nil, fmt.Errorf("保存绑定信息失败: %w", err)
	}

	return &types.DormBindResponse{
		SysCode:  common.DormSysCode,
		Username: loginResp.Username,
		NickName: loginResp.NickName,
		BindTime: int64(loginResp.ExpiresIn),
	}, nil
}

// GetDormTaskInfo 获取宿舍任务信息
func (s DormService) GetDormTaskInfo(userID string) (*types.DormTaskInfo, error) {
	sysUser, err := model.GetSysUserByUserID(context.Background(), userID, common.DormSysCode)
	if err != nil {
		return nil, errors.New("未绑定晚寝系统")
	}
	plainPwd, err := decryptSysPassword(sysUser.Password)
	if err != nil {
		return nil, fmt.Errorf("密码解密失败: %w", err)
	}

	// 自动使用当前日期
	signDate := time.Now().Format("2006-01-02")

	var rawResp types.DormTaskResponse
	err = s.dorm_client.DormRequest(sysUser.Username, plainPwd, "GET", "/api/flySource-yxgl/dormSignTask/getTaskByIdForApp", map[string]string{
		"taskId":   config.DormTaskID(),
		"signDate": signDate,
	}, nil, &rawResp)
	if err != nil {
		return nil, err
	}
	// 转换为扁平结构
	return &types.DormTaskInfo{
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
func (s DormService) DoDormSign(userID string) (*types.DormSignResponse, error) {
	sysUser, err := model.GetSysUserByUserID(context.Background(), userID, common.DormSysCode)
	if err != nil {
		return nil, errors.New("未绑定晚寝系统")
	}
	plainPwd, err := decryptSysPassword(sysUser.Password)
	if err != nil {
		return nil, fmt.Errorf("密码解密失败: %w", err)
	}

	// 自动使用当前日期
	signDate := time.Now().Format("2006-01-02")

	// 1. 获取任务信息
	taskInfo, err := s.GetDormTaskInfo(userID)
	if err != nil {
		return nil, fmt.Errorf("获取任务信息失败: %w", err)
	}

	// 2. 发送API日志（签到前，失败不影响签到）
	if err := s.dorm_client.SendDormApiLog(sysUser.Username, plainPwd); err != nil {
		common.SysError("发送签到API日志失败: " + err.Error())
	}

	// 3. 获取微信签名配置
	_, err = s.dorm_client.GetDormWechatConfig(sysUser.Username, plainPwd)
	if err != nil {
		return nil, fmt.Errorf("获取微信签名配置失败: %w", err)
	}

	// 4. 构造签到数据
	roomID := taskInfo.RoomId

	latStr := taskInfo.LocationLat
	lngStr := taskInfo.LocationLng

	// 在 20 到 200 之间随机生成定位准确度
	randomAccuracy := 20 + rand.Float32()*180

	accuracyStr := strconv.FormatFloat(float64(randomAccuracy), 'f', 1, 32)

	stuTaskId := generateStuTaskId(latStr, lngStr, accuracyStr, signDate, config.DormTaskID())

	signData := types.DormSignRequest{
		SignType:         0,
		TaskId:           config.DormTaskID(),
		SignLat:          latStr,
		SignLng:          lngStr,
		LocationAccuracy: accuracyStr,
		StuTaskId:        stuTaskId,
		ScanCode:         "",
		ScanType:         "",
		RoomId:           roomID,
		SignCode:         roomID,
	}

	// 5. 执行签到
	result, err := s.dorm_client.DoDormSign(sysUser.Username, plainPwd, &signData)
	if err != nil {
		return nil, fmt.Errorf("签到失败: %w", err)
	}

	return result, nil
}

// encryptSysPassword 使用 AES-256-GCM 加密子系统密码
func encryptSysPassword(password string) (string, error) {
	passphrase := config.SysPasswordEncryptKey()
	if passphrase == "" {
		return password, nil // 未配置密钥，不加密
	}
	return common.EncryptSecret(password, common.DeriveKey(passphrase))
}

// decryptSysPassword 使用 AES-256-GCM 解密子系统密码
func decryptSysPassword(encrypted string) (string, error) {
	passphrase := config.SysPasswordEncryptKey()
	if passphrase == "" {
		return encrypted, nil // 未配置密钥，视为明文
	}
	return common.DecryptSecret(encrypted, common.DeriveKey(passphrase))
}
