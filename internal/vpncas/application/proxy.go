package application

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
)

// ProxyRequest 通过 VPN 代理请求内部系统（按需解析 DB 凭证，session 有效时不查 DB）
func (s *Service) ProxyRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody, headers map[string]string) ([]byte, error) {
	info, ok := vpncasDomain.VpnHashMapping[system]
	if !ok {
		return nil, fmt.Errorf("未知的系统标识: %s", system)
	}

	sysUserAccount, password, err := s.resolveCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	cookies, err := s.ensureSession(ctx, sysUserAccount, password)
	if err != nil {
		return nil, fmt.Errorf("VPN 未登录: %w", err)
	}

	// Cookie 同步
	if syncCookies := s.cookieSyncWithCookies(ctx, sysUserAccount, password, cookies, info.Host, info.Protocol, "/"); syncCookies != nil {
		for k, v := range syncCookies {
			cookies[k] = v
		}
	}

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	vpnURL := fmt.Sprintf("%s/%s/%s%s", client.VpnCasBaseURL, info.Protocol, info.Hash, path)
	if len(queryParams) > 0 {
		params := url.Values{}
		for k, v := range queryParams {
			params.Set(k, v)
		}
		vpnURL += "?" + params.Encode()
	}

	body, err := s.vpnClient.ProxyRequest(ctx, method, vpnURL, cookies, formBody, headers)
	if err != nil {
		return nil, err
	}

	// 检测登录页，重连重试
	if client.IsVpnLoginPage(body) {
		common.SysLog(fmt.Sprintf("[VPN] 检测到登录页(system=%s, user=%s)，自动重连", system, sysUserAccount))

		sysUserAccount, password, _ = s.resolveCreds(ctx, userID)
		if err := s.reLogin(ctx, sysUserAccount, password); err != nil {
			return nil, fmt.Errorf("VPN 重新登录失败: %w", err)
		}

		cookies, _ = s.loadCookies(ctx, sysUserAccount)
		if syncCookies := s.cookieSyncWithCookies(ctx, sysUserAccount, password, cookies, info.Host, info.Protocol, "/"); syncCookies != nil {
			for k, v := range syncCookies {
				cookies[k] = v
			}
		}

		body, err = s.vpnClient.ProxyRequest(ctx, method, vpnURL, cookies, formBody, headers)
		if err != nil {
			return nil, err
		}
		if client.IsVpnLoginPage(body) {
			return nil, fmt.Errorf("VPN 会话持续过期，请重新绑定")
		}
	}

	return body, nil
}

// DownloadFile 通过 VPN 下载文件并返回原始字节（用于图片转 base64 等）
func (s *Service) DownloadFile(ctx context.Context, fileURL, userID string) ([]byte, error) {
	sysUserAccount, password, err := s.resolveCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	cookies, err := s.ensureSession(ctx, sysUserAccount, password)
	if err != nil {
		return nil, fmt.Errorf("VPN 未登录: %w", err)
	}

	body, err := s.vpnClient.ProxyRequest(ctx, "GET", fileURL, cookies, nil, nil)
	if err != nil {
		return nil, err
	}

	// 检测登录页，重试一次
	if client.IsVpnLoginPage(body) {
		if err := s.reLogin(ctx, sysUserAccount, password); err != nil {
			return nil, fmt.Errorf("重新登录失败: %w", err)
		}
		cookies, _ = s.loadCookies(ctx, sysUserAccount)
		body, err = s.vpnClient.ProxyRequest(ctx, "GET", fileURL, cookies, nil, nil)
		if err != nil {
			return nil, err
		}
	}

	return body, nil
}
