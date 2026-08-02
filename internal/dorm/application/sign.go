package application

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/url"
	"strconv"
	"time"

	"github.com/domye/campus/pkg/password"

	dormDomain "github.com/domye/campus/internal/dorm/domain"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/logger"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// ---------- 晚寝系统业务编排 ----------

// ensureDormToken 确保子系统账号有有效的 token，优先从 Redis 获取，失败则重新登录
func (s *Service) ensureDormToken(ctx context.Context, sysUserAccount, password string) (string, error) {
	token, err := s.sysCredRepo.Get(ctx, sysUserAccount, extSysUserCache.DormSysCode)
	if err == nil && token != nil && token.Token != "" {
		return token.Token, nil
	}
	loginResp, err := s.dormGateway.DormLogin(sysUserAccount, password)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeBindFailed, "登录失败", err)
	}
	if err := s.sysCredRepo.Set(ctx, sysUserAccount, extSysUserCache.DormSysCode, loginResp.RefreshToken); err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeInternal, "存储凭证失败", err)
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
			return apperror.WrapAppError(apperror.ErrCodeBindFailed, "重新登录失败", err)
		}
		if err := s.sysCredRepo.Set(ctx, sysUserAccount, extSysUserCache.DormSysCode, loginResp.RefreshToken); err != nil {
			return apperror.WrapAppError(apperror.ErrCodeInternal, "存储凭证失败", err)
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

// resolveDormCreds 解析已绑定晚寝系统的账号与明文密码。
func (s *Service) resolveDormCreds(ctx context.Context, userID string) (string, string, *apperror.AppError) {
	sysUser, err := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, extSysUserCache.DormSysCode)
	if err != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeNotBound, "未绑定晚寝系统", err)
	}
	plainPwd, err := infrastructure.DecryptSysPassword(sysUser.Password)
	if err != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeInternal, "密码解密失败", err)
	}
	return sysUser.Username, plainPwd, nil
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

// toDormTaskInfo 将晚寝系统原始注册信息转换为对外 VO（字段一一对应）
func toDormTaskInfo(raw *dormRegisterVO) *DormTaskInfo {
	return &DormTaskInfo{
		BedId: raw.BedId, UserId: raw.UserId, DormId: raw.DormId,
		DormNo: raw.DormNo, DormName: raw.DormName,
		RoomId: raw.RoomId, RoomNo: raw.RoomNo,
		LocationLat: raw.LocationLat, LocationLng: raw.LocationLng,
	}
}

// GetDormTaskInfo 获取宿舍任务信息
func (s *Service) GetDormTaskInfo(userID string) (*DormTaskInfo, *apperror.AppError) {
	username, plainPwd, appErr := s.resolveDormCreds(context.Background(), userID)
	if appErr != nil {
		return nil, appErr
	}

	rawVO, appErr := s.getDormTaskInfoRaw(context.Background(), username, plainPwd)
	if appErr != nil {
		return nil, appErr
	}
	return toDormTaskInfo(rawVO), nil
}

// DoDormSign 执行签到
func (s *Service) DoDormSign(userID string) (*DormSignResult, *apperror.AppError) {
	ctx := context.Background()
	username, plainPwd, appErr := s.resolveDormCreds(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}

	signDate := time.Now().Format("2006-01-02")

	// 1. 获取任务信息（直接复用已解析凭证，避免重复查询与解密）
	taskInfo, appErr := s.getDormTaskInfoRaw(ctx, username, plainPwd)
	if appErr != nil {
		return nil, appErr
	}

	// 2. 发送API日志（签到前，失败不影响签到）
	if err := s.sendDormApiLog(ctx, username, plainPwd); err != nil {
		logger.SysError("发送签到API日志失败: " + err.Error())
	}

	// 3. 获取微信签名配置
	if err := s.getDormWechatConfig(ctx, username, plainPwd); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取微信签名配置失败", err)
	}

	// 4. 构造签到数据
	latStr := taskInfo.LocationLat
	lngStr := taskInfo.LocationLng
	randomAccuracy := 20 + rand.Float32()*180
	accuracyStr := strconv.FormatFloat(float64(randomAccuracy), 'f', 1, 32)
	stuTaskId := dormDomain.GenerateStuTaskId(latStr, lngStr, accuracyStr, signDate, s.cfg.Dorm.TaskID)

	signData := dormSignRequest{
		SignType:         0,
		TaskId:           s.cfg.Dorm.TaskID,
		SignLat:          latStr,
		SignLng:          lngStr,
		LocationAccuracy: accuracyStr,
		StuTaskId:        stuTaskId,
		ScanType:         "",
		RoomId:           taskInfo.RoomId,
		// SignCode:         taskInfo.RoomId,
		SignKey:  taskInfo.RoomId,
		SignCode: GetTsMD5(),
	}

	// 5. 执行签到
	var result dormSignResponse
	err := s.dormRequest(ctx, username, plainPwd, "POST", DormSignURL, nil, &signData, &result)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "签到失败", err)
	}

	return &DormSignResult{
		Code:    result.Code,
		Success: result.Success,
		Msg:     result.Msg,
	}, nil
}

// GetTsMD5 获取签到验证码，与前端 JavaScript 的 (new Date).toString() 保持一致
// 前端计算 signCode = MD5((new Date).toString())
// JS Date.toString() 格式: "Tue Jul 14 2026 02:24:42 GMT+0800 (中国标准时间)"
func GetTsMD5() string {
	t := time.Now()
	// 模拟 JavaScript Date.toString() 格式
	weekday := t.Weekday().String()[:3]
	month := t.Month().String()[:3]
	day := t.Day()
	year := t.Year()
	hms := t.Format("15:04:05")
	offset := t.Format("-0700")
	zone := "中国标准时间"
	dateStr := fmt.Sprintf("%s %s %d %d %s GMT%s (%s)", weekday, month, day, year, hms, offset, zone)
	return password.MD5Hash(dateStr)
}
