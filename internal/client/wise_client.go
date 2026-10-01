package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/strutil"

	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/pkg/operationoutcome"
)

const wiseBaseURL = "https://88wise.com"

var codeStateRe = regexp.MustCompile(`code=(\d+)&state=([0-9a-zA-Z]+)`)

// WiseClient 88wise 社慧通客户端。
// 并发安全：底层 *http.Client 支持并发调用。
type WiseClient struct {
	httpClient *http.Client
}

// NewWiseClient 初始化 88wise 客户端。
// 与 resty 主客户端一致显式设超时：NoRedirectClient 不自带 Timeout，
// 而 wise 各 handler 传的是无 deadline 的 c.Request.Context()，
// 上游挂起时 handler 协程会被长期占用。
func NewWiseClient(transport *http.Transport) WiseClient {
	httpClient := httputil.NoRedirectClient(transport)
	httpClient.Timeout = httputil.DefaultHTTPTimeout
	return WiseClient{httpClient: httpClient}
}

// wiseResponse 88wise 通用响应信封
type wiseResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// doRequestWithOutcome 发起 API 请求，解析响应信封并校验 code。
// mutation=true 时，只有越过 http.Client.Do dispatch 后无法判定结果的错误才标 UNKNOWN。
func (c WiseClient) doRequestWithOutcome(ctx context.Context, method, path string, body any, cookies map[string]string, mutation bool) (*wiseResponse, error) {
	bodyReader, err := wiseRequestBody(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, wiseBaseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	setWiseHeaders(req, cookies)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, operationoutcome.MarkIfMutation(fmt.Errorf("请求失败: %w", err), mutation)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP 状态码: %d", resp.StatusCode)
	}

	var envelope wiseResponse
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, operationoutcome.MarkIfMutation(fmt.Errorf("解析响应信封失败: %w", err), mutation)
	}
	if envelope.Code != 0 {
		return nil, &wiseDomain.WiseAPIError{Code: envelope.Code, Msg: envelope.Msg}
	}
	return &envelope, nil
}

// wiseRequestBody 把请求体序列化为 Body reader；body 为 nil 时返回空 reader。
func wiseRequestBody(body any) (*strings.Reader, error) {
	if body == nil {
		return strings.NewReader(""), nil
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("序列化请求体失败: %w", err)
	}
	return strings.NewReader(string(b)), nil
}

// setWiseHeaders 设置 88wise 客户端固定的请求头与 Cookie。
func setWiseHeaders(req *http.Request, cookies map[string]string) {
	req.Header.Set("Content-Type", mimeJSON)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 16; MEIZU 20 Pro) AppleWebKit/537.36 Mobile Safari/537.36 SuperApp")
	req.Header.Set("X-Requested-With", "com.supwisdom.AHUT")
	req.Header.Set("Origin", "https://88wise.com")
	req.Header.Set("Referer", "https://88wise.com/m/user/")
	for name, value := range cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
}

func (c WiseClient) doRequest(ctx context.Context, method, path string, body any, cookies map[string]string) (*wiseResponse, error) {
	return c.doRequestWithOutcome(ctx, method, path, body, cookies, false)
}

