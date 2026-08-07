package application

import (
	"context"
	"fmt"
	"maps"
	"net/url"
	"strings"

	"github.com/domye/campus/internal/client"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// loginViaForm 通过 VPN 提交教务系统登录表单（LoginToXk），SSO 不可用时的回退路径
func (s *Service) loginViaForm(ctx context.Context, sysUserAccount, password, vpnUser, vpnPass string, vpnCookies map[string]string) (map[string]string, error) {
	vpnClient := s.vpnClient

	preAuthCookies := s.cookieSync(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/", false)
	// preAuthCookies 是 best-effort: VPN 重新登录后上游 jar 为空，无 JSESSIONID 属于正常
	// JSESSIONID 会通过登录 POST 后的 postAuthCookies 获取

	// 通过 VPN 提交教务系统登录表单
	loginBody, err := vpnClient.ProxyRequest(ctx, "POST",
		buildJwxtVPNURL(vpncasDomain.LoginToXkPath, nil), vpnCookies,
		map[string]string{
			"userAccount": sysUserAccount, "userPassword": "",
			"encoded": client.BuildEncoded(sysUserAccount, password),
			"pwdstr1": "", "pwdstr2": "",
		}, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "登录请求失败", err)
	}

	// VPN 会话过期时清除缓存后重试
	if vpncasParser.IsVpnLoginPage(loginBody) {
		if err := s.sysCredRepo.Delete(ctx, vpnUser, extSysUserCache.VpnCasSysCode); err != nil {
			logger.SysError("清除过期 VPN 凭证失败: " + err.Error())
		}
		if vpnCookies, err = s.EnsureSession(ctx, vpnUser, vpnPass); err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园重新登录失败", err)
		}
		loginBody, err = vpnClient.ProxyRequest(ctx, "POST",
			buildJwxtVPNURL(vpncasDomain.LoginToXkPath, nil), vpnCookies,
			map[string]string{
				"userAccount": sysUserAccount, "userPassword": "",
				"encoded": client.BuildEncoded(sysUserAccount, password),
				"pwdstr1": "", "pwdstr2": "",
			}, nil)
		if err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "重试登录失败", err)
		}
	}

	// 验证登录结果
	bodyStr := string(loginBody)
	if strings.Contains(bodyStr, "<title>登录</title>") && !strings.Contains(bodyStr, "xsMain.jsp") {
		return nil, apperror.NewAppError(apperror.ErrCodeLoginFailed, "教务系统登录失败，请检查密码")
	}

	// 获取登录后的 session（force=true 强制同步，不能命中 preAuth 的缓存）
	postAuthCookies := s.cookieSync(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/", true)

	return mergeCookieMaps(vpnCookies, preAuthCookies, postAuthCookies), nil
}

// buildJwxtVPNURL 构建 jwxt 的 VPN 代理 URL（补充 /jsxsd 前缀 + 查询参数）
func buildJwxtVPNURL(path string, params map[string]string) string {
	info, ok := vpncasDomain.VpnHashMapping["jwxt"]
	if !ok {
		return ""
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if !strings.HasPrefix(path, "/jsxsd") {
		path = "/jsxsd" + path
	}
	u := fmt.Sprintf("%s/%s/%s%s", client.VpnCasBaseURL, info.Protocol, info.Hash, path)
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		u += "?" + q.Encode()
	}
	return u
}

// mergeCookieMaps 合并多个 cookie map（后者覆盖前者）
func mergeCookieMaps(srcMaps ...map[string]string) map[string]string {
	total := 0
	for _, m := range srcMaps {
		total += len(m)
	}
	r := make(map[string]string, total)
	for _, m := range srcMaps {
		maps.Copy(r, m)
	}
	return r
}
