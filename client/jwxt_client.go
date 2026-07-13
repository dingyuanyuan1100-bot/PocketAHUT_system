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

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/password"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
)

type JwxtClient struct {
	httpClient *resty.Client
	transport  *http.Transport
	proxyURL   string
}

func NewJwxtClient(transport *http.Transport, proxyURL string) *JwxtClient {
	httpClient := resty.New().
		SetBaseURL(constants.JwxtBaseURL).
		SetTimeout(15 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{
			"User-Agent":   constants.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		}).
		SetTransport(transport)
	httputil.SetProxyFromEnv(httpClient, proxyURL)

	return &JwxtClient{
		httpClient: httpClient,
		transport:  transport,
		proxyURL:   proxyURL,
	}
}

// ---------- JwxtGateway 实现 ----------

// JwxtLogin 教务系统登录（直连模式）。
func (c *JwxtClient) JwxtLogin(ctx context.Context, sysUserAccount, pwd string) (map[string]string, error) {
	return c.loginDirect(ctx, sysUserAccount, pwd)
}

func (c *JwxtClient) DoRequest(ctx context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
	return c.doDirect(ctx, cookies, method, path, params)
}

func (c *JwxtClient) Logout(ctx context.Context, cookies map[string]string) error {
	req := c.httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	_, err := req.Get("/logout")
	return err
}

// ---------- 直连模式 ----------

func (c *JwxtClient) loginDirect(ctx context.Context, sysUserAccount, pwd string) (map[string]string, error) {
	encoded := BuildEncoded(sysUserAccount, pwd)
	formData := url.Values{
		"userAccount":  {sysUserAccount},
		"userPassword": {""},
		"encoded":      {encoded},
		"pwdstr1":      {""},
		"pwdstr2":      {""},
	}

	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	loginClient := resty.New().
		SetBaseURL(constants.JwxtBaseURL).SetTimeout(15 * time.Second).SetCookieJar(jar).
		SetTransport(c.transport).
		SetHeaders(map[string]string{"User-Agent": constants.UA, "Content-Type": "application/x-www-form-urlencoded"})
	httputil.SetProxyFromEnv(loginClient, c.proxyURL)

	var sessionID string
	for attempt := 0; attempt < 2; attempt++ {
		resp, err := loginClient.R().
			SetHeader("Content-Type", "application/x-www-form-urlencoded").
			SetBody(formData.Encode()).
			Post(constants.JwxtLoginURL)
		if err != nil {
			return nil, fmt.Errorf("登录失败: %w", err)
		}

		bodyStr := string(resp.Body())
		if strings.Contains(bodyStr, "<title>登录</title>") {
			if attempt == 0 {
				time.Sleep(time.Second)
				continue
			}
			return nil, errors.New("多次登录失败")
		}

		if strings.Contains(resp.RawResponse.Request.URL.String(), "xsMain.jsp") {
			baseURL, _ := url.Parse(constants.JwxtBaseURL)
			for _, cookie := range jar.Cookies(baseURL) {
				if cookie.Name == "JSESSIONID" {
					sessionID = cookie.Value
					break
				}
			}
			if sessionID != "" {
				break
			}
		}

		if attempt == 0 {
			return nil, fmt.Errorf("登录异常: %d", resp.StatusCode())
		}
	}

	if sessionID == "" {
		return nil, errors.New("未获取到 session")
	}

	baseURL, _ := url.Parse(constants.JwxtBaseURL)
	result := make(map[string]string, len(jar.Cookies(baseURL)))
	for _, cookie := range jar.Cookies(baseURL) {
		result[cookie.Name] = cookie.Value
	}
	return result, nil
}

func (c *JwxtClient) doDirect(ctx context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
	return doDirectWithClient(c.httpClient, ctx, cookies, method, path, params)
}

// doDirectWithClient 使用指定的 resty 客户端执行直连请求，供自定义超时场景复用。
func doDirectWithClient(httpClient *resty.Client, ctx context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
	req := httpClient.R().SetContext(ctx)
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	if params != nil {
		req.SetQueryParams(params)
	}

	var resp *resty.Response
	var err error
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

// DoRequestTimeout 使用自定义超时执行请求，适用于上游响应较慢的场景（如 PDF 下载）。
func (c *JwxtClient) DoRequestTimeout(ctx context.Context, cookies map[string]string, method, path string, params map[string]string, timeout time.Duration) ([]byte, string, error) {
	timeoutClient := resty.New().
		SetBaseURL(constants.JwxtBaseURL).
		SetTimeout(timeout).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{
			"User-Agent":   constants.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		}).
		SetTransport(c.transport)
	httputil.SetProxyFromEnv(timeoutClient, c.proxyURL)
	return doDirectWithClient(timeoutClient, ctx, cookies, method, path, params)
}

// ---------- 工具函数 ----------

func BuildEncoded(sysUserAccount, pwd string) string {
	return password.Base64Encode(sysUserAccount) + "%%%" + password.Base64Encode(pwd)
}


