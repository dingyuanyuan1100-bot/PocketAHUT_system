package application

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"strconv"
	"time"

	"github.com/domye/campus/pkg/password"
	"github.com/domye/campus/pkg/session"

	dormDomain "github.com/domye/campus/internal/dorm/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/operationoutcome"
)

// ---------- 晚寝系统业务编排 ----------

// ensureDormToken 确保子系统账号有有效的 token，优先从 Redis 获取，miss 时惰性登录。
// userID 为后端缓存 key（与其余 sys_cred 一致）。
func (s *Service) ensureDormToken(ctx context.Context, userID string, force bool) (string, error) {
	cookies, err := s.dorm.EnsureCookies(ctx, userID, force)
	if err != nil {
		return "", err
	}
	return cookies[TokenKeyRefresh], nil
}

// dormRequestWithOutcome handles token management and one explicit 401 retry.
// mutation=true marks only failures returned after DoSignedRequest dispatch;
// token acquisition/refresh errors happen before dispatch and remain ordinary.
func (s *Service) dormRequestWithOutcome(ctx context.Context, userID, method, path string, params map[string]string, body any, result any, mutation bool) error {
	policy := session.SessionRetryPolicy{MaxAttempts: 2, Backoff: 0}
	_, err := session.RetryWithSession(ctx, policy,
		func(ctx context.Context, force bool) (string, error) {
			return s.ensureDormToken(ctx, userID, force)
		},
		func(ctx context.Context, token string) (session.SessionResult, error) {
			statusCode, err := s.dormGateway.DoSignedRequest(ctx, token, method, path, params, body, result)
			return session.SessionResult{StatusCode: statusCode}, operationoutcome.MarkIfMutation(err, mutation)
		},
		func(r session.SessionResult) bool { return r.StatusCode == 401 },
		apperror.SessionExhausted(),
	)
	return err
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

// dormSignDateFormat 签到日期格式（如 2026-09-11）。
const dormSignDateFormat = "2006-01-02"

// getDormTaskInfoRaw 获取宿舍任务原始信息
func (s *Service) getDormTaskInfoRaw(ctx context.Context, userID string) (*DormTaskInfo, *apperror.AppError) {
	signDate := time.Now().Format(dormSignDateFormat)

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
	return s.dorm.Resolve(ctx, userID)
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

// GetDormSignStatus 获取当日签到状态。taskId/signDate/taskType 由上游按登录身份内部解析，不传参。
// ctx 用于取消传播与超时控制（由 handler 传入请求 context）。
func (s *Service) GetDormSignStatus(ctx context.Context, userID string) (*DormSignStatus, *apperror.AppError) {
	var raw dormSignStatusResponse
	err := s.dormRequest(ctx, userID, "GET", DormSignStatusURL, nil, nil, &raw)
	if err != nil {
		return nil, dormErr(err, "获取签到状态失败")
	}
	return &DormSignStatus{SignStatusName: raw.Data.SignStatusName}, nil
}

// GetDormSignRecords 获取签到记录列表。
// ctx 用于取消传播与超时控制（由 handler 传入请求 context）。
func (s *Service) GetDormSignRecords(ctx context.Context, userID string) ([]DormSignRecordItem, *apperror.AppError) {
	var raw dormSignRecordListResponse
	err := s.dormRequest(ctx, userID, "GET", DormSignRecordListURL, map[string]string{
		"taskId": s.cfg.Dorm.TaskID,
	}, nil, &raw)
	if err != nil {
		return nil, dormErr(err, "获取签到记录失败")
	}
	return raw.Data.Records, nil
}

// DoDormSign 执行签到。
// ctx 用于取消传播与超时控制（由 handler 传入请求 context）。
func (s *Service) DoDormSign(ctx context.Context, userID string) (*DormSignResult, *apperror.AppError) {
	signDate := time.Now().Format(dormSignDateFormat)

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
