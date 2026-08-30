package client

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/domye/campus/pkg/httputil"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/go-resty/resty/v2"
)

const (
	wiseBaseURL      = "https://88wise.com"
	casLoginURL      = "https://cas.paas.ahut.edu.cn/cas/login"
	superappService  = "https://superapp.paas.ahut.edu.cn/pages/tab/index/index"
)

// WiseClient 88wise 社慧通客户端。
// 并发安全：底层 *resty.Client 支持并发调用。
type WiseClient struct {
	BaseClient
}

// NewWiseClient 初始化 88wise 客户端
func NewWiseClient(transport *http.Transport, proxyURL string) WiseClient {
	httpClient := httputil.NewRestyClient(wiseBaseURL, transport, proxyURL, map[string]string{
		"Content-Type":     "application/json",
		"Accept":           "*/*",
		"User-Agent":       "Mozilla/5.0 (Linux; Android 16; MEIZU 20 Pro) AppleWebKit/537.36",
		"X-Requested-With": "com.supwisdom.AHUT",
	})
	return WiseClient{BaseClient: NewBaseClient(httpClient)}
}

// wiseResponse 88wise 通用响应信封
type wiseResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// doRequest 发起请求并返回原始响应字节
func (c WiseClient) doRequest(ctx context.Context, method, path string, body any, cookies map[string]string) (*wiseResponse, error) {
	opts := []RequestOption{
		func(req *resty.Request) {
			req.SetHeader("User-Agent", "Mozilla/5.0 (Linux; Android 16; MEIZU 20 Pro) AppleWebKit/537.36 Mobile Safari/537.36 SuperApp")
			req.SetHeader("X-Requested-With", "com.supwisdom.AHUT")
			req.SetHeader("Origin", "https://88wise.com")
			req.SetHeader("Referer", "https://88wise.com/m/user/")
		},
	}
	if cookies != nil {
		opts = append(opts, func(req *resty.Request) {
			for name, value := range cookies {
				req.SetCookie(&http.Cookie{Name: name, Value: value, Domain: "88wise.com"})
			}
		})
	}
	req := c.NewRequest(ctx, opts...)
	if body != nil {
		req.SetBody(body)
	}
	resp, err := req.Execute(method, path)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("HTTP 状态码: %d", resp.StatusCode())
	}

	var envelope wiseResponse
	if err := json.Unmarshal(resp.Body(), &envelope); err != nil {
		return nil, fmt.Errorf("解析响应信封失败: %w, body: %s", err, string(resp.Body()))
	}
	if envelope.Code != 0 {
		return nil, &wiseDomain.WiseAPIError{Code: envelope.Code, Msg: envelope.Msg}
	}
	return &envelope, nil
}

// Login 建立 88wise 会话（入口302 + code2SessionH5），返回 cookies
func (c WiseClient) Login(ctx context.Context, portalURL, token string) (map[string]string, error) {
	// 1. 入口302（使用独立 http.Client 禁用自动重定向）
	httpClient := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	portalReq, err := http.NewRequestWithContext(ctx, "GET", portalURL+"&token="+token, nil)
	if err != nil {
		return nil, fmt.Errorf("创建入口请求失败: %w", err)
	}
	portalReq.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 16; MEIZU 20 Pro) AppleWebKit/537.36 Mobile Safari/537.36 SuperApp")
	portalReq.Header.Set("X-Requested-With", "com.supwisdom.AHUT")
	portalReq.AddCookie(&http.Cookie{Name: "userToken", Value: token})

	portalResp, err := httpClient.Do(portalReq)
	if err != nil {
		return nil, fmt.Errorf("入口请求失败: %w", err)
	}
	portalResp.Body.Close()
	cookies := make(map[string]string)
	for _, ck := range portalResp.Cookies() {
		cookies[ck.Name] = ck.Value
	}
	cookies["userToken"] = token

	// 2. 获取 code/state
	loc := portalResp.Header.Get("Location")
	re := regexp.MustCompile(`code=(\d+)&state=([0-9a-zA-Z]+)`)
	matches := re.FindStringSubmatch(loc)
	if len(matches) < 3 {
		return nil, fmt.Errorf("入口302无code/state: %s", loc)
	}
	code, state := matches[1], matches[2]

	// 3. code2SessionH5
	env, err := c.doRequest(ctx, http.MethodPost, "/api/userApp/oauth/code2SessionH5",
		wiseDomain.Code2SessionRequest{Type: 7, Code: code, State: state}, cookies)
	if err != nil {
		return nil, fmt.Errorf("code2Session失败: %w", err)
	}
	if env.Code != 0 {
		return nil, &wiseDomain.WiseAPIError{Code: env.Code, Msg: env.Msg}
	}
	return cookies, nil
}

