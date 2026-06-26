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
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
	"golang.org/x/sync/singleflight"
)

// VpnCasBaseURL VPN 网关地址
const VpnCasBaseURL = "https://vpncas.ahut.edu.cn"

// VpnCasClient VPN 网关客户端
type VpnCasClient struct {
	httpClient *resty.Client      // 共享 resty 客户端（无 cookie jar，cookies 来自 Redis）
	transport  *http.Transport    // 共享连接池
	loginGroup singleflight.Group // 防止并发重复登录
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

// ---------- 公开方法 ----------

// Login 执行 VPN CAS 登录，成功后将 cookies 持久化到 Redis
func (c *VpnCasClient) Login(ctx context.Context, userID, username, password string) error {
	cookies, err := c.loginFlow(ctx, username, password)
	if err != nil {
		return err
	}
	return c.saveCookies(ctx, userID, cookies)
}

// CookieSync 同步内部系统 Cookie（自动检测会话过期并重登）
// 流程：加载凭证 → 触发目标系统 VPN 会话 → Cookie 同步请求
func (c *VpnCasClient) CookieSync(ctx context.Context, userID, host, scheme, path string) (map[string]string, error) {
	cookies, err := c.loadCookies(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("VPN 未登录: %w", err)
	}

	if path == "" {
		path = "/"
	}

	result := c.cookieSyncWithCookies(ctx, userID, cookies, host, scheme, path)
	if result == nil {
		return nil, errors.New("Cookie 同步失败，VPN 会话无效或已过期")
	}
	return result, nil
}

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

// IsLoggedIn 检查 Redis 中是否存在有效的 VPN 凭证
func (c *VpnCasClient) IsLoggedIn(ctx context.Context, userID string) bool {
	cookies, err := c.loadCookies(ctx, userID)
	if err != nil {
		return false
	}
	return hasValidTicket(cookies)
}

// ProxyRequest 通过 VPN 代理请求内部系统
// 包含完整的登录检查、Cookie 同步、请求和过期重试
func (c *VpnCasClient) ProxyRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody map[string]string) ([]byte, error) {
	info, ok := types.VpnHashMapping[system]
	if !ok {
		return nil, fmt.Errorf("未知的系统标识: %s", system)
	}

	// 1. 确保已登录（Redis 中存有有效 VPN ticket）
	cookies, err := c.ensureSession(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("VPN 未登录: %w", err)
	}

	// 2. Cookie 同步（获取内部系统的 JSESSIONID，复用已加载的 cookies 避免重复读 Redis）
	syncCookies := c.cookieSyncWithCookies(ctx, userID, cookies, info.Host, info.Protocol, "/")
	for k, v := range syncCookies {
		cookies[k] = v
	}

	// 3. 构建 VPN URL
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	vpnURL := fmt.Sprintf("%s/%s/%s%s", VpnCasBaseURL, info.Protocol, info.Hash, path)
	if len(queryParams) > 0 {
		params := url.Values{}
		for k, v := range queryParams {
			params.Set(k, v)
		}
		vpnURL += "?" + params.Encode()
	}

	// 4. 发送请求
	body, err := c.doRequest(ctx, method, vpnURL, cookies, formBody)
	if err != nil {
		return nil, err
	}

	// 5. 检测登录页，自动重连重试
	if isVpnLoginPage(body) {
		common.SysLog(fmt.Sprintf("[VPN] 检测到登录页(system=%s, user=%s)，自动重连", system, userID))

		if err := c.reLogin(ctx, userID); err != nil {
			return nil, fmt.Errorf("VPN 重新登录失败: %w", err)
		}

		cookies, _ = c.loadCookies(ctx, userID)
		syncCookies = c.cookieSyncWithCookies(ctx, userID, cookies, info.Host, info.Protocol, "/")
		for k, v := range syncCookies {
			cookies[k] = v
		}

		body, err = c.doRequest(ctx, method, vpnURL, cookies, formBody)
		if err != nil {
			return nil, err
		}
		if isVpnLoginPage(body) {
			return nil, fmt.Errorf("VPN 会话持续过期，请重新绑定")
		}
	}

	return body, nil
}

