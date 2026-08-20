package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
)


const vpnLocationTimeout = 30 * time.Second

// ErrCaptchaRequired 验证码已启用，需要在浏览器中完成登录
var ErrCaptchaRequired = errors.New("验证码已启用，请在浏览器中完成登录")

// VpnUpstreamIPDefault 默认 VPN 上游 IP（wrdvpn_upstream_ip cookie 兜底值）
const VpnUpstreamIPDefault = "10.83.0.3"

// VpnCasGateway VPN 网关 HTTP 客户端接口。
type VpnCasGateway interface {
	// LoginFlow 执行 CAS 登录流程，返回登录成功的 cookies（不含 Redis 持久化）
	LoginFlow(ctx context.Context, sysUserAccount, password string) (map[string]string, error)
	// CookieSyncRequest 执行一次 Cookie 同步 HTTP 请求，返回原始响应体
	CookieSyncRequest(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error)
	// ProxyRequest 执行一次 VPN 代理请求（不含会话管理和重试）
	ProxyRequest(ctx context.Context, method, vpnURL string, cookies map[string]string, formBody, headers map[string]string) ([]byte, error)
	// TriggerSession 触发目标系统的 VPN 会话初始化
	TriggerSession(ctx context.Context, cookies map[string]string, host, scheme string)
	// GetLocation 执行一次不跟随重定向的 GET，返回响应头 Location（用于 CAS ticket 提取）
	GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error)
}

// 编译期断言：VpnCasClient 实现 VpnCasGateway 接口
var _ VpnCasGateway = (*VpnCasClient)(nil)

// VpnCasClient VPN 网关 HTTP 客户端，只负责请求发送，不负责业务编排
type VpnCasClient struct {
	BaseClient
	locationClient *http.Client
	transport      *http.Transport
	proxyURL       string
}

// NewVpnCasClient 创建 VPN 网关客户端
func NewVpnCasClient(transport *http.Transport, proxyURL string) *VpnCasClient {
	// 主 client 不绑定 transport（连接池默认），transport 仅供登录/302 场景的独立 client 使用。
	client := httputil.NewRestyClient("", nil, proxyURL, map[string]string{"User-Agent": constants.UA})

	return &VpnCasClient{
		BaseClient: NewBaseClient(client),
		locationClient: &http.Client{
			Timeout:       vpnLocationTimeout,
			Transport:     transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
		},
		transport: transport,
		proxyURL:  proxyURL,
	}
}

// ---------- 公开方法（HTTP 协议交互） ----------

// LoginFlow 执行 CAS 登录流程，返回登录成功的 cookies（不含 Redis 持久化）
func (c *VpnCasClient) LoginFlow(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	u, _ := url.Parse(vpncasDomain.VpnCasBaseURL)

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
	if !vpncasParser.HasVpnTicket(cookies) {
		return nil, errors.New("登录成功但未获取到智慧校园 ticket cookie")
	}
	return cookies, nil
}

// CookieSyncRequest 执行一次 Cookie 同步 HTTP 请求，返回原始响应体
func (c *VpnCasClient) CookieSyncRequest(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
	req := c.NewRequest(ctx,
		WithCookies(cookies),
		WithHeaders(map[string]string{"Referer": vpncasDomain.VpnCasBaseURL + "/"}),
		WithQuery(map[string]string{
			"method":        "get",
			"host":          host,
			"scheme":        scheme,
			"path":          path,
			"vpn_timestamp": fmt.Sprintf("%d", time.Now().UnixMilli()),
		}),
	)

	resp, err := req.Get(vpncasDomain.VpnCasBaseURL + "/wengine-vpn/cookie")
	if err != nil {
		return nil, fmt.Errorf("Cookie 同步请求失败: %w", err)
	}
	return resp.Body(), nil
}

// ProxyRequest 执行一次 VPN 代理请求（不含会话管理和重试）
func (c *VpnCasClient) ProxyRequest(ctx context.Context, method, vpnURL string, cookies map[string]string, formBody, headers map[string]string) ([]byte, error) {
	return proxyRequestWithClient(&c.BaseClient, ctx, method, vpnURL, cookies, formBody, headers)
}

