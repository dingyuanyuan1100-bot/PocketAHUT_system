package application

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/network/domain"
	"github.com/domye/campus/internal/network/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/operationoutcome"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)


// DrComGateway Dr.COM 代理能力（由 vpncas 包的 DrComAdapter 实现）。
type DrComGateway interface {
	DrComRequest(ctx context.Context, userID, vpnUser, vpnPass, method, path string, queryParams url.Values) ([]byte, error)
	DrComMutationRequest(ctx context.Context, userID, vpnUser, vpnPass, method, path string, queryParams url.Values) ([]byte, error)
}

// Service 校园网自助服务业务层
type Service struct {
	drcom       DrComGateway
	sysCredRepo extSysUserCache.SysCredentialRepoInterface
}

// NewService 新建校园网自助服务
func NewService(drcom DrComGateway, sysCredRepo extSysUserCache.SysCredentialRepoInterface) *Service {
	return &Service{drcom: drcom, sysCredRepo: sysCredRepo}
}

// resolveVPNCreds 解析 VPN 凭证，所有业务方法的公共前置步骤。
func (s *Service) resolveVPNCreds(ctx context.Context) (account, password string, err error) {
	creds := credential.SystemCredsFromContext(ctx, extSysUserCache.VpnCasSysCode)
	if creds == nil {
		return "", "", apperror.NewAppError(apperror.ErrCodeNotBound, "智慧校园未绑定，请先绑定智慧校园账号")
	}
	return creds.Account, creds.Password, nil
}

// resolveVPNCredsOrEmpty 无凭证时返回空字符串（不报错），由调用方尝试从 Redis 缓存获取。
func (s *Service) resolveVPNCredsOrEmpty(ctx context.Context) (account, password string) {
	creds := credential.SystemCredsFromContext(ctx, extSysUserCache.VpnCasSysCode)
	if creds == nil {
		return
	}
	account, password = creds.Account, creds.Password
	return
}

// GetAccountStatus 查询账户状态
func (s *Service) GetAccountStatus(ctx context.Context, userID string) (*domain.AccountStatus, error) {
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx)
	if err != nil {
		return nil, err
	}
	body, err := s.drcom.DrComRequest(ctx, userID, vpnUser, vpnPass, "GET", "/Self/dashboard", nil)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询账户状态失败", err)
	}
	status := parser.ParseAccountStatus(body)
	if status.UsedMinutes == "" && status.UsedTraffic == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "账户状态解析失败，请稍后重试")
	}
	return status, nil
}

// GetLoginHistory 查询上网记录
func (s *Service) GetLoginHistory(ctx context.Context, userID string) ([]domain.LoginHistoryItem, error) {
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("order", "asc")
	q.Set("t", "0.1")
	body, err := s.drcom.DrComRequest(ctx, userID, vpnUser, vpnPass, "GET", "/Self/dashboard/getLoginHistory", q)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询上网记录失败", err)
	}
	items, err := parser.ParseLoginHistory(body)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析上网记录失败", err)
	}
	return items, nil
}

// GetOnlineDevices 查询在线设备
func (s *Service) GetOnlineDevices(ctx context.Context, userID string) ([]domain.OnlineDevice, error) {
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("order", "asc")
	q.Set("t", "0.1")
	body, err := s.drcom.DrComRequest(ctx, userID, vpnUser, vpnPass, "GET", "/Self/dashboard/getOnlineList", q)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询在线设备失败", err)
	}
	devices, err := parser.ParseOnlineList(body)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析在线设备失败", err)
	}
	return devices, nil
}

// GetBoundDevices 查询绑定设备
func (s *Service) GetBoundDevices(ctx context.Context, userID string) ([]domain.BoundDevice, error) {
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx)
	if err != nil {
		return nil, err
	}
	body, err := s.drcom.DrComRequest(ctx, userID, vpnUser, vpnPass, "GET", "/Self/service/myMac", nil)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询绑定设备失败", err)
	}
	devices := parser.ParseBoundDevices(body)
	if len(devices) == 0 && !isMyMacPage(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "绑定设备解析失败，请稍后重试")
	}
	return devices, nil
}

// ForceOffline 强制离线指定会话
func (s *Service) ForceOffline(ctx context.Context, userID, sessionID string) (*domain.OfflineResult, error) {
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("sessionid", sessionID)
	body, err := s.drcom.DrComMutationRequest(ctx, userID, vpnUser, vpnPass, "GET", "/Self/dashboard/tooffline", q)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperror.WrapUpstreamOutcome("强制离线失败", err)
	}
	result, err := parser.ParseOfflineResult(body)
	if err != nil {
		return nil, apperror.WrapUpstreamOutcome("无法确认设备是否已离线", operationoutcome.MarkEffectUnknown(err))
	}
	return result, nil
}

// isMyMacPage 判断响应是否为 myMac 页面
func isMyMacPage(body []byte) bool {
	return strings.Contains(string(body), "我的设备") || strings.Contains(string(body), "macList")
}
