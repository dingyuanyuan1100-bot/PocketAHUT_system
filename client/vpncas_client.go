package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
)

// VpnCasBaseURL VPN 网关地址
const VpnCasBaseURL = "https://vpncas.ahut.edu.cn"

// ErrCaptchaRequired 验证码已启用，需要在浏览器中完成登录
var ErrCaptchaRequired = errors.New("验证码已启用，请在浏览器中完成登录")

// 包级编译正则，避免每次调用重复编译
var (
	executionRe  = regexp.MustCompile(`name="execution"\s+value="([^"]+)"`)
	loginErrJSRe = regexp.MustCompile(`errors\s*=\s*\["([^"]+)"\]`)
	loginErrHTMLPatterns = []*regexp.Regexp{
		regexp.MustCompile(`class="errors"[^>]*>([^<]+)`),
		regexp.MustCompile(`id="errormsg"[^>]*>([^<]+)`),
		regexp.MustCompile(`<span[^>]*id="msg"[^>]*>([^<]+)`),
		regexp.MustCompile(`<b>([^<]*(?:账号|密码|验证码|错误|失败)[^<]*)<`),
	}
)

// VpnUpstreamIPDefault 默认 VPN 上游 IP（配置化入口）
var VpnUpstreamIPDefault = "10.83.0.3"

// SetVpnUpstreamIP 设置默认 VPN 上游 IP（可在初始化时覆盖）
func SetVpnUpstreamIP(ip string) {
	if ip != "" {
		VpnUpstreamIPDefault = ip
	}
}

// VpnCasClient VPN 网关 HTTP 客户端，只负责请求发送，不负责业务编排
type VpnCasClient struct {
	httpClient *resty.Client
	transport  *http.Transport
	proxyURL   string
}

// NewVpnCasClient 创建 VPN 网关客户端
func NewVpnCasClient(transport *http.Transport, proxyURL string) *VpnCasClient {
	client := resty.New().
		SetTimeout(30 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{"User-Agent": constants.UA})

	httputil.SetProxyFromEnv(client, proxyURL)

	return &VpnCasClient{
		httpClient: client,
		transport:  transport,
		proxyURL:   proxyURL,
	}
}

// ---------- 公开方法（HTTP 协议交互） ----------

// LoginFlow 执行 CAS 登录流程，返回登录成功的 cookies（不含 Redis 持久化）
func (c *VpnCasClient) LoginFlow(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	u, _ := url.Parse(VpnCasBaseURL)

	jar.SetCookies(u, []*http.Cookie{
		{Name: "show_vpn", Value: "0"},
		{Name: "show_faq", Value: "0"},
		{Name: "heartbeat", Value: "1"},
		{Name: "refresh", Value: "1"},
	})

	execution, err := c.getLoginPage(ctx, jar)
	if err != nil {
		return nil, err
	}

	if err := c.submitLogin(ctx, jar, sysUserAccount, password, execution); err != nil {
		return nil, err
	}

	// 确保 wrdvpn_upstream_ip 存在
	hasUpstream := false
	for _, cookie := range jar.Cookies(u) {
		if cookie.Name == "wrdvpn_upstream_ip" && cookie.Value != "" {
			hasUpstream = true
			break
		}
	}
	if !hasUpstream {
		jar.SetCookies(u, []*http.Cookie{
			{Name: "wrdvpn_upstream_ip", Value: VpnUpstreamIPDefault},
		})
	}

	cookies := make(map[string]string, len(jar.Cookies(u)))
	for _, cookie := range jar.Cookies(u) {
		cookies[cookie.Name] = cookie.Value
	}
	if !HasVpnTicket(cookies) {
		return nil, errors.New("登录成功但未获取到 VPN ticket cookie")
	}
	return cookies, nil
}

// CookieSyncRequest 执行一次 Cookie 同步 HTTP 请求，返回原始响应体
func (c *VpnCasClient) CookieSyncRequest(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
	req := c.httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	req.SetHeader("Referer", VpnCasBaseURL+"/")

	resp, err := req.SetQueryParams(map[string]string{
		"method":        "get",
		"host":          host,
		"scheme":        scheme,
		"path":          path,
		"vpn_timestamp": fmt.Sprintf("%d", time.Now().UnixMilli()),
	}).Get(VpnCasBaseURL + "/wengine-vpn/cookie")
	if err != nil {
		return nil, fmt.Errorf("Cookie 同步请求失败: %w", err)
	}
	return resp.Body(), nil
}

// ProxyRequest 执行一次 VPN 代理请求（不含会话管理和重试）
func (c *VpnCasClient) ProxyRequest(ctx context.Context, method, vpnURL string, cookies map[string]string, formBody, headers map[string]string) ([]byte, error) {
	return proxyRequestWithClient(c.httpClient, ctx, method, vpnURL, cookies, formBody, headers)
}

