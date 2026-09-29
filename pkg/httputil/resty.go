package httputil

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	DefaultHTTPTimeout   = 30 * time.Second
	defaultRetryCount    = 2
	defaultRetryWaitTime = 500 * time.Millisecond
)

// SetCookies 将 cookie map 批量设置到 resty.Request 上
func SetCookies(req *resty.Request, cookies map[string]string) {
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
}

// automaticTransportRetryCondition restricts implicit transport retries to
// read-only HTTP methods. Resty v2 retries operation errors by default whenever
// RetryCount > 0, regardless of method; without this condition an already
// applied POST can be replayed after the connection drops before its response is
// observed. Mutating or semantically ambiguous requests must opt in explicitly.
func automaticTransportRetryCondition(resp *resty.Response, err error) bool {
	if err == nil || resp == nil || resp.Request == nil {
		return false
	}
	switch strings.ToUpper(resp.Request.Method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// ConfigureSafeTransportRetries enables bounded automatic retry while replacing
// Resty's method-agnostic operation-error retry with a read-only policy.
func ConfigureSafeTransportRetries(client *resty.Client) *resty.Client {
	return client.
		SetRetryCount(defaultRetryCount).
		SetRetryWaitTime(defaultRetryWaitTime).
		AddRetryCondition(automaticTransportRetryCondition)
}

// AllowExplicitTransportRetry marks one request as safe to repeat even when its
// HTTP verb is not read-only (for example, a provider's POST-shaped query). The
// caller owns the semantic proof that repeating the request cannot duplicate an
// external effect.
func AllowExplicitTransportRetry(req *resty.Request) *resty.Request {
	return req.AddRetryCondition(func(_ *resty.Response, err error) bool {
		return err != nil
	})
}

// NoRedirectClient 构造不跟随重定向的 http.Client。
// 上游以 302 + Location/Set-Cookie 承载结果时（如电费免密、dpai 探测、wise 回调），
// 需要停在首跳自行解析，同时复用共享 Transport。
func NoRedirectClient(transport http.RoundTripper) *http.Client {
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// NewRestyClient 创建统一配置的 resty 客户端：超时、受限重试、transport、代理。
func NewRestyClient(baseURL string, transport *http.Transport, proxyURL string, headers map[string]string) *resty.Client {
	client := resty.New().
		SetBaseURL(baseURL).
		SetTimeout(DefaultHTTPTimeout)
	ConfigureSafeTransportRetries(client)
	if transport != nil {
		client.SetTransport(transport)
	}
	if len(headers) > 0 {
		client.SetHeaders(headers)
	}
	return SetProxyFromEnv(client, proxyURL)
}

// NewLoginClient 创建登录型 resty 客户端：cookie jar + transport + timeout + headers + 代理。
// 与 NewRestyClient 的区别：不带隐式重试条件（登录重放需调用方显式控制），并支持 cookie jar。
// 跳转策略由调用方按需在返回的 client 上追加设置。
func NewLoginClient(baseURL string, transport *http.Transport, proxyURL string, timeout time.Duration, jar http.CookieJar, headers map[string]string) *resty.Client {
	client := resty.New().SetTimeout(timeout)
	if transport != nil {
		client.SetTransport(transport)
	}
	if jar != nil {
		client.SetCookieJar(jar)
	}
	if len(headers) > 0 {
		client.SetHeaders(headers)
	}
	if baseURL != "" {
		client.SetBaseURL(baseURL)
	}
	return SetProxyFromEnv(client, proxyURL)
}

// SetProxyFromEnv 根据代理设置代理。
// 若 proxyURL 为空，则从环境变量 CLIENT_HTTP_PROXY 读取。
func SetProxyFromEnv(c *resty.Client, proxyURL string) *resty.Client {
	if proxyURL == "" {
		proxyURL = os.Getenv("CLIENT_HTTP_PROXY")
	}
	if proxyURL != "" {
		c.SetProxy(proxyURL)
	}
	return c
}
