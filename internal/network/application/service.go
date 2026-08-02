package application

import (
	"context"
	"net/url"

	"github.com/domye/campus/internal/network/domain"
	"github.com/domye/campus/internal/shared/infrastructure"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/apperror"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// Service 校园网自助服务业务层
type Service struct {
	vpnSvc       vpncasApp.VpnSessionManager
	extSysUserDB extSysUserDB.ExtUserRepoInterface
	sysCredRepo  extSysUserCache.SysCredentialRepoInterface
}

// NewService 新建校园网自助服务
func NewService(vpnSvc vpncasApp.VpnSessionManager, extSysUserDB extSysUserDB.ExtUserRepoInterface, sysCredRepo extSysUserCache.SysCredentialRepoInterface) *Service {
	return &Service{vpnSvc: vpnSvc, extSysUserDB: extSysUserDB, sysCredRepo: sysCredRepo}
}

// resolveVpnCreds 根据用户 ID 获取 VPN 绑定账号密码
func (s *Service) resolveVpnCreds(ctx context.Context, userID string) (vpnUser, vpnPass string, err error) {
	rec, err := s.extSysUserDB.GetSysUserByUserID(ctx, userID, extSysUserCache.VpnCasSysCode)
	if err != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeNotBound, "智慧校园未绑定，请先绑定 VPN 账号", err)
	}
	plain, derr := infrastructure.DecryptSysPassword(rec.Password)
	if derr != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeInternal, "VPN 密码解密失败", derr)
	}
	return rec.Username, plain, nil
}

// GetAccountStatus 查询账户状态
func (s *Service) GetAccountStatus(ctx context.Context, userID string) (*domain.AccountStatus, error) {
	vpnUser, vpnPass, err := s.resolveVpnCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	body, err := s.vpnSvc.DrComRequest(ctx, vpnUser, vpnPass, "GET", "/Self/dashboard", nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询账户状态失败", err)
	}
	status := parseAccountStatus(body, vpnUser)
	if status.UsedMinutes == "" && status.UsedTraffic == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "账户状态解析失败，请稍后重试")
	}
	return status, nil
}

// GetLoginHistory 查询上网记录
func (s *Service) GetLoginHistory(ctx context.Context, userID string) ([]domain.LoginHistoryItem, error) {
	vpnUser, vpnPass, err := s.resolveVpnCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("order", "asc")
	q.Set("t", "0.1")
	body, err := s.vpnSvc.DrComRequest(ctx, vpnUser, vpnPass, "GET", "/Self/dashboard/getLoginHistory", q)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询上网记录失败", err)
	}
	items, err := parseLoginHistory(body)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析上网记录失败", err)
	}
	return items, nil
}

// GetOnlineDevices 查询在线设备
func (s *Service) GetOnlineDevices(ctx context.Context, userID string) ([]domain.OnlineDevice, error) {
	vpnUser, vpnPass, err := s.resolveVpnCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("order", "asc")
	q.Set("t", "0.1")
	body, err := s.vpnSvc.DrComRequest(ctx, vpnUser, vpnPass, "GET", "/Self/dashboard/getOnlineList", q)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询在线设备失败", err)
	}
	devices, err := parseOnlineList(body)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析在线设备失败", err)
	}
	return devices, nil
}

// GetBoundDevices 查询绑定设备
func (s *Service) GetBoundDevices(ctx context.Context, userID string) ([]domain.BoundDevice, error) {
	vpnUser, vpnPass, err := s.resolveVpnCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	body, err := s.vpnSvc.DrComRequest(ctx, vpnUser, vpnPass, "GET", "/Self/service/myMac", nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询绑定设备失败", err)
	}
	devices := parseBoundDevices(body)
	if len(devices) == 0 && !isMyMacPage(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "绑定设备解析失败，请稍后重试")
	}
	return devices, nil
}

// isMyMacPage 判断响应是否为 myMac 页面
func isMyMacPage(body []byte) bool {
	return containsStr(string(body), "我的设备") || containsStr(string(body), "macList")
}

func containsStr(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && indexOfStr(s, sub) >= 0
}

func indexOfStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
