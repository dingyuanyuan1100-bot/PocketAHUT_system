package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/url"
	"strconv"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	"github.com/domye/campus/logger"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/domye/campus/types"
)

// ========== 宿舍绑定服务（电费查询用） ==========

type DormService struct {
	dorm_client DormGateway
}

// NewDormService 新建宿舍服务
func NewDormService(dorm_client DormGateway) DormService {
	return DormService{
		dorm_client: dorm_client,
	}
}

// DormGateway 晚寝系统 HTTP 接口，只负责单次请求，不包含 Token 管理和重试
// Token 管理和 401 重试由 DormService 层编排
type DormGateway interface {
	DormLogin(sysUserAccount string, password string) (*types.DormLoginResponse, error)
	DoSignedRequest(token, method, path string, params map[string]string, body any, result any) (int, error)
}

// BindDormRoom 绑定宿舍（用于电费查询）
func BindDormRoom(ctx context.Context, userID int, req *types.DormBindingRequest) (*types.DormBindingResponse, *types.AppError) {
	if len(req.RoomNo) != 3 {
		return nil, types.NewAppError(types.ErrCodeInvalidParam, "房间号必须为3位数字")
	}

	existing, err := dormDB.GetDormBindingByUserID(ctx, userID)
	if err == nil && existing != nil {
		existing.Xiaoqu = req.Xiaoqu
		existing.LdId = req.LdId
		existing.RoomNo = req.RoomNo
		if err := dormDB.UpdateDormBinding(ctx, existing); err != nil {
			return nil, types.WrapAppError(types.ErrCodeDBError, "更新宿舍绑定失败", err)
		}
	} else {
		binding := &dormDB.DormBinding{
			UserID: userID,
			Xiaoqu: req.Xiaoqu,
			LdId:   req.LdId,
			RoomNo: req.RoomNo,
		}
		if err := dormDB.CreateDormBinding(ctx, binding); err != nil {
			return nil, types.WrapAppError(types.ErrCodeDBError, "创建宿舍绑定失败", err)
		}
	}

	return &types.DormBindingResponse{
		Xiaoqu: req.Xiaoqu,
		LdId:   req.LdId,
		RoomNo: req.RoomNo,
	}, nil
}

// GetDormBinding 获取用户宿舍绑定
func GetDormBinding(ctx context.Context, userID int) (*types.DormBindingResponse, *types.AppError) {
	binding, err := dormDB.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeNotBound, "未绑定宿舍", err)
	}

	return &types.DormBindingResponse{
		Xiaoqu: binding.Xiaoqu,
		LdId:   binding.LdId,
		RoomNo: binding.RoomNo,
	}, nil
}

// DeleteDormBindingService 删除用户宿舍绑定
func DeleteDormBindingService(ctx context.Context, userID int) *types.AppError {
	err := dormDB.DeleteDormBinding(ctx, userID)
	if err != nil {
		return types.WrapAppError(types.ErrCodeDBError, "删除绑定失败", err)
	}
	return nil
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
		LocationAccuracy: accuracyStr,
		SignDate:         date,
		TaskId:           taskId,
		FileId:           "",
	}

	jsonBytes, _ := json.Marshal(data)
	return common.MD5Hash(string(jsonBytes))
}

// ========== 晚寝系统业务编排 ==========

// ensureDormToken 确保子系统账号有有效的 token，优先从 Redis 获取，失败则重新登录
func (s DormService) ensureDormToken(ctx context.Context, sysUserAccount, password string) (string, error) {
	token, err := extSysUserCache.Get(ctx, sysUserAccount, extSysUserCache.DormSysCode)
	if err == nil && token != nil && token.Token != "" {
		return token.Token, nil
	}
	loginResp, err := s.dorm_client.DormLogin(sysUserAccount, password)
	if err != nil {
		return "", fmt.Errorf("登录失败: %w", err)
	}
	if err := extSysUserCache.Set(ctx, sysUserAccount, extSysUserCache.DormSysCode, loginResp.RefreshToken); err != nil {
		return "", fmt.Errorf("存储凭证失败: %w", err)
	}
	return loginResp.RefreshToken, nil
}

// DormRequest 通用请求（自动 Token 管理 + 401 重试）
func (s DormService) DormRequest(ctx context.Context, sysUserAccount, password, method, path string, params map[string]string, body any, result any) error {
	token, err := s.ensureDormToken(ctx, sysUserAccount, password)
	if err != nil {
		return err
	}

	statusCode, err := s.dorm_client.DoSignedRequest(token, method, path, params, body, result)
	if err != nil {
		return err
	}

	// 401 则刷新 token 重试
	if statusCode == 401 {
		loginResp, err := s.dorm_client.DormLogin(sysUserAccount, password)
		if err != nil {
			return fmt.Errorf("重新登录失败: %w", err)
		}
		if err := extSysUserCache.Set(ctx, sysUserAccount, extSysUserCache.DormSysCode, loginResp.RefreshToken); err != nil {
			return fmt.Errorf("存储凭证失败: %w", err)
		}
		_, err = s.dorm_client.DoSignedRequest(loginResp.RefreshToken, method, path, params, body, result)
		if err != nil {
			return err
		}
	}
	return nil
}

