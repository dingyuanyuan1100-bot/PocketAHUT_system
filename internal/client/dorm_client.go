package client

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/password"
	dormDomain "github.com/domye/campus/internal/dorm/domain"
	"github.com/go-resty/resty/v2"
)

type DormClient struct {
	httpClient *resty.Client
}

// NewDormClient 初始化 dorn 客户端
func NewDormClient(transport *http.Transport, proxyURL string) DormClient {
	httpClient := resty.New().
		SetBaseURL(constants.DormBaseURL).
		SetTimeout(httputil.DefaultHTTPTimeout).
		SetRetryCount(httputil.DefaultRetryCount).
		SetRetryWaitTime(httputil.DefaultRetryWaitTime).
		SetHeader("User-Agent", constants.UA).
		SetTransport(transport).
		OnBeforeRequest(httputil.InjectForgedIpHeaders)

	httputil.SetProxyFromEnv(httpClient, proxyURL)

	return DormClient{httpClient: httpClient}
}

// ---------- HTTP 协议交互 ----------

// DormLogin 登录晚寝系统，返回登录响应（不含 Redis 持久化）
func (c DormClient) DormLogin(sysUserAccount, pwd string) (*dormDomain.DormLoginResponse, error) {
	var result dormDomain.DormLoginResponse
	var errResp map[string]any

	resp, err := c.httpClient.R().
		SetHeaders(map[string]string{
			"Authorization": constants.DormBasicAuth,
			"Content-Type":  "application/x-www-form-urlencoded",
		}).
		SetFormData(map[string]string{
			"tenantId":   "000000",
			"username":   sysUserAccount,
			"password":   password.MD5Hash(pwd),
			"type":       "account",
			"grant_type": "password",
			"scope":      "all",
		}).
		SetResult(&result).
		SetError(&errResp).
		Post("/api/flySource-auth/oauth/token")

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
func (c DormClient) DoSignedRequest(token, method, path string, params map[string]string, body, result any) (int, error) {
	parsedURL, _ := url.Parse(path)
	apiPath := parsedURL.Path

	req := c.httpClient.R().
		SetHeader("FlySource-Auth", "bearer "+token).
		SetHeader("FlySource-sign", GenerateDormSign(apiPath, token))

	if params != nil {
		req.SetQueryParams(params)
	}
	if body != nil {
		req.SetBody(body)
	}

	var errResp map[string]any
	req.SetError(&errResp)
	if result != nil {
		req.SetResult(result)
	}

	var resp *resty.Response
	var err error
	switch strings.ToUpper(method) {
	case "GET":
		resp, err = req.Get(path)
	case "POST":
		resp, err = req.Post(path)
	default:
		return 0, fmt.Errorf("不支持的请求方法: %s", method)
	}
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
	return finalHash + "1." + base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%d", timestamp)))
}
