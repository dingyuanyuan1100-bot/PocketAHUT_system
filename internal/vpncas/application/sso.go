package application

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
)

// loginViaSSO 通过 VPN CAS 会话自动登录 jwxt
func (s *Service) loginViaSSO(ctx context.Context, vpnUser, vpnPass string, vpnCookies map[string]string) (map[string]string, error) {
	vpnClient := s.vpnClient

	// 1. 初始化 jwxt 上游会话
	s.cookieSync(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/", false)

	// 2. 访问 cas.ahut.edu.cn/cas/login 触发 CAS→jwxt SSO 自动登录
	casInfo, ok := vpncasDomain.VpnHashMapping["casSSO"]
	if !ok {
		return nil, errors.New("缺少 casSSO 映射")
	}
	service := url.QueryEscape(vpncasDomain.SsoServicePath)
	casURL := buildCasLoginURL(casInfo, service)
	body, err := vpnClient.ProxyRequest(ctx, "GET", casURL, vpnCookies, nil, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "SSO 触发请求失败", err)
	}

	// 3. 校验 SSO 是否成功：响应应为已登录的 jwxt 页面（含主框架特征）
	if !isJwxtLoggedInBody(body) {
		return nil, errors.New("SSO 自动登录未生效")
	}

	// 4. 通过 cookie 同步通道取回会话（登录后必须强制同步，不能命中第 1 步的 pre-auth 缓存）
	// post-auth 必须强制同步（force=true），不能命中第 1 步的 pre-auth 缓存
	postAuthCookies := s.cookieSync(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/", true)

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

// jwxtAppTokenRe 提取 loginSso 返回 HTML 中内嵌的 HS512 JWT token
// 格式: window.location.href='//jwxtapp.ahut.edu.cn/sjd/#/casLogin?token=JWT&userType=2'
var jwxtAppTokenRe = regexp.MustCompile(`casLogin\?token=([^&'"\s]+)`)

// loginViaJwxtAppSSO 通过 VPN CAS 会话自动登录 jwxtapp 并提取 JWT token
func (s *Service) loginViaJwxtAppSSO(ctx context.Context, vpnCookies map[string]string) (string, error) {
	// 1. cas.paas.ahut.edu.cn（与 casSSO 共享同一 CAS 会话）
	casInfo, ok := vpncasDomain.VpnHashMapping["cas"]
	if !ok {
		return "", errors.New("缺少 cas 映射")
	}
	service := url.QueryEscape(vpncasDomain.JwxtAppSsoPath)
	casURL := buildCasLoginURL(casInfo, service)

	// 2. 触发 CAS → jwxtapp 自动登录（resty 自动跟随 302 到 loginSso）
	body, err := s.vpnClient.ProxyRequest(ctx, "GET", casURL, vpnCookies, nil, nil)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 触发请求失败", err)
	}

	// 3. 提取 token
	m := jwxtAppTokenRe.FindSubmatch(body)
	if len(m) < 2 {
		return "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 未返回 token")
	}
	return string(m[1]), nil
}
