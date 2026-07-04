package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/model"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
)

type JwxtClient struct {
	httpClient *resty.Client
	transport  *http.Transport
	vpnClient  *VpnCasClient // nil 表示直连模式
}

// vpnUserKey 内部标记，cookies 中传递 VPN 用户名给 DoRequest
const vpnUserKey = "__vpn_user__"

// JwxtProxyURL 返回 jwxt 在 VPN 代理下的完整 URL
func JwxtProxyURL(path string) string {
	const jwxtHash = "77726476706e69737468656265737421fae05988693160456a468ca88d1b203b"
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if !strings.HasPrefix(path, "/jsxsd") {
		path = "/jsxsd" + path
	}
	return fmt.Sprintf("https://vpncas.ahut.edu.cn/http/%s%s", jwxtHash, path)
}

func NewJwxtClient(transport *http.Transport) *JwxtClient {
	httpClient := resty.New().
		SetBaseURL(common.JwxtBaseURL).
		SetTimeout(15 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{
			"User-Agent":   common.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		}).
		SetTransport(transport)
	common.SetProxyFromEnv(httpClient)

	c := &JwxtClient{
		httpClient: httpClient,
		transport:  transport,
	}
	if config.JwxtVpnEnabled() {
		c.vpnClient = NewVpnCasClient(transport)
	}
	return c
}

// ---------- JwxtGateway 实现 ----------

// JwxtLogin 教务系统登录。直连或 VPN 由 c.vpnClient 决定。
func (c *JwxtClient) JwxtLogin(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	if c.vpnClient == nil {
		return c.loginDirect(ctx, sysUserAccount, password)
	}
	return c.loginViaVPN(ctx, sysUserAccount, password)
}

// resolveVPNCreds 查找教务系统用户名对应的 VPN 凭证
func (c *JwxtClient) resolveVPNCreds(ctx context.Context, sysUserAccount string) (string, string, error) {
	var vpnUser model.SysUser
	err := model.GetDB().WithContext(ctx).
		Where("username = ? AND sys_code = ?", sysUserAccount, common.VpnCasSysCode).
		First(&vpnUser).Error
	if err != nil {
		return "", "", fmt.Errorf("VPN 未绑定: %w", err)
	}
	return vpnUser.Username, vpnUser.Password, nil
}

// loginViaVPN 通过 VPN CAS 代理完成教务系统登录
func (c *JwxtClient) loginViaVPN(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	vpnUser, vpnPass, err := c.resolveVPNCreds(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}

	vpnCookies, err := c.vpnClient.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, fmt.Errorf("VPN 登录失败: %w", err)
	}

	preAuthCookies := c.vpnClient.CookieSync(ctx, vpnCookies, "jwxt.ahut.edu.cn", "http", vpnUser, vpnPass)
	if preAuthCookies == nil || preAuthCookies["JSESSIONID"] == "" {
		return nil, errors.New("VPN Cookie 同步失败")
	}

	// 通过 VPN 提交教务系统登录表单
	loginBody, err := c.vpnClient.ProxyRequest(ctx, "POST",
		JwxtProxyURL("/jsxsd/xk/LoginToXk"), vpnCookies,
		map[string]string{
			"userAccount": sysUserAccount, "userPassword": "",
			"encoded": BuildEncoded(sysUserAccount, password),
			"pwdstr1": "", "pwdstr2": "",
		}, nil)
	if err != nil {
		return nil, fmt.Errorf("登录请求失败: %w", err)
	}

	// VPN 会话过期时清除缓存后重试
	if IsVpnLoginPage(loginBody) {
		_ = common.DeleteSysCredential(ctx, vpnUser, common.VpnCasSysCode)
		if vpnCookies, err = c.vpnClient.EnsureSession(ctx, vpnUser, vpnPass); err != nil {
			return nil, fmt.Errorf("VPN 重新登录失败: %w", err)
		}
		loginBody, err = c.vpnClient.ProxyRequest(ctx, "POST",
			JwxtProxyURL("/jsxsd/xk/LoginToXk"), vpnCookies,
			map[string]string{
				"userAccount": sysUserAccount, "userPassword": "",
				"encoded": BuildEncoded(sysUserAccount, password),
				"pwdstr1": "", "pwdstr2": "",
			}, nil)
		if err != nil {
			return nil, fmt.Errorf("重试登录失败: %w", err)
		}
	}

	// 验证登录结果
	bodyStr := string(loginBody)
	if strings.Contains(bodyStr, "<title>登录</title>") && !strings.Contains(bodyStr, "xsMain.jsp") {
		return nil, errors.New("教务系统登录失败，请检查密码")
	}

	// 获取登录后的 session
	postAuthCookies := c.vpnClient.CookieSync(ctx, vpnCookies, "jwxt.ahut.edu.cn", "http", vpnUser, vpnPass)

	// 合并所有 cookies
	result := mergeCookieMaps(vpnCookies, preAuthCookies, postAuthCookies)
	result[vpnUserKey] = vpnUser
	return result, nil
}

// mergeCookieMaps 合并多个 cookie map（后者覆盖前者）
func mergeCookieMaps(maps ...map[string]string) map[string]string {
	total := 0
	for _, m := range maps {
		total += len(m)
	}
	r := make(map[string]string, total)
	for _, m := range maps {
		for k, v := range m {
			r[k] = v
		}
	}
	return r
}

