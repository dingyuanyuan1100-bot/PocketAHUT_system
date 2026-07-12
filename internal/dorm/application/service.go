package application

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
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/password"
	"github.com/domye/campus/internal/shared"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	dormDomain "github.com/domye/campus/internal/dorm/domain"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	"github.com/domye/campus/pkg/apperror"
)

// DormGateway 晚寝系统 HTTP 接口，只负责单次请求，不包含 Token 管理和重试。
// Token 管理和 401 重试由 Service 层编排。
type DormGateway interface {
	DormLogin(sysUserAccount string, password string) (*dormDomain.DormLoginResponse, error)
	DoSignedRequest(token, method, path string, params map[string]string, body any, result any) (int, error)
}

// Service 宿舍领域服务
type Service struct {
	cfg            *config.Config
	dormGateway    DormGateway
	recorder       *shared.Recorder
	dormRepo       dormDB.DormRepoInterface
	extSysUserRepo extSysUserDB.ExtUserRepoInterface
	sysCredRepo    extSysUserCache.SysCredentialRepoInterface
}

// NewService 创建宿舍领域服务
func NewService(cfg *config.Config, gateway DormGateway, recorder *shared.Recorder, dormRepo dormDB.DormRepoInterface, extSysUserRepo extSysUserDB.ExtUserRepoInterface, sysCredRepo extSysUserCache.SysCredentialRepoInterface) *Service {
	return &Service{
		cfg:            cfg,
		dormGateway:    gateway,
		recorder:       recorder,
		dormRepo:       dormRepo,
		extSysUserRepo: extSysUserRepo,
		sysCredRepo:    sysCredRepo,
	}
}

// ========== 宿舍绑定（电费查询） ==========

// BindDormRoom 绑定宿舍（用于电费查询）
func (s *Service) BindDormRoom(ctx context.Context, userID int, req *DormBindingRequest) (*DormBindingResponse, *apperror.AppError) {
	if len(req.RoomNo) != 3 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "房间号必须为3位数字")
	}

	existing, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err == nil && existing != nil {
		existing.Xiaoqu = req.Xiaoqu
		existing.LdId = req.LdId
		existing.RoomNo = req.RoomNo
		if err := s.dormRepo.UpdateDormBinding(ctx, existing); err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "更新宿舍绑定失败", err)
		}
	} else {
		binding := &dormDB.DormBinding{
			UserID: userID,
			Xiaoqu: req.Xiaoqu,
			LdId:   req.LdId,
			RoomNo: req.RoomNo,
		}
		if err := s.dormRepo.CreateDormBinding(ctx, binding); err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "创建宿舍绑定失败", err)
		}
	}

	return &DormBindingResponse{
		Xiaoqu: req.Xiaoqu,
		LdId:   req.LdId,
		RoomNo: req.RoomNo,
	}, nil
}

// GetDormBinding 获取用户宿舍绑定
func (s *Service) GetDormBinding(ctx context.Context, userID int) (*DormBindingVO, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeNotBound, "未绑定宿舍", err)
	}

	return &DormBindingVO{
		Xiaoqu: binding.Xiaoqu,
		LdId:   binding.LdId,
		RoomNo: binding.RoomNo,
	}, nil
}

// DeleteDormBindingService 删除用户宿舍绑定
func (s *Service) DeleteDormBindingService(ctx context.Context, userID int) *apperror.AppError {
	err := s.dormRepo.DeleteDormBinding(ctx, userID)
	if err != nil {
		return apperror.WrapAppError(apperror.ErrCodeDBError, "删除绑定失败", err)
	}
	return nil
}

// ========== 晚寝签到服务 ==========

// generateStuTaskId 生成签到任务ID
func generateStuTaskId(lat, lng, accuracyStr, date, taskId string) string {
	data := map[string]string{
		"latitude":         lat,
		"longitude":        lng,
		"locationAccuracy": accuracyStr,
		"signDate":         date,
		"taskId":           taskId,
		"fileId":           "",
	}
	jsonBytes, _ := json.Marshal(data)
	return password.MD5Hash(string(jsonBytes))
}

// ========== 晚寝系统业务编排 ==========

