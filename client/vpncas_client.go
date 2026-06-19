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
	"sync"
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

// vpnSession 单个用户的 VPN 会话
type vpnSession struct {
	mu         sync.Mutex
	cookieJar  *cookiejar.Jar
	httpClient *resty.Client
	nativeHttp *http.Client // 原生 http.Client，用于 VpnGet（cookie 处理更可靠）
	loginGroup singleflight.Group
}

// VpnCasClient VPN 网关客户端管理器
type VpnCasClient struct {
	mu        sync.RWMutex
	transport *http.Transport
	sessions  map[string]*vpnSession
}

// NewVpnCasClient 创建 VPN 网关客户端管理器
func NewVpnCasClient(transport *http.Transport) *VpnCasClient {
	return &VpnCasClient{
		transport: transport,
		sessions:  make(map[string]*vpnSession),
	}
}

// ---------- 公开方法 ----------

// Login 为指定用户执行 VPN CAS 登录
func (c *VpnCasClient) Login(ctx context.Context, userID, username, password string) error {
	sess := c.getOrCreateSession(userID)
	_, err, _ := sess.loginGroup.Do("login", func() (any, error) {
		sess.resetSession(c.transport)

		execution, err := sess.getLoginPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取登录页失败: %w", err)
		}

		if err := sess.submitLogin(ctx, c.transport, username, password, execution); err != nil {
			return nil, fmt.Errorf("提交登录失败: %w", err)
		}

		if !sess.hasVpnTicket() {
			return nil, errors.New("登录成功但未获取到 VPN ticket cookie")
		}
		return nil, nil
	})
	return err
}

// CookieSync 同步 Cookie：获取内部系统的 JSESSIONID
func (c *VpnCasClient) CookieSync(ctx context.Context, userID, host, scheme, path string) (map[string]string, error) {
	sess := c.getOrCreateSession(userID)
	if err := c.EnsureLoggedIn(ctx, userID); err != nil {
		return nil, err
	}

	raw, err := sess.doCookieSync(ctx, host, scheme, path)
	if err != nil {
		return nil, err
	}

	// 检查是否被重定向到登录页
	if isVpnLoginPage(raw) {
		common.SysLog("[VPN] CookieSync 返回登录页，重新登录")
		sess.resetSession(c.transport)

		username, password, err := c.resolveCredentials(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("会话过期，获取凭证失败: %w", err)
		}
		if err := c.Login(ctx, userID, username, password); err != nil {
			return nil, fmt.Errorf("重新登录失败: %w", err)
		}

		raw, err = sess.doCookieSync(ctx, host, scheme, path)
		if err != nil {
			return nil, err
		}
		if isVpnLoginPage(raw) {
			return nil, errors.New("CookieSync 持续失败，VPN 会话无效")
		}
	}

	// 如果响应为空，可能是路由未建立，先访问目标根路径再重试一次
	if len(raw) == 0 {
		common.SysLog(fmt.Sprintf("[VPN] CookieSync 返回空，触发路由建立: %s", host))
		_, info, ok := types.VpnHashToSystemByHost(host, scheme)
		if ok {
			rootURL := fmt.Sprintf("%s/%s/%s/", VpnCasBaseURL, info.Protocol, info.Hash)
			c.vpnGetOnce(ctx, userID, rootURL)
		}
		raw, err = sess.doCookieSync(ctx, host, scheme, path)
		if err != nil {
			return nil, err
		}
	}

	cookies := parseCookieSyncResponse(raw)

	// 将返回的 cookie 设置到 cookieJar 中（如 JSESSIONID），供后续请求使用
	if len(cookies) > 0 {
		u, _ := url.Parse(VpnCasBaseURL)
		for name, value := range cookies {
			showVal := value
			if len(showVal) > 12 { showVal = showVal[:12] }
			common.SysLog(fmt.Sprintf("[VPN] CookieSync 设置 cookie: %s=%s", name, showVal))
			sess.cookieJar.SetCookies(u, []*http.Cookie{
				{Name: name, Value: value, Path: "/", Domain: u.Host},
			})
		}
		// 验证 cookie 已设置
		if cks := sess.cookieJar.Cookies(u); len(cks) > 0 {
			common.SysLog(fmt.Sprintf("[VPN] cookieJar 现有 %d 个 cookie", len(cks)))
			for _, ck := range cks {
				if strings.Contains(ck.Name, "JSESSIONID") || strings.Contains(ck.Name, "SERVERID") {
					showVal2 := ck.Value
					if len(showVal2) > 12 { showVal2 = showVal2[:12] }
					common.SysLog(fmt.Sprintf("  -> %s=%s", ck.Name, showVal2))
				}
			}
		}
	}

	return cookies, nil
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

// IsLoggedIn 检查指定用户的会话是否已登录
func (c *VpnCasClient) IsLoggedIn(_ context.Context, userID string) bool {
	return c.getOrCreateSession(userID).hasVpnTicket()
}

// EnsureLoggedIn 确保 VPN 会话有效，无效则自动补登
func (c *VpnCasClient) EnsureLoggedIn(ctx context.Context, userID string) error {
	sess := c.getOrCreateSession(userID)
	if sess.hasVpnTicket() {
		return nil
	}

	_, err, _ := sess.loginGroup.Do("relogin", func() (any, error) {
		if sess.hasVpnTicket() {
			return nil, nil
		}
		username, password, err := c.resolveCredentials(ctx, userID)
		if err != nil {
			return nil, err
		}
		if err := c.Login(ctx, userID, username, password); err != nil {
			return nil, fmt.Errorf("VPN 自动登录失败: %w", err)
		}
		return nil, nil
	})
	return err
}

// ProxiedRequest 通过 VPN 代理请求内部系统（自动处理 Cookie 同步）
// 适用于 jwc、www 等公开站
// 对于 jwxt 等需要独立 session 的系统，请使用 ProxyRequest
func (c *VpnCasClient) ProxiedRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody map[string]string) ([]byte, error) {
	return c.proxyRequest(ctx, system, userID, method, path, queryParams, formBody, true)
}

