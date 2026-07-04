package client

import (
	"context"
	"encoding/json"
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
	"github.com/domye/campus/types"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
	"golang.org/x/sync/singleflight"
)

// VpnCasBaseURL VPN 网关地址
const VpnCasBaseURL = "https://vpncas.ahut.edu.cn"

// VpnCasClient VPN 网关 HTTP 客户端，只负责请求发送，不负责业务编排
type VpnCasClient struct {
	httpClient *resty.Client
	transport  *http.Transport
}

// NewVpnCasClient 创建 VPN 网关客户端
func NewVpnCasClient(transport *http.Transport) *VpnCasClient {
	client := resty.New().
		SetTimeout(30 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{"User-Agent": common.UA})

	common.SetProxyFromEnv(client)

	return &VpnCasClient{
		httpClient: client,
		transport:  transport,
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
			{Name: "wrdvpn_upstream_ip", Value: "10.83.0.3"},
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
	req := c.httpClient.R().SetContext(ctx)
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

// TriggerSession 触发目标系统的 VPN 会话初始化
func (c *VpnCasClient) TriggerSession(ctx context.Context, cookies map[string]string, host, scheme string) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	hash := types.DomainToVpnHash(host)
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
	info, ok := types.VpnHashMapping[system]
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

// ---------- 会话管理（通用） ----------

var vpnSessionGroup singleflight.Group

// HasValidTicket 检查 VPN ticket 值是否有效（长度 >= 8 说明不是占位符）
// isVpnCookieKey 判断 key 是否属于 VPN 网关管理的 cookie
func isVpnCookieKey(key string) bool {
	return strings.Contains(key, "wengine_vpn_ticket") ||
		strings.Contains(key, "wrdvpn_upstream_ip") ||
		strings.Contains(key, "show_vpn") ||
		strings.Contains(key, "show_faq") ||
		key == "route" ||
		key == "heartbeat" ||
		key == "refresh"
}

func HasValidTicket(cookies map[string]string) bool {
	for name, value := range cookies {
		if strings.Contains(name, "wengine_vpn_ticket") {
			return len(value) >= 8
		}
	}
	return false
}

// EnsureSession 确保证有效的 VPN 会话（带 Redis 缓存 + singleflight 防并发）
func (c *VpnCasClient) EnsureSession(ctx context.Context, username, password string) (map[string]string, error) {
	v, err, _ := vpnSessionGroup.Do("vpn_login:"+username, func() (any, error) {
		cookies, err := loadVpnCookies(ctx, username)
		if err == nil && HasValidTicket(cookies) {
			return cookies, nil
		}
		newCookies, err := c.LoginFlow(ctx, username, password)
		if err != nil {
			return nil, fmt.Errorf("VPN CAS 登录失败: %w", err)
		}
		if saveErr := saveVpnCookies(ctx, username, newCookies); saveErr != nil {
			common.SysLog(fmt.Sprintf("[VpnCas] 保存凭证失败: %v", saveErr))
		}
		return newCookies, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(map[string]string), nil
}

// CookieSync 执行目标系统的 Cookie 同步，自动处理 VPN 会话过期并重试
func (c *VpnCasClient) CookieSync(ctx context.Context, vpnCookies map[string]string, host, scheme, vpnUser, vpnPass string) map[string]string {
	c.TriggerSession(ctx, vpnCookies, host, scheme)

	body, err := c.CookieSyncRequest(ctx, vpnCookies, host, scheme, "/")
	if err != nil {
		return nil
	}

	if len(body) == 0 || IsVpnLoginPage(body) {
		_ = common.DeleteSysCredential(ctx, vpnUser, common.VpnCasSysCode)
		newCookies, loginErr := c.LoginFlow(ctx, vpnUser, vpnPass)
		if loginErr != nil {
			return nil
		}
		for k, v := range newCookies {
			vpnCookies[k] = v
		}
		_ = saveVpnCookies(ctx, vpnUser, newCookies)

		c.TriggerSession(ctx, vpnCookies, host, scheme)
		body, err = c.CookieSyncRequest(ctx, vpnCookies, host, scheme, "/")
		if err != nil || len(body) == 0 {
			return nil
		}
	}

	return ParseCookieSyncResponse(body)
}

// loadVpnCookies 从 Redis 加载 VPN 凭证
func loadVpnCookies(ctx context.Context, username string) (map[string]string, error) {
	cred, err := common.GetSysCredential(ctx, username, common.VpnCasSysCode)
	if err != nil {
		return nil, err
	}
	if cred == nil || cred.Token == "" {
		return nil, errors.New("无 VPN 凭证")
	}
	var cookies map[string]string
	if err := json.Unmarshal([]byte(cred.Token), &cookies); err != nil {
		return nil, fmt.Errorf("解析 VPN 凭证失败: %w", err)
	}
	if _, ok := cookies["wrdvpn_upstream_ip"]; !ok {
		cookies["wrdvpn_upstream_ip"] = "10.83.0.3"
	}
	return cookies, nil
}

// saveVpnCookies 将 VPN 凭证保存到 Redis
func saveVpnCookies(ctx context.Context, username string, cookies map[string]string) error {
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return common.SetSysCredential(ctx, username, common.VpnCasSysCode, string(data))
}

// ---------- CAS 登录流程（内部） ----------

func (c *VpnCasClient) getLoginPage(ctx context.Context, jar *cookiejar.Jar) (string, error) {
	casHash := types.VpnHashMapping["cas"].Hash
	serviceURL := url.QueryEscape("https://vpncas.ahut.edu.cn/login?cas_login=true")
	path := fmt.Sprintf("/https/%s/cas/login?service=%s", casHash, serviceURL)

	loginClient := resty.New().
		SetCookieJar(jar).
		SetTransport(c.transport).
		SetTimeout(30 * time.Second).
		SetHeaders(map[string]string{"User-Agent": common.UA})
	common.SetProxyFromEnv(loginClient)
	loginClient.SetRedirectPolicy(resty.FlexibleRedirectPolicy(10))

	resp, err := loginClient.R().
		SetContext(ctx).
		SetHeader("Referer", VpnCasBaseURL+"/").
		Get(VpnCasBaseURL + path)
	if err != nil {
		return "", fmt.Errorf("获取登录页失败: %w", err)
	}

	re := regexp.MustCompile(`name="execution"\s+value="([^"]+)"`)
	matches := re.FindStringSubmatch(resp.String())
	if len(matches) < 2 {
		return "", errors.New("无法从登录页提取 execution token")
	}
	return matches[1], nil
}

func (c *VpnCasClient) submitLogin(ctx context.Context, jar *cookiejar.Jar, username, password, execution string) error {
	casHash := types.VpnHashMapping["cas"].Hash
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
	req.Header.Set("User-Agent", common.UA)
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
	patterns := []string{
		`class="errors"[^>]*>([^<]+)`,
		`id="errormsg"[^>]*>([^<]+)`,
		`<span[^>]*id="msg"[^>]*>([^<]+)`,
		`<b>([^<]*(?:账号|密码|验证码|错误|失败)[^<]*)<`,
	}
	for _, p := range patterns {
		if matches := regexp.MustCompile(p).FindStringSubmatch(s); len(matches) >= 2 {
			if msg := strings.TrimSpace(matches[1]); msg != "" {
				return msg
			}
		}
	}
	return ""
}