// LoginByCAS 通过 CAS 登录获取 idToken（智慧校园 JWT）
// 协议：GET /cas/login?service=... → 获取 execution → POST 明文密码 → 302 ticket → 解码 idToken
func (c WiseClient) LoginByCAS(ctx context.Context, username, password string) (string, error) {
	service := "https%3A%2F%2Fsuperapp.paas.ahut.edu.cn%2Fpages%2Ftab%2Findex%2Findex"
	loginURL := fmt.Sprintf("%s?service=%s", casLoginURL, service)

	// 1. GET 登录页获取 execution（使用独立 http.Client 避免代理干扰）
	httpClient := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(ctx, "GET", loginURL, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("获取CAS登录页失败: %w", err)
	}
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(resp.Body)
	body := string(bodyBytes)
	executionRe := regexp.MustCompile(`name="execution"[^>]*value="([^"]*)"`)
	matches := executionRe.FindStringSubmatch(body)
	if len(matches) < 2 {
		return "", fmt.Errorf("CAS登录页无execution字段，响应长度: %d", len(body))
	}
	execution := matches[1]

	// 2. POST 登录（明文密码，使用独立 http.Client 禁用自动重定向）
	loginHTTPClient := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	loginForm := url.Values{}
	loginForm.Set("username", username)
	loginForm.Set("password", password)
	loginForm.Set("captcha", "")
	loginForm.Set("mfaState", "")
	loginForm.Set("currentMenu", "1")
	loginForm.Set("failN", "-1")
	loginForm.Set("execution", execution)
	loginForm.Set("_eventId", "submit")
	loginForm.Set("submit", "Login1")

	loginReq, err := http.NewRequestWithContext(ctx, "POST", loginURL, strings.NewReader(loginForm.Encode()))
	if err != nil {
		return "", fmt.Errorf("创建登录请求失败: %w", err)
	}
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loginReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	loginResp, err := loginHTTPClient.Do(loginReq)
	if err != nil {
		return "", fmt.Errorf("CAS登录请求失败: %w", err)
	}
	loginResp.Body.Close()
	loc := loginResp.Header.Get("Location")
	if !strings.Contains(loc, "ticket=") {
		if len(loc) > 100 {
			loc = loc[:100]
		}
		return "", fmt.Errorf("CAS登录失败，无ticket: %s", loc)
	}

	// 3. 提取 ticket 并解码 idToken
	ticket := loc[strings.Index(loc, "ticket=")+7:]
	if idx := strings.Index(ticket, "&"); idx > 0 {
		ticket = ticket[:idx]
	}
	// URL decode
	ticket, _ = url.QueryUnescape(ticket)

	// 解码 JWT payload
	parts := strings.Split(ticket, ".")
	if len(parts) < 2 {
		return "", fmt.Errorf("ticket格式非法")
	}
	payloadB64 := parts[1]
	// 添加 padding
	if len(payloadB64)%4 != 0 {
		payloadB64 += strings.Repeat("=", 4-len(payloadB64)%4)
	}
	// URL-safe base64 decode
	payloadB64 = strings.NewReplacer("-", "+", "_", "/").Replace(payloadB64)
	payload, err := base64.StdEncoding.DecodeString(payloadB64)
	if err != nil {
		return "", fmt.Errorf("解码ticket payload失败: %w", err)
	}
	var claims struct {
		IDToken string `json:"idToken"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", fmt.Errorf("解析ticket claims失败: %w", err)
	}
	if claims.IDToken == "" {
		return "", fmt.Errorf("ticket中无idToken")
	}
	return claims.IDToken, nil
}

// ---------- 业务接口 ----------

// Code2Session OAuth code 换 session
func (c WiseClient) Code2Session(ctx context.Context, code, state string, cookies map[string]string) (*wiseDomain.Code2SessionResponse, error) {
	reqBody := wiseDomain.Code2SessionRequest{Type: 7, Code: code, State: state}
	envelope, err := c.doRequest(ctx, http.MethodPost, "/api/userApp/oauth/code2SessionH5", reqBody, cookies)
	if err != nil {
		return nil, err
	}
	var data wiseDomain.Code2SessionResponse
	if err := json.Unmarshal(envelope.Data, &data); err != nil {
		return nil, fmt.Errorf("解析 code2Session 数据失败: %w", err)
	}
	return &data, nil
}

// ScanPos 扫码识别设备
func (c WiseClient) ScanPos(ctx context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error) {
	reqBody := wiseDomain.ScanPosRequest{URL: portalURL}
	envelope, err := c.doRequest(ctx, http.MethodPost, "/api/userApp/portal/scanPos", reqBody, cookies)
	if err != nil {
		return nil, err
	}
	var data wiseDomain.ScanPosResponse
	if err := json.Unmarshal(envelope.Data, &data); err != nil {
		return nil, fmt.Errorf("解析 scanPos 数据失败: %w", err)
	}
	return &data, nil
}

// GetQuote 获取计费模板
func (c WiseClient) GetQuote(ctx context.Context, siteID, posMode, num int, cookies map[string]string) (*wiseDomain.QuoteResponse, error) {
	url := fmt.Sprintf("/api/userApp/site/%d.wise/config/quote/%d/%d.wise", siteID, posMode, num)
	envelope, err := c.doRequest(ctx, http.MethodGet, url, nil, cookies)
	if err != nil {
		return nil, err
	}
	var data wiseDomain.QuoteResponse
	if err := json.Unmarshal(envelope.Data, &data); err != nil {
		return nil, fmt.Errorf("解析 quote 数据失败: %w", err)
	}
	return &data, nil
}

// SelectPurse 选择并查询一卡通钱包（余额）
func (c WiseClient) SelectPurse(ctx context.Context, siteID, purseNum int, cookies map[string]string) (*wiseDomain.PurseInfo, error) {
	url := fmt.Sprintf("/api/userApp/site/%d.wise/purse/%d.wise/select", siteID, purseNum)
	envelope, err := c.doRequest(ctx, http.MethodPost, url, struct{}{}, cookies)
	if err != nil {
		return nil, err
	}
	// 88wise 响应格式: {"code":0,"data":{"Purse":{...}}}
	var resp struct {
		Purse wiseDomain.PurseInfo `json:"Purse"`
	}
	if err := json.Unmarshal(envelope.Data, &resp); err != nil {
		return nil, fmt.Errorf("解析钱包数据失败: %w", err)
	}
	return &resp.Purse, nil
}

// StartOrder 发起订单（支付）
func (c WiseClient) StartOrder(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) error {
	_, err := c.doRequest(ctx, http.MethodPost, "/api/userApp/purse/selected/startOrder", req, cookies)
	return err
}

// QueryOrderList 查询当日订单列表
func (c WiseClient) QueryOrderList(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error) {
	envelope, err := c.doRequest(ctx, http.MethodGet, "/api/userApp/purse/selected/order/list?today=1", nil, cookies)
	if err != nil {
		return nil, err
	}
	var data []wiseDomain.OrderListResponse
	if err := json.Unmarshal(envelope.Data, &data); err != nil {
		return nil, fmt.Errorf("解析订单列表数据失败: %w", err)
	}
	return data, nil
}

// CmdQueryOrderList 查询设备当前运行订单
func (c WiseClient) CmdQueryOrderList(ctx context.Context, posID int, cookies map[string]string) error {
	url := fmt.Sprintf("/api/userApp/purse/selected/pos/%d.wise/cmdQueryOrderList", posID)
	_, err := c.doRequest(ctx, http.MethodPost, url, struct{}{}, cookies)
	return err
}