// proxyRequestWithClient 使用指定的 BaseClient 执行 VPN 代理请求，供自定义超时场景复用。
func proxyRequestWithClient(b *BaseClient, ctx context.Context, method, vpnURL string, cookies map[string]string, formBody, headers map[string]string) ([]byte, error) {
	ref := vpncasDomain.VpnCasBaseURL + "/"
	if strings.HasPrefix(vpnURL, vpncasDomain.VpnCasBaseURL+"/") {
		rest := vpnURL[len(vpncasDomain.VpnCasBaseURL)+1:]
		if parts := strings.SplitN(rest, "/", 3); len(parts) >= 2 {
			ref = vpncasDomain.VpnCasBaseURL + "/" + parts[0] + "/" + parts[1] + "/"
		}
	}

	headerOpts := map[string]string{"Referer": ref}
	maps.Copy(headerOpts, headers)
	opts := []RequestOption{WithCookies(cookies), WithHeaders(headerOpts)}
	if strings.EqualFold(method, "POST") {
		opts = append(opts, WithHeaders(map[string]string{"Content-Type": "application/x-www-form-urlencoded"}))
		opts = append(opts, WithBody(vpncasDomain.EncodeKV(formBody)))
	}

	resp, err := doByMethod(b.NewRequest(ctx, opts...), method, vpnURL)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	return resp.Body(), nil
}

// TriggerSession 触发目标系统的 VPN 会话初始化
func (c *VpnCasClient) TriggerSession(ctx context.Context, cookies map[string]string, host, scheme string) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	hash := vpncasDomain.DomainToVpnHash(host)
	triggerURL := fmt.Sprintf("%s/%s/%s/", vpncasDomain.VpnCasBaseURL, scheme, hash)

	req := c.NewRequest(ctx,
		WithCookies(cookies),
		WithHeaders(map[string]string{"Referer": vpncasDomain.VpnCasBaseURL + "/"}),
	)

	if _, err := req.Get(triggerURL); err != nil {
		logger.SysLog(fmt.Sprintf("[VPN] 触发会话初始化失败 %s/%s: %v", scheme, hash, err))
	}
}

// GetLocation 执行一次不跟随重定向的 GET，返回响应头 Location（用于 CAS ticket 提取）
// 支持并发调用。
func (c *VpnCasClient) GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	for k, v := range cookies {
		req.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	req.Header.Set("User-Agent", constants.UA)
	resp, err := c.locationClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	return resp.Header.Get("Location"), nil
}

// ---------- 工具函数 ----------

// GetVpnBaseURL 返回 VPN 网关基础地址
func (c *VpnCasClient) GetVpnBaseURL() string {
	return vpncasDomain.VpnCasBaseURL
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
		SetHeader("Referer", vpncasDomain.VpnCasBaseURL+"/").
		Get(vpncasDomain.VpnCasBaseURL + path)
	if err != nil {
		return "", fmt.Errorf("获取登录页失败: %w", err)
	}

	execution, err := vpncasParser.ParseExecutionToken([]byte(resp.String()))
	if err != nil {
		return "", err
	}
	return execution, nil
}

func (c *VpnCasClient) submitLogin(ctx context.Context, jar *cookiejar.Jar, username, password, execution string) error {
	casHash := vpncasDomain.VpnHashMapping["cas"].Hash
	serviceURL := url.QueryEscape("https://vpncas.ahut.edu.cn/login?cas_login=true")
	loginURL := fmt.Sprintf("%s/https/%s/cas/login?service=%s", vpncasDomain.VpnCasBaseURL, casHash, serviceURL)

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
	req.Header.Set("Origin", vpncasDomain.VpnCasBaseURL)

	resp, err := noFollow.Do(req)
	if err != nil {
		return fmt.Errorf("登录请求失败: %w", err)
	}
	defer resp.Body.Close()

	location := resp.Header.Get("Location")
	if !strings.Contains(location, "ticket=") {
		body, _ := io.ReadAll(resp.Body)

		// 检查是否因为验证码导致失败
		if vpncasParser.IsCaptchaVisible(body) {
			return ErrCaptchaRequired
		}

		if msg := vpncasParser.ParseLoginError(body); msg != "" {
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
		reqURL = vpncasDomain.VpnCasBaseURL + location
	}

	followResp, err := follow.Get(reqURL)
	if err != nil {
		return fmt.Errorf("登录重定向链失败: %w", err)
	}
	followResp.Body.Close()

	u, _ := url.Parse(vpncasDomain.VpnCasBaseURL)
	if !vpncasParser.HasVpnTicket(vpncasParser.CookieMap(jar.Cookies(u))) {
		return errors.New("登录成功但未获取到智慧校园 ticket cookie")
	}
	return nil
}
