package client

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	dormDomain "github.com/domye/campus/internal/dorm/domain"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/password"
)

type DormClient struct {
	BaseClient
	basicAuth string
}

// NewDormClient 初始化 dorm 客户端
func NewDormClient(transport *http.Transport, proxyURL, basicAuth string) DormClient {
	httpClient := httputil.NewRestyClient(DormBaseURL, transport, proxyURL, map[string]string{
		"User-Agent": UA,
	}).OnBeforeRequest(httputil.InjectForgedIPHeaders())

	return DormClient{BaseClient: NewBaseClient(httpClient), basicAuth: basicAuth}
}

// ---------- HTTP 协议交互 ----------

// DormLogin 登录晚寝系统，返回登录响应（不含 Redis 持久化）。
func (c DormClient) DormLogin(ctx context.Context, sysUserAccount, pwd string) (*dormDomain.DormLoginResponse, error) {
	var result dormDomain.DormLoginResponse
	var errResp map[string]any

	resp, err := c.NewRequest(ctx,
		WithHeaders(map[string]string{
			"Authorization": c.basicAuth,
			"Content-Type":  mimeForm,
		}),
		WithForm(map[string]string{
			"tenantId":   "000000",
			"username":   sysUserAccount,
			"password":   password.MD5Hash(pwd),
			"type":       "account",
			"grant_type": "password",
			"scope":      "all",
		}),
		WithResult(&result),
		WithError(&errResp),
	).Post("/api/flySource-auth/oauth/token")

	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	if !resp.IsSuccess() {
		if msg, ok := errResp["msg"].(string); ok {
			return nil, errors.New(msg)
		}
		return nil, fmt.Errorf("登录失败: %s", resp.Status())
	}
	if result.RefreshToken == "" {
		return nil, errors.New("登录失败，未获取到 token")
	}
	return &result, nil
}

// DoSignedRequest 执行一次带签名的 HTTP 请求，返回状态码和响应体
// result 为可选的响应体反序列化目标（resty 的 SetResult）
func (c DormClient) DoSignedRequest(ctx context.Context, token, method, path string, params map[string]string, body, result any) (int, error) {
	parsedURL, err := url.Parse(path)
	if err != nil {
		// 出错时 parsedURL 为 nil，直接取 .Path 会 nil 解引用。
		return 0, fmt.Errorf("非法请求路径 %q: %w", path, err)
	}
	apiPath := parsedURL.Path

	var errResp map[string]any
	req := c.NewRequest(ctx,
		WithQuery(params),
		WithBody(body),
		WithResult(result),
		WithError(&errResp),
	)
	req.SetHeader("FlySource-Auth", "bearer "+token)
	req.SetHeader("FlySource-sign", GenerateDormSign(apiPath, token))

	resp, err := doByMethod(req, method, path)
	if err != nil {
		return 0, err
	}

	// 尝试反序列化错误响应到 result（某些接口以非 200 返回错误结构）
	if !resp.IsSuccess() && result != nil {
		if err := json.Unmarshal(resp.Body(), result); err == nil {
			return resp.StatusCode(), nil
		}
	}

	return resp.StatusCode(), nil
}

// ---------- 工具函数 ----------

// GenerateDormSign 生成签名（纯函数）
func GenerateDormSign(apiPath, token string) string {
	timestamp := time.Now().UnixMilli()
	apiURL := apiPath + "?sign="
	innerHash := password.MD5Hash(fmt.Sprintf("%d%s", timestamp, token))
	finalHash := password.MD5Hash(apiURL + innerHash)
	return finalHash + "1." + base64.StdEncoding.EncodeToString(fmt.Appendf(nil, "%d", timestamp))
}