// ProxyRequest 通过 VPN 代理请求内部系统（纯代理，不做 Cookie 同步）
// 适用于 jwxt 等自行管理 session 的系统
// 业务方自己负责提供 JSESSIONID 等 cookie
func (c *VpnCasClient) ProxyRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody map[string]string) ([]byte, error) {
	return c.proxyRequest(ctx, system, userID, method, path, queryParams, formBody, false)
}

// proxyRequest 内部实现
func (c *VpnCasClient) proxyRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody map[string]string, doSync bool) ([]byte, error) {
	info, ok := types.VpnHashMapping[system]
	if !ok {
		return nil, fmt.Errorf("未知的系统标识: %s", system)
	}

	// 1. 确保 VPN 已登录
	if err := c.EnsureLoggedIn(ctx, userID); err != nil {
		return nil, fmt.Errorf("VPN 未登录: %w", err)
	}

	// 2. Cookie 同步（仅在 doSync=true 时执行，适用于 jwc/www 等公开站）
	if doSync {
		c.ensureCookieSync(ctx, userID, info)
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

	// 4. 发送请求（用原生 http.Client，确保 cookie 正确）
	body, err := c.proxiedRequestOnce(ctx, userID, method, vpnURL, formBody)
	if err != nil {
		return nil, err
	}

	// 5. 检测登录页，自动重连重试
	if isVpnLoginPage(body) {
		common.SysLog(fmt.Sprintf("[VPN] ProxiedRequest 检测到登录页(system=%s, user=%s)", system, userID))

		sess := c.getOrCreateSession(userID)
		sess.resetSession(c.transport)

		username, password, err := c.resolveCredentials(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("会话过期，获取凭证失败: %w", err)
		}
		if err := c.Login(ctx, userID, username, password); err != nil {
			return nil, fmt.Errorf("重新登录失败: %w", err)
		}

		// 重试 CookieSync
		if doSync {
			c.ensureCookieSync(ctx, userID, info)
		}

		body, err = c.proxiedRequestOnce(ctx, userID, method, vpnURL, formBody)
		if err != nil {
			return nil, err
		}
		if isVpnLoginPage(body) {
			return nil, fmt.Errorf("VPN 会话持续过期，请检查凭证")
		}
	}

	return body, nil
}

// proxiedRequestOnce 执行一次代理请求（GET 或 POST）
func (c *VpnCasClient) proxiedRequestOnce(ctx context.Context, userID, method, vpnURL string, formBody map[string]string) ([]byte, error) {
	sess := c.getOrCreateSession(userID)

	sess.mu.Lock()
	hc := sess.nativeHttp
	if hc == nil {
		hc = &http.Client{
			Timeout: 30 * time.Second,
			Jar:     sess.cookieJar,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return nil
			},
		}
		sess.nativeHttp = hc
	}
	sess.mu.Unlock()

	ref := VpnCasBaseURL + "/"
	if strings.HasPrefix(vpnURL, VpnCasBaseURL+"/") {
		rest := vpnURL[len(VpnCasBaseURL)+1:]
		if parts := strings.SplitN(rest, "/", 3); len(parts) >= 2 {
			ref = VpnCasBaseURL + "/" + parts[0] + "/" + parts[1] + "/"
		}
	}

	var req *http.Request
	var err error

	switch strings.ToUpper(method) {
	case "GET":
		req, err = http.NewRequestWithContext(ctx, "GET", vpnURL, nil)
	case "POST":
		form := url.Values{}
		for k, v := range formBody {
			form.Set(k, v)
		}
		req, err = http.NewRequestWithContext(ctx, "POST", vpnURL, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	default:
		return nil, fmt.Errorf("不支持的请求方法: %s", method)
	}

	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", common.UA)
	req.Header.Set("Referer", ref)

	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	return body, nil
}

// ensureCookieSync 确保 Cookie 同步成功，如果首次失败则触发路由后重试
func (c *VpnCasClient) ensureCookieSync(ctx context.Context, userID string, info types.VpnSystemInfo) {
	syncPath := "/"

	// 首次同步
	cookies, err := c.CookieSync(ctx, userID, info.Host, info.Protocol, syncPath)
	if err == nil && len(cookies) > 0 {
		return // 成功拿到 cookie
	}

	// 首次失败（空），可能路由未建立，先访问根路径触发路由
	common.SysLog(fmt.Sprintf("[VPN] CookieSync 首次返回空，触发路由建立: %s", info.Host))
	rootURL := fmt.Sprintf("%s/%s/%s/", VpnCasBaseURL, info.Protocol, info.Hash)
	c.vpnGetOnce(ctx, userID, rootURL)

	// 重试 CookieSync
	c.CookieSync(ctx, userID, info.Host, info.Protocol, syncPath)
}

// vpnGetOnce 执行一次 VPN GET 请求（不处理登录页重试）
// 复用 session 的原生 httpClient（避免 resty cookie 处理问题）
func (c *VpnCasClient) vpnGetOnce(ctx context.Context, userID, vpnURL string) ([]byte, error) {
	sess := c.getOrCreateSession(userID)

	sess.mu.Lock()
	hc := sess.nativeHttp
	if hc == nil {
		hc = &http.Client{
			Timeout: 30 * time.Second,
			Jar:     sess.cookieJar,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return nil
			},
		}
		sess.nativeHttp = hc
	}
	sess.mu.Unlock()

	ref := VpnCasBaseURL + "/"
	if strings.HasPrefix(vpnURL, VpnCasBaseURL+"/") {
		rest := vpnURL[len(VpnCasBaseURL)+1:]
		if parts := strings.SplitN(rest, "/", 3); len(parts) >= 2 {
			ref = VpnCasBaseURL + "/" + parts[0] + "/" + parts[1] + "/"
		}
	}

	req, err := http.NewRequestWithContext(ctx, "GET", vpnURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", common.UA)
	req.Header.Set("Referer", ref)

	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	return body, nil
}

// ---------- 会话管理 ----------

func (c *VpnCasClient) getOrCreateSession(userID string) *vpnSession {
	c.mu.RLock()
	sess, ok := c.sessions[userID]
	c.mu.RUnlock()
	if ok {
		return sess
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if sess, ok := c.sessions[userID]; ok {
		return sess
	}

	sess = newVpnSession(c.transport)
	c.sessions[userID] = sess
	return sess
}

// resolveCredentials 从数据库获取用户 VPN 凭证
func (c *VpnCasClient) resolveCredentials(_ context.Context, userID string) (username, password string, err error) {
	creds, err := model.GetSysUserByUserID(userID, common.VpnCasSysCode)
	if err != nil {
		return "", "", fmt.Errorf("用户 %s 未绑定 VPN 账号: %w", userID, err)
	}
	return creds.Username, creds.Password, nil
}

// ---------- vpnSession ----------

func newVpnSession(transport *http.Transport) *vpnSession {
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})

	httpClient := resty.New().
		SetBaseURL(VpnCasBaseURL).
		SetTimeout(30 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetCookieJar(jar).
		SetTransport(transport).
		SetHeaders(map[string]string{"User-Agent": common.UA})

	httpClient.SetRedirectPolicy(resty.FlexibleRedirectPolicy(10))
	common.SetProxyFromEnv(httpClient)

	sess := &vpnSession{
		cookieJar:  jar,
		httpClient: httpClient,
	}

	// 初始化 VPN 辅助 cookie
	u, _ := url.Parse(VpnCasBaseURL)
	jar.SetCookies(u, []*http.Cookie{
		{Name: "wrdvpn_upstream_ip", Value: "10.83.0.3"},
		{Name: "show_vpn", Value: "0"},
		{Name: "show_faq", Value: "0"},
		{Name: "heartbeat", Value: "1"},
		{Name: "refresh", Value: "1"},
	})

	return sess
}

func (s *vpnSession) resetSession(transport *http.Transport) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ns := newVpnSession(transport)
	s.cookieJar = ns.cookieJar
	s.httpClient = ns.httpClient
	s.nativeHttp = nil
}