// Login 建立 88wise 会话（入口302 + code2SessionH5），返回完整会话（cookies + 站点/钱包号）。
func (c WiseClient) Login(ctx context.Context, portalURL, token string) (*wiseDomain.Session, error) {
	// 1. 入口302 — 捕获 Location 和 Set-Cookie
	portalReq, err := http.NewRequestWithContext(ctx, "GET", portalURL+"&token="+token, nil)
	if err != nil {
		return nil, fmt.Errorf("创建入口请求失败: %w", err)
	}
	portalReq.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 16; MEIZU 20 Pro) AppleWebKit/537.36 Mobile Safari/537.36 SuperApp")
	portalReq.Header.Set("X-Requested-With", "com.supwisdom.AHUT")
	portalReq.AddCookie(&http.Cookie{Name: "userToken", Value: token})

	portalResp, err := c.httpClient.Do(portalReq)
	if err != nil {
		return nil, fmt.Errorf("入口请求失败: %w", err)
	}
	portalResp.Body.Close()
	cookies := make(map[string]string)
	for _, ck := range portalResp.Cookies() {
		cookies[ck.Name] = ck.Value
	}
	cookies["userToken"] = token

	loc := portalResp.Header.Get("Location")
	matches := codeStateRe.FindStringSubmatch(loc)
	if len(matches) < 3 {
		return nil, fmt.Errorf("入口302无code/state: status=%d, location=%s", portalResp.StatusCode, loc)
	}
	code, state := matches[1], matches[2]

	// 2. code2SessionH5
	env, err := c.doRequest(ctx, http.MethodPost, "/api/userApp/oauth/code2SessionH5",
		wiseDomain.Code2SessionRequest{Type: wiseDomain.OAuthType, Code: code, State: state}, cookies)
	if err != nil {
		return nil, fmt.Errorf("code2Session失败: %w", err)
	}
	var data wiseDomain.Code2SessionResponse
	if err := json.Unmarshal(env.Data, &data); err != nil {
		return nil, fmt.Errorf("解析 code2Session 数据失败: %w", err)
	}
	return &wiseDomain.Session{
		PortalURL: data.Portal.URL,
		SiteID:    data.User.OriginSiteID,
		PurseNum:  data.User.OriginPurseNum,
		Cookies:   cookies,
	}, nil
}

// ScanPos 扫码识别设备
func (c WiseClient) ScanPos(ctx context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error) {
	envelope, err := c.doRequest(ctx, http.MethodPost, "/api/userApp/portal/scanPos",
		wiseDomain.ScanPosRequest{URL: portalURL}, cookies)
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
	path := strutil.Build("/api/userApp/site/", strconv.Itoa(siteID), ".wise/config/quote/", strconv.Itoa(posMode), "/", strconv.Itoa(num), ".wise")
	envelope, err := c.doRequest(ctx, http.MethodGet, path, nil, cookies)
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
	path := strutil.Build("/api/userApp/site/", strconv.Itoa(siteID), ".wise/purse/", strconv.Itoa(purseNum), ".wise/select")
	envelope, err := c.doRequest(ctx, http.MethodPost, path, struct{}{}, cookies)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Purse wiseDomain.PurseInfo `json:"Purse"`
	}
	if err := json.Unmarshal(envelope.Data, &resp); err != nil {
		return nil, fmt.Errorf("解析钱包数据失败: %w", err)
	}
	return &resp.Purse, nil
}

// StartOrder 发起订单（支付），返回订单详情
func (c WiseClient) StartOrder(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) (*wiseDomain.StartOrderResponse, error) {
	envelope, err := c.doRequestWithOutcome(ctx, http.MethodPost, "/api/userApp/purse/selected/startOrder", req, cookies, true)
	if err != nil {
		return nil, err
	}
	var data wiseDomain.StartOrderResponse
	if err := json.Unmarshal(envelope.Data, &data); err != nil {
		return nil, operationoutcome.MarkEffectUnknown(fmt.Errorf("解析 startOrder 数据失败: %w", err))
	}
	if data.Serial == "" {
		return nil, operationoutcome.MarkEffectUnknown(fmt.Errorf("startOrder 成功响应缺少订单号"))
	}
	return &data, nil
}

// CmdCtrlOrderPort 控制设备端口（开始/暂停/结束）
func (c WiseClient) CmdCtrlOrderPort(ctx context.Context, req *wiseDomain.CmdCtrlOrderPortRequest, cookies map[string]string) error {
	_, err := c.doRequestWithOutcome(ctx, http.MethodPost, "/api/userApp/purse/selected/order/cmdCtrlOrderPort", req, cookies, true)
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