func (c *JwxtClient) DoRequest(ctx context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
	if c.vpnClient == nil {
		return c.doDirect(ctx, cookies, method, path, params)
	}

	// 用 vpncas Redis 条目中的最新值覆盖参数中可能过期的 VPN cookies
	if vpnUser, ok := cookies[vpnUserKey]; ok {
		if latest, err := loadVpnCookies(ctx, vpnUser); err == nil && HasValidTicket(latest) {
			for k, v := range latest {
				if isVpnCookieKey(k) {
					cookies[k] = v
				}
			}
		} else {
			// vpncas 条目不可用，触发上层重试
			return []byte("<html><title>登录</title></html>"), "", nil
		}
	}

	vpnURL := JwxtProxyURL(path)
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		vpnURL += "?" + q.Encode()
	}

	body, err := c.vpnClient.ProxyRequest(ctx, method, vpnURL, cookies, nil, nil)
	if err != nil {
		return nil, "", err
	}

	if len(body) == 0 || IsVpnLoginPage(body) {
		if vpnUser, ok := cookies[vpnUserKey]; ok {
			_ = common.DeleteSysCredential(ctx, vpnUser, common.VpnCasSysCode)
		}
	}
	return body, "", nil
}

func (c *JwxtClient) Logout(ctx context.Context, cookies map[string]string) error {
	if c.vpnClient == nil {
		req := c.httpClient.R().SetContext(ctx)
		for name, value := range cookies {
			req.SetCookie(&http.Cookie{Name: name, Value: value})
		}
		_, err := req.Get("/logout")
		return err
	}
	_, err := c.vpnClient.ProxyRequest(ctx, "GET", JwxtProxyURL("/logout"), cookies, nil, nil)
	return err
}

// ---------- 直连模式 ----------

func (c *JwxtClient) loginDirect(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	encoded := BuildEncoded(sysUserAccount, password)
	formData := url.Values{
		"userAccount":  {sysUserAccount},
		"userPassword": {""},
		"encoded":      {encoded},
		"pwdstr1":      {""},
		"pwdstr2":      {""},
	}

	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	loginClient := resty.New().
		SetBaseURL(common.JwxtBaseURL).SetTimeout(15 * time.Second).SetCookieJar(jar).
		SetTransport(c.transport).
		SetHeaders(map[string]string{"User-Agent": common.UA, "Content-Type": "application/x-www-form-urlencoded"})
	common.SetProxyFromEnv(loginClient)

	var sessionID string
	for attempt := 0; attempt < 2; attempt++ {
		resp, err := loginClient.R().
			SetHeader("Content-Type", "application/x-www-form-urlencoded").
			SetBody(formData.Encode()).
			Post(common.JwxtLoginURL)
		if err != nil {
			return nil, fmt.Errorf("登录失败: %w", err)
		}

		bodyStr := string(resp.Body())
		if strings.Contains(bodyStr, "<title>登录</title>") {
			if attempt == 0 {
				time.Sleep(time.Second)
				continue
			}
			return nil, errors.New("多次登录失败")
		}

		if strings.Contains(resp.RawResponse.Request.URL.String(), "xsMain.jsp") {
			baseURL, _ := url.Parse(common.JwxtBaseURL)
			for _, cookie := range jar.Cookies(baseURL) {
				if cookie.Name == "JSESSIONID" {
					sessionID = cookie.Value
					break
				}
			}
			if sessionID != "" {
				break
			}
		}

		if attempt == 0 {
			return nil, fmt.Errorf("登录异常: %d", resp.StatusCode())
		}
	}

	if sessionID == "" {
		return nil, errors.New("未获取到 session")
	}

	baseURL, _ := url.Parse(common.JwxtBaseURL)
	result := make(map[string]string, len(jar.Cookies(baseURL)))
	for _, cookie := range jar.Cookies(baseURL) {
		result[cookie.Name] = cookie.Value
	}
	return result, nil
}

func (c *JwxtClient) doDirect(ctx context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
	req := c.httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	if params != nil {
		req.SetQueryParams(params)
	}

	var resp *resty.Response
	var err error
	switch strings.ToUpper(method) {
	case "GET":
		resp, err = req.Get(path)
	case "POST":
		resp, err = req.Post(path)
	default:
		return nil, "", fmt.Errorf("不支持的请求方法: %s", method)
	}
	if err != nil {
		return nil, "", err
	}

	for _, cookie := range resp.Cookies() {
		if cookie.Name == "JSESSIONID" {
			return resp.Body(), cookie.Value, nil
		}
	}
	return resp.Body(), "", nil
}

// ---------- 工具函数 ----------

func BuildEncoded(sysUserAccount, password string) string {
	return common.Base64Encode(sysUserAccount) + "%%%" + common.Base64Encode(password)
}

func IsSessionExpired(body []byte) bool {
	bodyStr := string(body)
	return strings.Contains(bodyStr, "<title>登录</title>") ||
		strings.Contains(bodyStr, "LoginToXk") ||
		strings.Contains(bodyStr, "请先登录系统")
}
