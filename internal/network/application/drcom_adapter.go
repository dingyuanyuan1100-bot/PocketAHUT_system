package application

import (
	"bytes"
	"context"
	"errors"
	"net/url"

	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/vpncas/cas"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// DrComAdapter Dr.COM 校园网自助系统适配器，封装 Dr.COM 特有的登录与请求编排。
// VPN 会话/代理能力由 vpncas 提供，本适配器不含 VPN 协议语义。
type DrComAdapter struct {
	vpn vpncasApp.VpnSessionManager
	cas *cas.Coordinator
}

// NewDrComAdapter 创建 Dr.COM 适配器。
func NewDrComAdapter(vpn vpncasApp.VpnSessionManager) *DrComAdapter {
	return &DrComAdapter{vpn: vpn, cas: cas.NewCoordinator(vpn)}
}

// LoginDrCom 自动认证登录 Dr.COM 校园网自助系统
func (a *DrComAdapter) LoginDrCom(ctx context.Context, userID, vpnUser, vpnPass string) (map[string]string, error) {
	vpnCookies, err := a.vpn.EnsureSession(ctx, userID, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}

	idToken, err := a.fetchIDTokenWithRelogin(ctx, userID, vpnUser, vpnPass, vpnCookies)
	if err != nil {
		return nil, err
	}

	loginURL := vpncasDomain.BuildVpnURL(vpncasDomain.DrComHost, vpncasDomain.DrComVTokenLoginPath, vpncasDomain.DrComScheme) + "?token=" + idToken
	body, err := a.vpn.Proxy(ctx, vpncasApp.VpnProxyRequest{
		UserID:  userID,
		VpnUser: vpnUser,
		VpnPass: vpnPass,
		Method:  "GET",
		URL:     loginURL,
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 登录请求失败", err)
	}
	if !isDrComLoggedIn(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "Dr.COM 自动登录失败：未返回已登录页面（token 或会话无效）")
	}

	// 深操作：确保 VPN 会话 + 同步 Dr.COM cookie + 按 DrComSysCode 持久化。
	merged, err := a.vpn.LoginAndSync(ctx, vpncasApp.LoginSyncRequest{UserID: userID, VpnUser: vpnUser, VpnPass: vpnPass, SysCode: extSysUserCache.DrComSysCode})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "保存 Dr.COM 会话失败", err)
	}
	return merged, nil
}

// fetchIDTokenWithRelogin 获取 idToken；失败时强制重登 VPN 后重试一次。
func (a *DrComAdapter) fetchIDTokenWithRelogin(ctx context.Context, userID, vpnUser, vpnPass string, vpnCookies map[string]string) (string, error) {
	idToken, err := a.cas.FetchIDToken(ctx, a, userID, vpnUser, vpnPass, vpnCookies)
	if err == nil {
		return idToken, nil
	}
	freshCookies, rerr := a.vpn.FreshCookies(ctx, userID, vpnUser, vpnPass)
	if rerr != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 自动登录失败", rerr)
	}
	idToken, err = a.cas.FetchIDToken(ctx, a, userID, vpnUser, vpnPass, freshCookies)
	if err != nil {
		return "", err
	}
	return idToken, nil
}

// drComRequest 通过 VPN 代理访问 Dr.COM 业务 API。mutation 由调用方按
// 业务语义声明，不能从 HTTP method 推断（Dr.COM 的离线 mutation 使用 GET）。
func (a *DrComAdapter) drComRequest(ctx context.Context, userID, vpnUser, vpnPass, method, path string, queryParams url.Values, mutation bool) ([]byte, error) {
	vpnURL := vpncasDomain.BuildVpnURL(vpncasDomain.DrComHost, path, vpncasDomain.DrComScheme)
	if len(queryParams) > 0 {
		vpnURL += "?" + queryParams.Encode()
	}
	body, err := a.vpn.Proxy(ctx, vpncasApp.VpnProxyRequest{
		UserID:    userID,
		VpnUser:   vpnUser,
		VpnPass:   vpnPass,
		Method:    method,
		URL:       vpnURL,
		Headers:   map[string]string{"X-Requested-With": "XMLHttpRequest", "Accept": "application/json, text/javascript, */*; q=0.01"},
		Mutation:  mutation,
		IsExpired: isDrComLoginPage,
		ReLogin: func(ctx context.Context) (map[string]string, error) {
			return a.LoginDrCom(ctx, userID, vpnUser, vpnPass)
		},
	})
	if err != nil {
		// NOT_BOUND 错误直接透传（EnsureSession 无凭证时返回）
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		if mutation {
			return nil, apperror.WrapUpstreamOutcome("Dr.COM 请求失败", err)
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 请求失败", err)
	}
	return body, nil
}

// DrComRequest performs a read/non-mutating Dr.COM request.
func (a *DrComAdapter) DrComRequest(ctx context.Context, userID, vpnUser, vpnPass, method, path string, queryParams url.Values) ([]byte, error) {
	return a.drComRequest(ctx, userID, vpnUser, vpnPass, method, path, queryParams, false)
}

// DrComMutationRequest performs a semantically mutating Dr.COM request. The
// upstream may still use GET; mutation intent is explicit rather than inferred.
func (a *DrComAdapter) DrComMutationRequest(ctx context.Context, userID, vpnUser, vpnPass, method, path string, queryParams url.Values) ([]byte, error) {
	return a.drComRequest(ctx, userID, vpnUser, vpnPass, method, path, queryParams, true)
}

// Proxy implements cas.ProxyCaller for DrComAdapter.
func (a *DrComAdapter) Proxy(ctx context.Context, req cas.ProxyRequest) ([]byte, error) {
	return a.vpn.Proxy(ctx, vpncasApp.VpnProxyRequest{
		UserID:  req.UserID,
		VpnUser: req.VpnUser,
		VpnPass: req.VpnPass,
		Method:  req.Method,
		URL:     req.URL,
	})
}

// ---------- 工具函数 ----------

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