// proxyRequestWithClient 使用指定的 resty 客户端执行 VPN 代理请求，供自定义超时场景复用。
func proxyRequestWithClient(httpClient *resty.Client, ctx context.Context, method, vpnURL string, cookies map[string]string, formBody, headers map[string]string) ([]byte, error) {
	req := httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}

	ref := VpnCasBaseURL + "/"
	if strings.HasPrefix(vpnURL, VpnCasBaseURL+"/") {
		rest := vpnURL[len(VpnCasBaseURL)+1:]
		if parts := strings.SplitN(rest, "/", 3); len(parts) >= 2 {
			ref = VpnCasBaseURL + "/" + parts[0] + "/" + parts[1] + "/"
		}
	}
	req.SetHeader("Referer", ref)

	for k, v := range headers {
		req.SetHeader(k, v)
	}

	var resp *resty.Response
	var err error

	switch strings.ToUpper(method) {
	case "GET":
		resp, err = req.Get(vpnURL)
	case "POST":
		form := url.Values{}
		for k, v := range formBody {
			form.Set(k, v)
		}
		req.SetHeader("Content-Type", "application/x-www-form-urlencoded")
		resp, err = req.SetBody(form.Encode()).Post(vpnURL)
	default:
		return nil, fmt.Errorf("不支持的请求方法: %s", method)
	}
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	return resp.Body(), nil
}

// ProxyRequestTimeout 使用自定义超时执行 VPN 代理请求，适用于上游响应较慢的场景。
func (c *VpnCasClient) ProxyRequestTimeout(ctx context.Context, method, vpnURL string, cookies map[string]string, formBody, headers map[string]string, timeout time.Duration) ([]byte, error) {
	timeoutClient := resty.New().
		SetTimeout(timeout).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{"User-Agent": constants.UA})
	httputil.SetProxyFromEnv(timeoutClient, c.proxyURL)
	return proxyRequestWithClient(timeoutClient, ctx, method, vpnURL, cookies, formBody, headers)
}

// TriggerSession 触发目标系统的 VPN 会话初始化
func (c *VpnCasClient) TriggerSession(ctx context.Context, cookies map[string]string, host, scheme string) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	hash := vpncasDomain.DomainToVpnHash(host)
	triggerURL := fmt.Sprintf("%s/%s/%s/", VpnCasBaseURL, scheme, hash)

	req := c.httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	req.SetHeader("Referer", VpnCasBaseURL + "/")

	if _, err := req.Get(triggerURL); err != nil {
		common.SysLog(fmt.Sprintf("[VPN] 触发会话初始化失败 %s/%s: %v", scheme, hash, err))
	}
}

// ---------- 工具函数 ----------

// BuildVPNURL 根据系统标识和内部路径构建 VPN 代理 URL
func (c *VpnCasClient) BuildVPNURL(system, internalPath string) (string, error) {
	info, ok := vpncasDomain.VpnHashMapping[system]
	if !ok {
		return "", fmt.Errorf("未知的系统标识: %s", system)
	}
	if !strings.HasPrefix(internalPath, "/") {
		internalPath = "/" + internalPath
	}
	return fmt.Sprintf("%s/%s/%s%s", VpnCasBaseURL, info.Protocol, info.Hash, internalPath), nil
}

// GetVpnBaseURL 返回 VPN 网关基础地址
func (c *VpnCasClient) GetVpnBaseURL() string {
	return VpnCasBaseURL
}

// HasVpnTicket 检查 cookies 中是否包含有效的 VPN ticket
func HasVpnTicket(cookies map[string]string) bool {
	for name := range cookies {
		if strings.Contains(name, "wengine_vpn_ticket") {
			return true
		}
	}
	return false
}

// IsVpnLoginPage 检查响应是否为 VPN 登录页
func IsVpnLoginPage(body []byte) bool {
	s := string(body)
	return strings.Contains(s, `name="execution"`) &&
		strings.Contains(s, `name="username"`) &&
		strings.Contains(s, `name="password"`)
}