// getLoginPage Step 1: 获取登录页，提取 execution
func (s *vpnSession) getLoginPage(ctx context.Context) (string, error) {
	casHash := types.VpnHashMapping["cas"].Hash
	serviceURL := url.QueryEscape("https://vpncas.ahut.edu.cn/login?cas_login=true")
	path := fmt.Sprintf("/https/%s/cas/login?service=%s", casHash, serviceURL)

	resp, err := s.httpClient.R().
		SetContext(ctx).
		SetHeader("Referer", VpnCasBaseURL+"/").
		Get(path)
	if err != nil {
		return "", fmt.Errorf("GET 登录页失败: %w", err)
	}

	re := regexp.MustCompile(`name="execution"\s+value="([^"]+)"`)
	matches := re.FindStringSubmatch(resp.String())
	if len(matches) < 2 {
		return "", errors.New("无法从登录页提取 execution token")
	}
	return matches[1], nil
}

// submitLogin Step 2+3: 提交登录，手动跟踪重定向完成 ticket 验证
// 使用原生 http.Client（resty 的 cookie 处理在重定向时有问题）
func (s *vpnSession) submitLogin(ctx context.Context, transport *http.Transport, username, password, execution string) error {
	casHash := types.VpnHashMapping["cas"].Hash
	serviceURL := url.QueryEscape("https://vpncas.ahut.edu.cn/login?cas_login=true")
	loginURL := fmt.Sprintf("%s/https/%s/cas/login?service=%s", VpnCasBaseURL, casHash, serviceURL)

	// 用原生 http.Client（与 VpnGet 共享，确保 cookie 一致）
	hc := &http.Client{
		Timeout: 30 * time.Second,
		Jar:     s.cookieJar,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: transport,
	}
	s.nativeHttp = hc

	formData := url.Values{
		"username":    {username},
		"password":    {password},
		"execution":   {execution},
		"_eventId":    {"submit"},
		"geolocation": {""},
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

	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("登录 POST 失败: %w", err)
	}
	defer resp.Body.Close()
	io.ReadAll(resp.Body)

	if resp.StatusCode != 302 {
		return fmt.Errorf("登录未返回 302，状态码: %d", resp.StatusCode)
	}

	ticketURL := resp.Header.Get("Location")
	if ticketURL == "" {
		return fmt.Errorf("登录后未收到 Location 头")
	}
	if strings.HasPrefix(ticketURL, "/") {
		ticketURL = VpnCasBaseURL + ticketURL
	}

	// 手动跟随 ticket（允许重定向）
	hc.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return nil // 允许所有重定向
	}

	ticketResp, err := hc.Get(ticketURL)
	if err != nil {
		return fmt.Errorf("ticket 验证失败: %w", err)
	}
	defer ticketResp.Body.Close()
	io.ReadAll(ticketResp.Body)

	// 日志
	u, _ := url.Parse(VpnCasBaseURL)
	cookies := s.cookieJar.Cookies(u)
	for _, ck := range cookies {
		if strings.Contains(ck.Name, "ticket") || strings.Contains(ck.Name, "route") {
			showVal := ck.Value
			if len(showVal) > 16 {
				showVal = showVal[:16]
			}
			common.SysLog(fmt.Sprintf("[VPN] cookie: %s=%s", ck.Name, showVal))
		}
	}
	common.SysLog(fmt.Sprintf("[VPN] 登录完成, cookie数=%d", len(cookies)))

	return nil
}

