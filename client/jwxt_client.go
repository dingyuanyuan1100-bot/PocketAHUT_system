package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
)

// JwxtClient 教务系统 HTTP 客户端，只负责请求发送，不负责会话管理
type JwxtClient struct {
	httpClient *resty.Client
	transport  *http.Transport
}

// NewJwxtClient 初始化教务系统客户端
func NewJwxtClient(transport *http.Transport) JwxtClient {
	httpClient := resty.New().
		SetBaseURL(common.JwxtBaseURL).
		SetTimeout(15 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{
			"User-Agent":   common.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		}).
		SetTransport(transport)

	common.SetProxyFromEnv(httpClient)

	return JwxtClient{
		httpClient: httpClient,
		transport:  transport,
	}
}

// ---------- HTTP 协议交互 ----------

// JwxtLogin 教务系统登录，返回 session cookies（不含 Redis 持久化）
func (c *JwxtClient) JwxtLogin(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	encoded := BuildEncoded(sysUserAccount, password)

	formData := url.Values{}
	formData.Set("userAccount", sysUserAccount)
	formData.Set("userPassword", "")
	formData.Set("encoded", encoded)
	formData.Set("pwdstr1", "")
	formData.Set("pwdstr2", "")

	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	loginClient := resty.New().
		SetBaseURL(common.JwxtBaseURL).
		SetTimeout(15 * time.Second).
		SetCookieJar(jar).
		SetTransport(c.transport).
		SetHeaders(map[string]string{
			"User-Agent":   common.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		})
	common.SetProxyFromEnv(loginClient)

	var sessionID string
	const maxRetries = 2
	for i := range maxRetries {
		resp, err := loginClient.R().
			SetHeader("Content-Type", "application/x-www-form-urlencoded").
			SetBody(formData.Encode()).
			Post(common.JwxtLoginURL)
		if err != nil {
			return nil, fmt.Errorf("登录请求失败: %w", err)
		}

		bodyStr := string(resp.Body())
		if strings.Contains(bodyStr, "<title>登录</title>") {
			if i < maxRetries-1 {
				time.Sleep(time.Second)
				continue
			}
			return nil, errors.New("多次登录失败，请稍后重试")
		}

		if strings.Contains(resp.RawResponse.Request.URL.String(), "xsMain.jsp") {
			u, _ := url.Parse(common.JwxtBaseURL)
			for _, cookie := range jar.Cookies(u) {
				if cookie.Name == "JSESSIONID" {
					sessionID = cookie.Value
					break
				}
			}
			if sessionID != "" {
				break
			}
		}

		if i == 0 {
			return nil, fmt.Errorf("登录异常，状态码: %d", resp.StatusCode())
		}
	}

	if sessionID == "" {
		return nil, errors.New("登录成功但未获取到 session")
	}

	u, _ := url.Parse(common.JwxtBaseURL)
	cookies := make(map[string]string, len(jar.Cookies(u)))
	for _, c := range jar.Cookies(u) {
		cookies[c.Name] = c.Value
	}
	return cookies, nil
}

// DoRequest 执行一次教务系统请求，返回响应体和更新的 JSESSIONID（如有变化）
func (c *JwxtClient) DoRequest(ctx context.Context, cookies map[string]string, method, path string, params map[string]string) (body []byte, newSessionID string, err error) {
	req := c.httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	if params != nil {
		req.SetQueryParams(params)
	}

	var resp *resty.Response
	switch strings.ToUpper(method) {
	case "GET":
		resp, err = req.Get(path)
	case "POST":
		resp, err = req.Post(path)
	default:
		return nil, "", fmt.Errorf("不支持的请求方法: %s", method)
	}
	if err != nil {
		return nil, "", err
	}

	for _, cookie := range resp.Cookies() {
		if cookie.Name == "JSESSIONID" {
			return resp.Body(), cookie.Value, nil
		}
	}
	return resp.Body(), "", nil
}

// Logout 执行登出 HTTP 请求
func (c *JwxtClient) Logout(ctx context.Context, cookies map[string]string) error {
	req := c.httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	_, err := req.Get("/logout")
	return err
}

// ---------- 工具函数 ----------

// BuildEncoded 构建登录凭证（纯函数）
func BuildEncoded(sysUserAccount, password string) string {
	return common.Base64Encode(sysUserAccount) + "%%%" + common.Base64Encode(password)
}

// IsSessionExpired 检查响应是否表示 session 过期（响应为登录页）
func IsSessionExpired(body []byte) bool {
	s := string(body)
	return strings.Contains(s, "<title>登录</title>") ||
		strings.Contains(s, "LoginToXk") ||
		strings.Contains(s, "请先登录系统")
}
