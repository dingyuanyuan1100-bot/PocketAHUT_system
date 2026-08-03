package application

import (
	"bytes"
	"context"
	"maps"
	"time"

	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/backoff"
	"github.com/domye/campus/pkg/logger"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// Proxy 通过 VPN 代理请求，遇登录页/session 过期自动重登重试（首次不等待，重试指数退避）
func (s *Service) Proxy(ctx context.Context, req VpnProxyRequest) ([]byte, error) {
	for i := range 5 {
		if i > 0 {
			// 重试退避: 200ms → 400ms → 800ms → 1.6s，首次请求不等待
			time.Sleep(backoff.ExponentialBackoff(200*time.Millisecond, i-1))
		}
		vpnCookies, err := s.EnsureSession(ctx, req.VpnUser, req.VpnPass)
		if err != nil {
			return nil, err
		}

		body, err := s.vpnClient.ProxyRequest(ctx, req.Method, req.URL, vpnCookies, req.FormBody, req.Headers)
		if err != nil {
			return nil, err
		}

		// VPN 会话失效：清凭证后下轮 EnsureSession 自动重登
		if vpncasParser.IsVpnLoginPage(body) {
			if err := s.sysCredRepo.Delete(ctx, req.VpnUser, extSysUserCache.VpnCasSysCode); err != nil {
				logger.SysError("清除过期 VPN 凭证失败: " + err.Error())
			}
			continue
		}

		// jwxt 侧 session 过期：直接 SSO/表单重登并合并新会话
		if req.IsExpired != nil && req.IsExpired(body) {
			freshCookies, err := s.loginVPNWithCreds(ctx, req.LoginAccount, req.LoginPassword, req.VpnUser, req.VpnPass)
			if err != nil {
				return nil, err
			}
			maps.Copy(vpnCookies, freshCookies)
			continue
		}

		return body, nil
	}
	return nil, apperror.NewAppError(apperror.ErrCodeUnauthorized, "登录凭证异常，请重新绑定教务系统")
}

// IsJwxtSessionExpired 检查 jwxt 响应是否表示 session 过期（供 jwxt 传入 Proxy.IsExpired）
func IsJwxtSessionExpired(body []byte) bool {
	return bytes.Contains(body, []byte("<title>登录</title>")) ||
		bytes.Contains(body, []byte("LoginToXk")) ||
		bytes.Contains(body, []byte("请先登录系统"))
}