func (s *vpnSession) hasVpnTicket() bool {
	u, _ := url.Parse(VpnCasBaseURL)
	s.mu.Lock()
	cookies := s.cookieJar.Cookies(u)
	s.mu.Unlock()
	for _, c := range cookies {
		if strings.Contains(c.Name, "wengine_vpn_ticket") {
			return true
		}
	}
	return false
}

// doCookieSync 执行一次 Cookie 同步请求，返回响应体
func (s *vpnSession) doCookieSync(ctx context.Context, host, scheme, path string) ([]byte, error) {
	resp, err := s.httpClient.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"method":        "get",
			"host":          host,
			"scheme":        scheme,
			"path":          path,
			"vpn_timestamp": fmt.Sprintf("%d", time.Now().UnixMilli()),
		}).
		SetHeader("Referer", VpnCasBaseURL+"/").
		Get("/wengine-vpn/cookie")
	if err != nil {
		return nil, fmt.Errorf("Cookie 同步请求失败: %w", err)
	}
	return resp.Body(), nil
}

// ---------- 工具函数 ----------

// parseHostSchemeFromVPNURL 从 VPN URL 中提取内部域名和协议
func parseHostSchemeFromVPNURL(vpnURL string) (host, scheme string) {
	rest := strings.TrimPrefix(vpnURL, VpnCasBaseURL+"/")
	if rest == vpnURL {
		return "", ""
	}
	parts := strings.SplitN(rest, "/", 3)
	if len(parts) < 2 {
		return "", ""
	}
	protocol := parts[0]
	hash := parts[1]

	// 从 hash 反查域名
	if _, info, ok := types.VpnHashToSystem(hash, protocol); ok {
		return info.Host, protocol
	}

	// 尝试从 hash 解密域名
	domain, err := types.VpnHashToDomain(hash)
	if err == nil && domain != "" {
		return domain, protocol
	}

	return "", ""
}

// isVpnLoginPage 检查响应是否为登录页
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
