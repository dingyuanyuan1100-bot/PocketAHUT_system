package application

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// DrComAdapter Dr.COM 校园网自助系统适配器。
type DrComAdapter struct {
	vpn VpnSessionManager
}

// NewDrComAdapter 创建 Dr.COM 适配器。
func NewDrComAdapter(vpn VpnSessionManager) *DrComAdapter {
	return &DrComAdapter{vpn: vpn}
}

// LoginDrCom 自动认证登录 Dr.COM 校园网自助系统
func (a *DrComAdapter) LoginDrCom(ctx context.Context, vpnUser, vpnPass string) (map[string]string, error) {
	vpnCookies, err := a.vpn.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}

	idToken, err := a.fetchIdToken(ctx, vpnUser, vpnPass, vpnCookies)
	if err != nil {
		freshCookies, rerr := a.vpn.FreshCookies(ctx, vpnUser, vpnPass)
		if rerr != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 自动登录失败", rerr)
		}
		idToken, err = a.fetchIdToken(ctx, vpnUser, vpnPass, freshCookies)
		if err != nil {
			return nil, err
		}
		vpnCookies = freshCookies
	}

	loginURL := vpncasDomain.BuildVpnURL(vpncasDomain.DrComHost, vpncasDomain.DrComVTokenLoginPath, vpncasDomain.DrComScheme) + "?token=" + idToken
	body, err := a.vpn.Proxy(ctx, VpnProxyRequest{
		VpnUser: vpnUser,
		VpnPass: vpnPass,
		Method:  "GET",
		URL:     loginURL,
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 登录请求失败", err)
	}
	if !isDrComLoggedIn(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "Dr.COM 自动登录失败，token 可能已过期")
	}

	merged := vpnCookies
	if synced := a.vpn.SyncCookies(ctx, vpnUser, vpnPass, merged, vpncasDomain.DrComHost, vpncasDomain.DrComScheme, "/Self/login"); synced != nil {
		merged = mergeCookieMaps(vpnCookies, synced)
	}
	if err := a.vpn.SaveCookiesWithCode(ctx, vpnUser, extSysUserCache.DrComSysCode, merged); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "保存 Dr.COM 会话失败", err)
	}
	return merged, nil
}

// DrComRequest 通过 VPN 代理访问 Dr.COM 业务 API，Dr.COM 会话过期自动重登重试（编排在 Proxy 内）。
func (a *DrComAdapter) DrComRequest(ctx context.Context, vpnUser, vpnPass, method, path string, queryParams url.Values) ([]byte, error) {
	vpnURL := vpncasDomain.BuildVpnURL(vpncasDomain.DrComHost, path, vpncasDomain.DrComScheme)
	if len(queryParams) > 0 {
		vpnURL += "?" + queryParams.Encode()
	}
	body, err := a.vpn.Proxy(ctx, VpnProxyRequest{
		VpnUser:   vpnUser,
		VpnPass:   vpnPass,
		Method:    method,
		URL:       vpnURL,
		Headers:   map[string]string{"X-Requested-With": "XMLHttpRequest", "Accept": "application/json, text/javascript, */*; q=0.01"},
		IsExpired: isDrComLoginPage,
		ReLogin: func(ctx context.Context) (map[string]string, error) {
			return a.LoginDrCom(ctx, vpnUser, vpnPass)
		},
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 请求失败", err)
	}
	return body, nil
}

func (a *DrComAdapter) fetchIdToken(ctx context.Context, vpnUser, vpnPass string, vpnCookies map[string]string) (string, error) {
	casInfo, ok := vpncasDomain.VpnHashMapping["cas"]
	if !ok {
		return "", errors.New("缺少 cas 映射")
	}
	a.vpn.SyncCookies(ctx, vpnUser, vpnPass, vpnCookies, casInfo.Host, casInfo.Protocol, "/cas/login")

	service := url.QueryEscape(vpncasDomain.SuperAppService)
	casURL := buildCasLoginURL(casInfo, service)

	location, err := a.vpn.GetLocation(ctx, vpnCookies, casURL)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "CAS ticket 获取失败", err)
	}
	ticket := extractTicket(location)
	if ticket == "" {
		return "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "CAS 未返回 ticket")
	}
	idToken, err := extractIdToken(ticket)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "解析 idToken 失败", err)
	}
	return idToken, nil
}

// ---------- 工具函数 ----------

func extractTicket(location string) string {
	u, err := url.Parse(location)
	if err != nil {
		return ""
	}
	return u.Query().Get("ticket")
}

func extractIdToken(ticket string) (string, error) {
	parts := strings.Split(ticket, ".")
	if len(parts) < 2 {
		return "", errors.New("ticket 格式非法")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	var claims struct {
		IDToken string `json:"idToken"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", err
	}
	if claims.IDToken == "" {
		return "", errors.New("ticket 中无 idToken")
	}
	return claims.IDToken, nil
}

func isDrComLoggedIn(body []byte) bool {
	return containsAny(body, []byte("已用时长"), []byte("账户余额"), []byte("userName"), []byte("您好"))
}

func isDrComLoginPage(body []byte) bool {
	return containsAny(body, []byte("欢迎登录用户自助服务系统"), []byte("login/verify"), []byte("请输入账号"))
}

func containsAny(body []byte, needles ...[]byte) bool {
	for _, n := range needles {
		if len(n) > 0 && bytes.Contains(body, n) {
			return true
		}
	}
	return false
}
