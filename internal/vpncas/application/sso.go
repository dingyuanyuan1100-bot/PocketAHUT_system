package application

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/domye/campus/internal/client"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
)

// loginViaSSO 通过 VPN CAS 会话自动登录 jwxt
// 原理：VPN 网关对 cas.ahut.edu.cn 的 CAS 登录请求已具备认证会话，
// 直接访问 cas.ahut.edu.cn/cas/login?service=jwxt...sso.jsp 即可触发
// CAS → jwxt 的 SSO 自动登录（无需 sso.jsp、无需 jwxt 密码、无需 JSESSIONID 显式获取）。
// 顺序必须为：TriggerSession（初始化上游）→ cas.ahut.edu.cn/cas/login（触发 SSO）
func (s *Service) loginViaSSO(ctx context.Context, vpnUser, vpnPass string, vpnCookies map[string]string) (map[string]string, error) {
	vpnClient := s.vpnClient

	// 1. 初始化 jwxt 上游会话
	s.cookieSyncWithCookies(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")

	// 2. 访问 cas.ahut.edu.cn/cas/login 触发 CAS→jwxt SSO 自动登录
	casInfo, ok := vpncasDomain.VpnHashMapping["casSSO"]
	if !ok {
		return nil, errors.New("缺少 casSSO 映射")
	}
	service := url.QueryEscape(vpncasDomain.SsoServicePath)
	casURL := fmt.Sprintf("%s/%s/%s%s?service=%s", client.VpnCasBaseURL, casInfo.Protocol, casInfo.Hash, vpncasDomain.SsoLoginPath, service)
	body, err := vpnClient.ProxyRequest(ctx, "GET", casURL, vpnCookies, nil, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "SSO 触发请求失败", err)
	}

	// 3. 校验 SSO 是否成功：响应应为已登录的 jwxt 页面（含主框架特征）
	if !isJwxtLoggedInBody(body) {
		return nil, errors.New("SSO 自动登录未生效")
	}

	// 4. 通过 cookie 同步通道取回会话（尽力而为，部分场景下 VPN 网关自动注入会话）
	postAuthCookies := s.cookieSyncWithCookies(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")

	return mergeCookieMaps(vpnCookies, postAuthCookies), nil
}

// isJwxtLoggedInBody 判断 SSO 响应是否为已登录的 jwxt 页面
func isJwxtLoggedInBody(body []byte) bool {
	s := string(body)
	// 已登录主框架特征：包含用户主菜单/iframe xsMain，且不是登录页
	return (strings.Contains(s, "xsMain.jsp") || strings.Contains(s, "xsMain_new.jsp") ||
		strings.Contains(s, "教学一体化服务平台")) &&
		!strings.Contains(s, "<title>登录</title>")
}