// ensureDormToken 确保子系统账号有有效的 token，优先从 Redis 获取，失败则重新登录
func (s *Service) ensureDormToken(ctx context.Context, sysUserAccount, password string) (string, error) {
	token, err := s.sysCredRepo.Get(ctx, sysUserAccount, extSysUserCache.DormSysCode)
	if err == nil && token != nil && token.Token != "" {
		return token.Token, nil
	}
	loginResp, err := s.dormGateway.DormLogin(sysUserAccount, password)
	if err != nil {
		return "", fmt.Errorf("登录失败: %w", err)
	}
	if err := s.sysCredRepo.Set(ctx, sysUserAccount, extSysUserCache.DormSysCode, loginResp.RefreshToken); err != nil {
		return "", fmt.Errorf("存储凭证失败: %w", err)
	}
	return loginResp.RefreshToken, nil
}

// dormRequest 通用请求（自动 Token 管理 + 401 重试）
func (s *Service) dormRequest(ctx context.Context, sysUserAccount, password, method, path string, params map[string]string, body any, result any) error {
	token, err := s.ensureDormToken(ctx, sysUserAccount, password)
	if err != nil {
		return err
	}

	statusCode, err := s.dormGateway.DoSignedRequest(token, method, path, params, body, result)
	if err != nil {
		return err
	}

	// 401 则刷新 token 重试
	if statusCode == 401 {
		loginResp, err := s.dormGateway.DormLogin(sysUserAccount, password)
		if err != nil {
			return fmt.Errorf("重新登录失败: %w", err)
		}
		if err := s.sysCredRepo.Set(ctx, sysUserAccount, extSysUserCache.DormSysCode, loginResp.RefreshToken); err != nil {
			return fmt.Errorf("存储凭证失败: %w", err)
		}
		_, err = s.dormGateway.DoSignedRequest(loginResp.RefreshToken, method, path, params, body, result)
		if err != nil {
			return err
		}
	}
	return nil
}

// sendDormApiLog 发送API日志
func (s *Service) sendDormApiLog(ctx context.Context, sysUserAccount, password string) error {
	return s.dormRequest(ctx, sysUserAccount, password, "POST", constants.DormApiLogURL, nil, nil, nil)
}

// getDormWechatConfig 获取微信签名配置
func (s *Service) getDormWechatConfig(ctx context.Context, sysUserAccount, password string) error {
	pageURL := fmt.Sprintf("https://xskq.ahut.edu.cn/wise/pages/ssgl/dormsign?taskId=%s&autoSign=1&scanSign=0&userId=%s", s.cfg.Dorm.TaskID, sysUserAccount)
	doubleEncodedURL := url.QueryEscape(url.QueryEscape(pageURL))
	wechatAPIURL := fmt.Sprintf("%s?configUrl=%s", DormWechatConfigURL, doubleEncodedURL)

	var result dormWechatConfigResponse
	return s.dormRequest(ctx, sysUserAccount, password, "GET", wechatAPIURL, nil, nil, &result)
}

// getDormTaskInfoRaw 获取宿舍任务原始信息
func (s *Service) getDormTaskInfoRaw(ctx context.Context, sysUserAccount, password string) (*dormRegisterVO, *apperror.AppError) {
	signDate := time.Now().Format("2006-01-02")

	var rawResp dormTaskResponse
	err := s.dormRequest(ctx, sysUserAccount, password, "GET", "/api/flySource-yxgl/dormSignTask/getTaskByIdForApp", map[string]string{
		"taskId":   s.cfg.Dorm.TaskID,
		"signDate": signDate,
	}, nil, &rawResp)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取宿舍任务信息失败", err)
	}
	return &rawResp.Data.DormitoryRegisterVO, nil
}