// ---------- CAS 登录流程 ----------

// loginFlow 3 步 CAS 登录，返回登录成功的 cookies
func (c *VpnCasClient) loginFlow(ctx context.Context, username, password string) (map[string]string, error) {
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	u, _ := url.Parse(VpnCasBaseURL)

	// 预置辅助 cookie，确保重定向链中不丢失
	jar.SetCookies(u, []*http.Cookie{
		{Name: "show_vpn", Value: "0"},
		{Name: "show_faq", Value: "0"},
		{Name: "heartbeat", Value: "1"},
		{Name: "refresh", Value: "1"},
	})

	// Step 1: 获取登录页，提取 execution
	execution, err := c.getLoginPage(ctx, jar)
	if err != nil {
		return nil, err
	}

	// Step 2: 提交登录表单（不跟随重定向，捕获 ticket 回调 URL）
	ticketURL, err := c.postLogin(ctx, jar, username, password, execution)
	if err != nil {
		return nil, err
	}

	// Step 3: 手动跟踪重定向链，捕获 wrdvpn_upstream_ip 和 VPN ticket
	if err := c.followRedirectChain(ctx, jar, ticketURL); err != nil {
		return nil, err
	}

	// 确保 wrdvpn_upstream_ip 存在（缺省值兜底）
	foundUpstream := false
	for _, cookie := range jar.Cookies(u) {
		if cookie.Name == "wrdvpn_upstream_ip" && cookie.Value != "" {
			foundUpstream = true
			break
		}
	}
	if !foundUpstream {
		jar.SetCookies(u, []*http.Cookie{
			{Name: "wrdvpn_upstream_ip", Value: "10.83.0.3"},
		})
	}

	// 从 jar 中提取所有 cookies
	cookies := make(map[string]string)
	for _, cookie := range jar.Cookies(u) {
		cookies[cookie.Name] = cookie.Value
	}

	// 验证是否获取到 VPN ticket
	hasTicket := false
	for name := range cookies {
		if strings.Contains(name, "wengine_vpn_ticket") {
			hasTicket = true
			break
		}
	}
	if !hasTicket {
		return nil, errors.New("登录成功但未获取到 VPN ticket cookie")
	}

	return cookies, nil
}

// getLoginPage Step 1: 获取登录页，提取 execution token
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

