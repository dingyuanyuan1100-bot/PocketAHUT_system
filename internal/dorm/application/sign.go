package application

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"strconv"
	"time"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/pkg/password"

	dormDomain "github.com/domye/campus/internal/dorm/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/operationoutcome"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// ---------- 晚寝系统业务编排 ----------

// loginDorm 惰性解析子系统账号密码并登录，将新 token 写入缓存。
// 仅在缓存 miss 或 401 重试（确需登录）时调用，避免 cache hit 时的无用查表。
func (s *Service) loginDorm(ctx context.Context, userID string) (*client.CachedCredential, error) {
	username, pwd, err := s.credResolver.ResolveByUserID(ctx, userID, extSysUserCache.DormSysCode, "未绑定晚寝系统")
	if err != nil {
		return nil, apperror.AsAppError(err)
	}
	loginResp, err := s.dormGateway.DormLogin(ctx, username, pwd)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeBindFailed, "登录失败", err)
	}
	return &client.CachedCredential{Cookies: map[string]string{"refresh_token": loginResp.RefreshToken}}, nil
}

// ensureDormToken 确保子系统账号有有效的 token，优先从 Redis 获取，miss 时惰性登录。
// userID 为后端缓存 key（与其余 sys_cred 一致）。
func (s *Service) ensureDormToken(ctx context.Context, userID string, force bool) (string, error) {
	cred, err := s.credMgr.EnsureWithCacheGuard(ctx, userID, force, func(ctx context.Context) error {
		return s.credResolver.RequireBinding(ctx, userID, extSysUserCache.DormSysCode, "未绑定晚寝系统")
	}, func(ctx context.Context) (*client.CachedCredential, error) {
		return s.loginDorm(ctx, userID)
	})
	if err != nil {
		return "", err
	}
	return cred.Cookies["refresh_token"], nil
}

// dormRequestWithOutcome handles token management and one explicit 401 retry.
// mutation=true marks only failures returned after DoSignedRequest dispatch;
// token acquisition/refresh errors happen before dispatch and remain ordinary.
func (s *Service) dormRequestWithOutcome(ctx context.Context, userID, method, path string, params map[string]string, body any, result any, mutation bool) error {
	token, err := s.ensureDormToken(ctx, userID, false)
	if err != nil {
		return err
	}

	dispatch := func(token string) (int, error) {
		statusCode, err := s.dormGateway.DoSignedRequest(ctx, token, method, path, params, body, result)
		if err != nil && mutation {
			return statusCode, operationoutcome.MarkEffectUnknown(err)
		}
		return statusCode, err
	}

	statusCode, err := dispatch(token)
	if err != nil {
		return err
	}
	if statusCode == 401 {
		freshToken, err := s.ensureDormToken(ctx, userID, true)
		if err != nil {
			return err
		}
		_, err = dispatch(freshToken)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) dormRequest(ctx context.Context, userID, method, path string, params map[string]string, body any, result any) error {
	return s.dormRequestWithOutcome(ctx, userID, method, path, params, body, result, false)
}

// sendDormApiLog 发送API日志
func (s *Service) sendDormApiLog(ctx context.Context, userID string) error {
	return s.dormRequest(ctx, userID, "POST", constants.DormApiLogURL, nil, nil, nil)
}

// getDormWechatConfig 获取微信签名配置（签名页 URL 内嵌 dorm 账号，需解析一次账号）。
func (s *Service) getDormWechatConfig(ctx context.Context, userID string) error {
	sysUserAccount, _, err := s.resolveDormCreds(ctx, userID)
	if err != nil {
		return err
	}
	pageURL := fmt.Sprintf("https://xskq.ahut.edu.cn/wise/pages/ssgl/dormsign?taskId=%s&autoSign=1&scanSign=0&userId=%s", s.cfg.Dorm.TaskID, sysUserAccount)
	doubleEncodedURL := url.QueryEscape(url.QueryEscape(pageURL))
	wechatAPIURL := fmt.Sprintf("%s?configUrl=%s", DormWechatConfigURL, doubleEncodedURL)

	var result dormWechatConfigResponse
	return s.dormRequest(ctx, userID, "GET", wechatAPIURL, nil, nil, &result)
}

// getDormTaskInfoRaw 获取宿舍任务原始信息
func (s *Service) getDormTaskInfoRaw(ctx context.Context, userID string) (*DormTaskInfo, *apperror.AppError) {
	signDate := time.Now().Format("2006-01-02")

	var rawResp dormTaskResponse
	err := s.dormRequest(ctx, userID, "GET", "/api/flySource-yxgl/dormSignTask/getTaskByIdForApp", map[string]string{
		"taskId":   s.cfg.Dorm.TaskID,
		"signDate": signDate,
	}, nil, &rawResp)
	if err != nil {
		return nil, dormErr(err, "获取宿舍任务信息失败")
	}
	return &rawResp.Data.DormitoryRegisterVO, nil
}

// dormErr 业务错误包装：已明确的 AppError（未绑定/登录失败等）原样透传，
// 其余（上游请求失败等）包装为 UPSTREAM_ERROR。
func dormErr(err error, msg string) *apperror.AppError {
	if ae, ok := errors.AsType[*apperror.AppError](err); ok {
		return ae
	}
	return apperror.WrapUpstreamOutcome(msg, err)
}
func (s *Service) resolveDormCreds(ctx context.Context, userID string) (username, password string, err error) {
	return s.credResolver.ResolveByUserID(ctx, userID, extSysUserCache.DormSysCode, "未绑定晚寝系统")
}

// GetDormTaskInfo 获取宿舍任务信息。
// ctx 用于取消传播与超时控制（由 handler 传入请求 context）。
func (s *Service) GetDormTaskInfo(ctx context.Context, userID string) (*DormTaskInfo, *apperror.AppError) {
	rawVO, appErr := s.getDormTaskInfoRaw(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}
	return rawVO, nil
}

// DoDormSign 执行签到。
// ctx 用于取消传播与超时控制（由 handler 传入请求 context）。
func (s *Service) DoDormSign(ctx context.Context, userID string) (*DormSignResult, *apperror.AppError) {
	signDate := time.Now().Format("2006-01-02")

	// 1. 获取任务信息（缓存命中不解析凭证，miss 才惰性登录）
	taskInfo, appErr := s.getDormTaskInfoRaw(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}

	// 2. 发送API日志（签到前，失败不影响签到）
	if err := s.sendDormApiLog(ctx, userID); err != nil {
		logger.SysError("发送签到API日志失败: " + err.Error())
	}

	// 3. 获取微信签名配置（URL 内嵌 dorm 账号，此处解析账号）
	if err := s.getDormWechatConfig(ctx, userID); err != nil {
		return nil, dormErr(err, "获取微信签名配置失败")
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
	err := s.dormRequestWithOutcome(ctx, userID, "POST", DormSignURL, nil, &signData, &result, true)
	if err != nil {
		return nil, dormErr(err, "签到失败")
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
