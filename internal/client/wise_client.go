package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"regexp"

	"github.com/domye/campus/pkg/httputil"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/go-resty/resty/v2"
)

const wiseBaseURL = "https://88wise.com"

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

	loc := portalResp.Header.Get("Location")
	re := regexp.MustCompile(`code=(\d+)&state=([0-9a-zA-Z]+)`)
	matches := re.FindStringSubmatch(loc)
	if len(matches) < 3 {
		return nil, fmt.Errorf("入口302无code/state: %s", loc)
	}
	code, state := matches[1], matches[2]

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