// GetDormTaskInfo 获取宿舍任务信息
func (s *Service) GetDormTaskInfo(userID string) (*DormTaskInfo, *apperror.AppError) {
	sysUser, err := s.extSysUserRepo.GetSysUserByUserID(context.Background(), userID, extSysUserCache.DormSysCode)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeNotBound, "未绑定晚寝系统", err)
	}
	plainPwd, err := infrastructure.DecryptSysPassword(sysUser.Password)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "密码解密失败", err)
	}

	rawVO, appErr := s.getDormTaskInfoRaw(context.Background(), sysUser.Username, plainPwd)
	if appErr != nil {
		return nil, appErr
	}
	return &DormTaskInfo{
		BedId:       rawVO.BedId,
		UserId:      rawVO.UserId,
		DormId:      rawVO.DormId,
		DormNo:      rawVO.DormNo,
		DormName:    rawVO.DormName,
		RoomId:      rawVO.RoomId,
		RoomNo:      rawVO.RoomNo,
		LocationLat: rawVO.LocationLat,
		LocationLng: rawVO.LocationLng,
	}, nil
}

// DoDormSign 执行签到
func (s *Service) DoDormSign(userID string) (*DormSignResult, *apperror.AppError) {
	sysUser, err := s.extSysUserRepo.GetSysUserByUserID(context.Background(), userID, extSysUserCache.DormSysCode)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeNotBound, "未绑定晚寝系统", err)
	}
	plainPwd, err := infrastructure.DecryptSysPassword(sysUser.Password)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "密码解密失败", err)
	}

	ctx := context.Background()
	signDate := time.Now().Format("2006-01-02")

	// 1. 获取任务信息
	taskInfo, appErr := s.GetDormTaskInfo(userID)
	if appErr != nil {
		return nil, appErr
	}

	// 2. 发送API日志（签到前，失败不影响签到）
	if err := s.sendDormApiLog(ctx, sysUser.Username, plainPwd); err != nil {
		common.SysError("发送签到API日志失败: " + err.Error())
	}

	// 3. 获取微信签名配置
	if err := s.getDormWechatConfig(ctx, sysUser.Username, plainPwd); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取微信签名配置失败", err)
	}

	// 4. 构造签到数据
	latStr := taskInfo.LocationLat
	lngStr := taskInfo.LocationLng
	randomAccuracy := 20 + rand.Float32()*180
	accuracyStr := strconv.FormatFloat(float64(randomAccuracy), 'f', 1, 32)
	stuTaskId := generateStuTaskId(latStr, lngStr, accuracyStr, signDate, s.cfg.Dorm.TaskID)

	signData := dormSignRequest{
		SignType:         0,
		TaskId:           s.cfg.Dorm.TaskID,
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
	var result dormSignResponse
	err = s.dormRequest(ctx, sysUser.Username, plainPwd, "POST", DormSignURL, nil, &signData, &result)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "签到失败", err)
	}

	return &DormSignResult{
		Code:    result.Code,
		Success: result.Success,
		Msg:     result.Msg,
	}, nil
}

// BindDorm 绑定晚寝系统（供 UserHandler 等跨模块使用）
func (s *Service) BindDorm(ctx context.Context, userID, sysUserAccount, password string) (*dormDomain.DormBindResponse, *apperror.AppError) {
	loginResp, err := s.dormGateway.DormLogin(sysUserAccount, password)
	if err != nil {
		s.recorder.RecordLogin(&shared.LoginParams{
			UserID:     userID,
			Username:   sysUserAccount,
			LoginType:  shared.LoginTypeDorm,
			Success:    0,
			FailReason: err.Error(),
		})
		return nil, apperror.WrapAppError(apperror.ErrCodeBindFailed, "登录失败，请检查账号密码", err)
	}

	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    userID,
		Username:  sysUserAccount,
		LoginType: shared.LoginTypeDorm,
		Success:   1,
	})

	encryptedPwd, err := infrastructure.EncryptSysPassword(password)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "密码加密失败", err)
	}
	if err := s.extSysUserRepo.UpsertSysUser(ctx, userID, extSysUserCache.DormSysCode, sysUserAccount, encryptedPwd); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "保存绑定信息失败", err)
	}

	// 登录成功后同步保存 token
	if err := s.sysCredRepo.Set(ctx, sysUserAccount, extSysUserCache.DormSysCode, loginResp.RefreshToken); err != nil {
		common.SysError("存储晚寝 token 失败: " + err.Error())
	}

	return &dormDomain.DormBindResponse{
		SysCode:  extSysUserCache.DormSysCode,
		Username: loginResp.Username,
		NickName: loginResp.NickName,
		BindTime: int64(loginResp.ExpiresIn),
	}, nil
}
