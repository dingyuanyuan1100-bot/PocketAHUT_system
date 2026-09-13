package client

import (
	"context"
	"net/http"

	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

// 媒体类型取值：多个上游客户端的 Content-Type / Accept 共用，避免同包内重复字面量（goconst 门槛）。
const (
	mimeJSON = "application/json"
	mimeForm = "application/x-www-form-urlencoded"
)

// RequestOption 配置一次请求的公共设置（函数式选项，避免长参数列表）。
type RequestOption func(*resty.Request)

// WithCookies 注入 cookie 集合。
func WithCookies(cookies map[string]string) RequestOption {
	return func(req *resty.Request) { httputil.SetCookies(req, cookies) }
}

// WithHeaders 注入额外 header。
func WithHeaders(headers map[string]string) RequestOption {
	return func(req *resty.Request) { req.SetHeaders(headers) }
}

// WithQuery 设置查询参数；params 为 nil 时不设置（与原手写逻辑一致）。
func WithQuery(params map[string]string) RequestOption {
	if params == nil {
		return func(*resty.Request) {}
	}
	return func(req *resty.Request) { req.SetQueryParams(params) }
}

// WithForm 设置表单数据；form 为 nil 时不设置。
func WithForm(form map[string]string) RequestOption {
	if form == nil {
		return func(*resty.Request) {}
	}
	return func(req *resty.Request) { req.SetFormData(form) }
}

// WithBody 设置请求体；body 为 nil 时不设置。
func WithBody(body any) RequestOption {
	if body == nil {
		return func(*resty.Request) {}
	}
	return func(req *resty.Request) { req.SetBody(body) }
}

// WithResult 设置反序列化目标；result 为 nil 时不设置。
func WithResult(result any) RequestOption {
	if result == nil {
		return func(*resty.Request) {}
	}
	return func(req *resty.Request) { req.SetResult(result) }
}

// WithError 设置错误响应目标。
func WithError(errResp any) RequestOption {
	return func(req *resty.Request) { req.SetError(errResp) }
}

// BaseClient 封装 resty 客户端的公共请求构建，消除各 client 业务方法里手写的 HTTP 样板。
// 签名/登录/凭证/错误解析由各 client 自行处理（差异大，不强行统一）。
// 无共享可变状态；resty.Client 并发安全，故 BaseClient 可直接并发使用。
type BaseClient struct {
	httpClient *resty.Client
}

// NewBaseClient 基于已配置的 resty 客户端构造基座。
func NewBaseClient(httpClient *resty.Client) BaseClient {
	return BaseClient{httpClient: httpClient}
}

// NewRequest 产出已带 context 与公共设置的 resty 请求。
// 业务方在返回的请求上追加特有逻辑（如签名 header）后调用 doByMethod 完成分发。
func (b BaseClient) NewRequest(ctx context.Context, opts ...RequestOption) *resty.Request {
	req := b.httpClient.R().SetContext(ctx)
	for _, opt := range opts {
		opt(req)
	}
	return req
}

// Transport 返回底层客户端的 Transport，仅供复用共享 Transport 发起自建请求（如微信支付 302 抓取）使用。
func (b BaseClient) Transport() http.RoundTripper {
	return b.httpClient.GetClient().Transport
}

// BaseURL 返回底层客户端的 BaseURL，仅供拼接上游完整 URL 使用。
func (b BaseClient) BaseURL() string {
	return b.httpClient.BaseURL
}