// BindDorm 绑定晚寝系统
func (s DormService) BindDorm(ctx context.Context, userID, sysUserAccount, password string) (*types.DormBindResponse, *types.AppError) {
	loginResp, err := s.dorm_client.DormLogin(sysUserAccount, password)
	if err != nil {
		logger.Push(logDB.LoginLog{
			UserID:     userID,
			Username:   sysUserAccount,
			Type:       logDB.LoginTypeDorm,
			Success:    0,
			FailReason: common.StringPtr(err.Error()),
		})
		return nil, types.WrapAppError(types.ErrCodeBindFailed, "登录失败，请检查账号密码", err)
	}

	logger.Push(logDB.LoginLog{
		UserID:   userID,
		Username: sysUserAccount,
		Type:     logDB.LoginTypeDorm,
		Success:  1,
	})

	encryptedPwd, err := encryptSysPassword(password)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeInternal, "密码加密失败", err)
	}
	if err := extSysUserDB.UpsertSysUser(ctx, userID, extSysUserCache.DormSysCode, sysUserAccount, encryptedPwd); err != nil {
		return nil, types.WrapAppError(types.ErrCodeDBError, "保存绑定信息失败", err)
	}

	// 登录成功后同步保存 token
	if err := extSysUserCache.Set(ctx, sysUserAccount, extSysUserCache.DormSysCode, loginResp.RefreshToken); err != nil {
		common.SysError("存储晚寝 token 失败: " + err.Error())
	}

	return &types.DormBindResponse{
		SysCode:  extSysUserCache.DormSysCode,
		Username: loginResp.Username,
		NickName: loginResp.NickName,
		BindTime: int64(loginResp.ExpiresIn),
	}, nil
}

// GetDormTaskInfo 获取宿舍任务信息
func (s DormService) GetDormTaskInfo(userID string) (*types.DormTaskInfo, *types.AppError) {
	sysUser, err := extSysUserDB.GetSysUserByUserID(context.Background(), userID, extSysUserCache.DormSysCode)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeNotBound, "未绑定晚寝系统", err)
	}
	plainPwd, err := decryptSysPassword(sysUser.Password)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeInternal, "密码解密失败", err)
	}

	signDate := time.Now().Format("2006-01-02")
	ctx := context.Background()

	var rawResp types.DormTaskResponse
	err = s.DormRequest(ctx, sysUser.Username, plainPwd, "GET", "/api/flySource-yxgl/dormSignTask/getTaskByIdForApp", map[string]string{
		"taskId":   config.DormTaskID(),
		"signDate": signDate,
	}, nil, &rawResp)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeUpstreamError, "获取宿舍任务信息失败", err)
	}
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

// GetDormWechatConfig 获取微信签名配置
func (s DormService) GetDormWechatConfig(ctx context.Context, sysUserAccount, password string) (*types.DormWechatConfigResponse, error) {
	pageURL := fmt.Sprintf("https://xskq.ahut.edu.cn/wise/pages/ssgl/dormsign?taskId=%s&autoSign=1&scanSign=0&userId=%s", config.DormTaskID(), sysUserAccount)
	doubleEncodedURL := url.QueryEscape(url.QueryEscape(pageURL))
	wechatAPIURL := fmt.Sprintf("%s?configUrl=%s", common.DormWechatConfigURL, doubleEncodedURL)

	var result types.DormWechatConfigResponse
	err := s.DormRequest(ctx, sysUserAccount, password, "GET", wechatAPIURL, nil, nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// SendDormApiLog 发送API日志
func (s DormService) SendDormApiLog(ctx context.Context, sysUserAccount, password string) error {
	return s.DormRequest(ctx, sysUserAccount, password, "POST", common.DormApiLogURL, nil, nil, nil)
}

// DoDormSign 执行签到
func (s DormService) DoDormSign(userID string) (*types.DormSignResponse, *types.AppError) {
	sysUser, err := extSysUserDB.GetSysUserByUserID(context.Background(), userID, extSysUserCache.DormSysCode)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeNotBound, "未绑定晚寝系统", err)
	}
	plainPwd, err := decryptSysPassword(sysUser.Password)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeInternal, "密码解密失败", err)
	}

	ctx := context.Background()
	signDate := time.Now().Format("2006-01-02")

	// 1. 获取任务信息
	taskInfo, appErr := s.GetDormTaskInfo(userID)
	if appErr != nil {
		return nil, appErr
	}

	// 2. 发送API日志（签到前，失败不影响签到）
	if err := s.SendDormApiLog(ctx, sysUser.Username, plainPwd); err != nil {
		common.SysError("发送签到API日志失败: " + err.Error())
	}

	// 3. 获取微信签名配置
	_, err = s.GetDormWechatConfig(ctx, sysUser.Username, plainPwd)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeUpstreamError, "获取微信签名配置失败", err)
	}

	// 4. 构造签到数据
	latStr := taskInfo.LocationLat
	lngStr := taskInfo.LocationLng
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
		RoomId:           taskInfo.RoomId,
		SignCode:         taskInfo.RoomId,
	}

	// 5. 执行签到
	var result types.DormSignResponse
	err = s.DormRequest(ctx, sysUser.Username, plainPwd, "POST", common.DormSignURL, nil, &signData, &result)
	if err != nil {
		return nil, types.WrapAppError(types.ErrCodeUpstreamError, "签到失败", err)
	}
	return &result, nil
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