// postLogin Step 2: 提交登录表单，获取 ticket 回调 URL（不跟随重定向）
func (c *VpnCasClient) postLogin(ctx context.Context, jar *cookiejar.Jar, username, password, execution string) (string, error) {
	casHash := types.VpnHashMapping["cas"].Hash
	serviceURL := url.QueryEscape("https://vpncas.ahut.edu.cn/login?cas_login=true")
	loginURL := fmt.Sprintf("%s/https/%s/cas/login?service=%s", VpnCasBaseURL, casHash, serviceURL)

	hc := &http.Client{
		Timeout:   30 * time.Second,
		Jar:       jar,
		Transport: c.transport,
		// 不跟随重定向，由 followRedirectChain 手动处理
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
		return "", fmt.Errorf("创建登录请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", common.UA)
	req.Header.Set("Referer", loginURL)
	req.Header.Set("Origin", VpnCasBaseURL)

	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("登录请求失败: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	ticketURL := resp.Header.Get("Location")
	if !strings.Contains(ticketURL, "ticket=") {
		return "", errors.New("CAS 登录失败，未获取到 ticket")
	}
	return ticketURL, nil
}

// followRedirectChain Step 3: 手动跟踪 CAS 重定向链，捕获 VPN ticket 和 wrdvpn_upstream_ip
func (c *VpnCasClient) followRedirectChain(ctx context.Context, jar *cookiejar.Jar, startURL string) error {
	hc := &http.Client{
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

	location := startURL
	reqURL := startURL
	for i := 0; i < 10; i++ {
		if !strings.HasPrefix(location, "http") {
			if strings.HasPrefix(location, "/") {
				reqURL = VpnCasBaseURL + location
			} else {
				break
			}
		} else {
			reqURL = location
		}

		req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
		if err != nil {
			return fmt.Errorf("重定向链请求创建失败: %w", err)
		}
		req.Header.Set("User-Agent", common.UA)
		req.Header.Set("Referer", VpnCasBaseURL+"/")

		resp, err := hc.Do(req)
		if err != nil {
			return fmt.Errorf("重定向链请求失败: %w", err)
		}
		resp.Body.Close()

		location = resp.Header.Get("Location")
		if resp.StatusCode != 302 || location == "" {
			break
		}
	}
	return nil
}

// ---------- 会话管理 ----------

// reLogin 重新登录并更新 Redis 中的凭证
func (c *VpnCasClient) reLogin(ctx context.Context, userID string) error {
	_, err, _ := c.loginGroup.Do("relogin:"+userID, func() (any, error) {
		if c.IsLoggedIn(ctx, userID) {
			return nil, nil
		}
		username, password, err := c.resolveCredentials(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("获取 VPN 凭证失败: %w", err)
		}
		if err := c.Login(ctx, userID, username, password); err != nil {
			return nil, fmt.Errorf("VPN 重新登录失败: %w", err)
		}
		return nil, nil
	})
	return err
}

// ensureSession 确保用户有有效的 VPN 会话，返回 cookies
func (c *VpnCasClient) ensureSession(ctx context.Context, userID string) (map[string]string, error) {
	cookies, err := c.loadCookies(ctx, userID)
	if err == nil && hasValidTicket(cookies) {
		return cookies, nil
	}

	// singleflight 防并发重入
	v, err, _ := c.loginGroup.Do("login:"+userID, func() (any, error) {
		cookies, err := c.loadCookies(ctx, userID)
		if err == nil && hasValidTicket(cookies) {
			return cookies, nil
		}

		username, password, err := c.resolveCredentials(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("获取 VPN 凭证失败: %w", err)
		}

		if err := c.Login(ctx, userID, username, password); err != nil {
			return nil, fmt.Errorf("VPN 登录失败: %w", err)
		}

		cookies, err = c.loadCookies(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("登录后读取凭证失败: %w", err)
		}
		return cookies, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(map[string]string), nil
}

// ---------- Redis 凭证管理 ----------

// loadCookies 从 Redis 加载 VPN cookies
func (c *VpnCasClient) loadCookies(ctx context.Context, userID string) (map[string]string, error) {
	cred, err := common.GetSysCredential(ctx, userID, common.VpnCasSysCode)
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
	return cookies, nil
}

// saveCookies 将 VPN cookies 持久化到 Redis
func (c *VpnCasClient) saveCookies(ctx context.Context, userID string, cookies map[string]string) error {
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return common.SetSysCredential(ctx, userID, common.VpnCasSysCode, string(data))
}

// ---------- HTTP 请求 ----------

// doCookieSync 执行一次 Cookie 同步请求
func (c *VpnCasClient) doCookieSync(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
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

// doRequest 执行一次 VPN 代理请求（GET/POST），使用 resty + 按需注入 cookie
func (c *VpnCasClient) doRequest(ctx context.Context, method, vpnURL string, cookies map[string]string, formBody map[string]string) ([]byte, error) {
	req := c.httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}

	// 构造 Referer
	ref := VpnCasBaseURL + "/"
	if strings.HasPrefix(vpnURL, VpnCasBaseURL+"/") {
		rest := vpnURL[len(VpnCasBaseURL)+1:]
		if parts := strings.SplitN(rest, "/", 3); len(parts) >= 2 {
			ref = VpnCasBaseURL + "/" + parts[0] + "/" + parts[1] + "/"
		}
	}
	req.SetHeader("Referer", ref)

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

// resolveCredentials 从数据库获取用户的 VPN 凭证
func (c *VpnCasClient) resolveCredentials(_ context.Context, userID string) (username, password string, err error) {
	creds, err := model.GetSysUserByUserID(context.Background(), userID, common.VpnCasSysCode)
	if err != nil {
		return "", "", fmt.Errorf("用户 %s 未绑定 VPN 账号: %w", userID, err)
	}
	return creds.Username, creds.Password, nil
}

// ---------- 工具函数 ----------

// hasValidTicket 检查 cookies 中是否包含有效的 VPN ticket
func hasValidTicket(cookies map[string]string) bool {
	for name := range cookies {
		if strings.Contains(name, "wengine_vpn_ticket") {
			return true
		}
	}
	return false
}

// isVpnLoginPage 检查响应是否为 VPN 登录页
func isVpnLoginPage(body []byte) bool {
	s := string(body)
	return strings.Contains(s, `name="execution"`) &&
		strings.Contains(s, `name="username"`) &&
		strings.Contains(s, `name="password"`)
}

// parseCookieSyncResponse 解析 Cookie 同步响应 "JSESSIONID=xxx; SERVERID_jwxt=xxx"
func parseCookieSyncResponse(raw []byte) map[string]string {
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

// ensureUpstreamIP 确保 wrdvpn_upstream_ip 存在（Cookie 同步必需，缺省值兜底）
func ensureUpstreamIP(cookies map[string]string) {
	if _, ok := cookies["wrdvpn_upstream_ip"]; !ok {
		cookies["wrdvpn_upstream_ip"] = "10.83.0.3"
	}
}

// syncOnce 执行一次 Cookie 同步：ensureUpstreamIP → triggerTargetSession → doCookieSync
func (c *VpnCasClient) syncOnce(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
	ensureUpstreamIP(cookies)
	c.triggerTargetSession(ctx, cookies, host, scheme)
	return c.doCookieSync(ctx, cookies, host, scheme, path)
}

// cookieSyncWithCookies Cookie 同步的内部版本，接受已加载的 cookies 避免重复 Redis 读取
// 返回同步得到的 cookies；遇到登录页自动重登；重登失败返回 nil
func (c *VpnCasClient) cookieSyncWithCookies(ctx context.Context, userID string, cookies map[string]string, host, scheme, path string) map[string]string {
	body, err := c.syncOnce(ctx, cookies, host, scheme, path)
	if err != nil {
		common.SysLog(fmt.Sprintf("[VPN] Cookie 同步请求失败: %v", err))
		return nil
	}

	// 检测 VPN 登录页 → 自动重登
	if isVpnLoginPage(body) {
		common.SysLog("[VPN] CookieSync 检测到登录页，自动重新登录")
		if err := c.reLogin(ctx, userID); err != nil {
			common.SysLog(fmt.Sprintf("[VPN] 重新登录失败: %v", err))
			return nil
		}
		cookies, _ = c.loadCookies(ctx, userID)
		body, err = c.syncOnce(ctx, cookies, host, scheme, path)
		if err != nil || isVpnLoginPage(body) {
			return nil
		}
	}

	result := parseCookieSyncResponse(body)
	if len(result) > 0 {
		for k, v := range result {
			cookies[k] = v
		}
		_ = c.saveCookies(ctx, userID, cookies)
	}
	return result
}

// triggerTargetSession 触发目标系统的 VPN 会话初始化（文档 8a）
// 首次访问目标系统前必须 GET 其 VPN URL 以触发网关建立内部会话
// 独立 5s 超时，不影响主流程
func (c *VpnCasClient) triggerTargetSession(ctx context.Context, cookies map[string]string, host, scheme string) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	hash := types.DomainToVpnHash(host)
	triggerURL := fmt.Sprintf("%s/%s/%s/", VpnCasBaseURL, scheme, hash)

	req := c.httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	req.SetHeader("Referer", VpnCasBaseURL+"/")

	resp, err := req.Get(triggerURL)
	if err != nil {
		common.SysLog(fmt.Sprintf("[VPN] 触发会话初始化失败 %s/%s: %v", scheme, hash, err))
		return
	}
	_ = resp
}