// ParseCookieSyncResponse 解析 Cookie 同步响应 "JSESSIONID=xxx; SERVERID_jwxt=xxx"
func ParseCookieSyncResponse(raw []byte) map[string]string {
	result := make(map[string]string)
	if len(raw) == 0 {
		return result
	}
	for _, part := range strings.Split(string(raw), ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			result[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	return result
}

// ---------- CAS 登录流程（内部） ----------

func (c *VpnCasClient) getLoginPage(ctx context.Context, jar *cookiejar.Jar) (string, error) {
	casHash := vpncasDomain.VpnHashMapping["cas"].Hash
	serviceURL := url.QueryEscape("https://vpncas.ahut.edu.cn/login?cas_login=true")
	path := fmt.Sprintf("/https/%s/cas/login?service=%s", casHash, serviceURL)

	loginClient := resty.New().
		SetCookieJar(jar).
		SetTransport(c.transport).
		SetTimeout(30 * time.Second).
		SetHeaders(map[string]string{"User-Agent": constants.UA})
	httputil.SetProxyFromEnv(loginClient, c.proxyURL)
	loginClient.SetRedirectPolicy(resty.FlexibleRedirectPolicy(10))

	resp, err := loginClient.R().
		SetContext(ctx).
		SetHeader("Referer", VpnCasBaseURL+"/").
		Get(VpnCasBaseURL + path)
	if err != nil {
		return "", fmt.Errorf("获取登录页失败: %w", err)
	}

	matches := executionRe.FindStringSubmatch(resp.String())
	if len(matches) < 2 {
		return "", errors.New("无法从登录页提取 execution token")
	}
	return matches[1], nil
}

func (c *VpnCasClient) submitLogin(ctx context.Context, jar *cookiejar.Jar, username, password, execution string) error {
	casHash := vpncasDomain.VpnHashMapping["cas"].Hash
	serviceURL := url.QueryEscape("https://vpncas.ahut.edu.cn/login?cas_login=true")
	loginURL := fmt.Sprintf("%s/https/%s/cas/login?service=%s", VpnCasBaseURL, casHash, serviceURL)

	noFollow := &http.Client{
		Timeout:   30 * time.Second,
		Jar:       jar,
		Transport: c.transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	formData := url.Values{
		"username":    {username},
		"password":    {password},
		"execution":   {execution},
		"_eventId":    {"submit"},
		"geolocation": {""},
		"rememberMe":  {"true"},
		"currentMenu": {"1"},
		"failN":       {"0"},
		"fpVisitorId": {"go_" + fmt.Sprintf("%d", time.Now().UnixNano())},
	}

	req, err := http.NewRequestWithContext(ctx, "POST", loginURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return fmt.Errorf("创建登录请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", constants.UA)
	req.Header.Set("Referer", loginURL)
	req.Header.Set("Origin", VpnCasBaseURL)

	resp, err := noFollow.Do(req)
	if err != nil {
		return fmt.Errorf("登录请求失败: %w", err)
	}
	defer resp.Body.Close()

	location := resp.Header.Get("Location")
	if !strings.Contains(location, "ticket=") {
		body, _ := io.ReadAll(resp.Body)

		// 检查是否因为验证码导致失败
		if isCaptchaVisible(body) {
			return ErrCaptchaRequired
		}

		if msg := extractLoginError(body); msg != "" {
			return fmt.Errorf("CAS 登录失败: %s", msg)
		}
		return errors.New("CAS 登录失败，请检查账号密码")
	}

	follow := &http.Client{
		Timeout:   30 * time.Second,
		Jar:       jar,
		Transport: c.transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("重定向次数过多")
			}
			return nil
		},
	}

	reqURL := location
	if strings.HasPrefix(location, "/") {
		reqURL = VpnCasBaseURL + location
	}

	followResp, err := follow.Get(reqURL)
	if err != nil {
		return fmt.Errorf("登录重定向链失败: %w", err)
	}
	followResp.Body.Close()

	u, _ := url.Parse(VpnCasBaseURL)
	if !HasVpnTicket(cookieMap(jar.Cookies(u))) {
		return errors.New("登录成功但未获取到 VPN ticket cookie")
	}
	return nil
}

func cookieMap(cookies []*http.Cookie) map[string]string {
	m := make(map[string]string, len(cookies))
	for _, c := range cookies {
		m[c.Name] = c.Value
	}
	return m
}

func extractLoginError(body []byte) string {
	s := string(body)

	// 1) JavaScript errors 数组（CAS 实际格式）：errors = ["..."]
	if matches := loginErrJSRe.FindStringSubmatch(s); len(matches) >= 2 {
		if msg := strings.TrimSpace(matches[1]); msg != "" {
			return msg
		}
	}

	// 2) HTML 元素格式（保留向后兼容）
	for _, re := range loginErrHTMLPatterns {
		if matches := re.FindStringSubmatch(s); len(matches) >= 2 {
			if msg := strings.TrimSpace(matches[1]); msg != "" {
				return msg
			}
		}
	}
	return ""
}

// isCaptchaVisible 检查登录页面中验证码区域是否可见（非 display:none）
func isCaptchaVisible(body []byte) bool {
	s := string(body)
	if !strings.Contains(s, `name="captcha"`) {
		return false
	}
	idx := strings.Index(s, `id="captchaDiv"`)
	if idx < 0 {
		return false
	}
	end := idx + 300
	if end > len(s) {
		end = len(s)
	}
	chunk := s[idx:end]
	return strings.Contains(chunk, `src`) && !strings.Contains(chunk, `display: none`)
}
