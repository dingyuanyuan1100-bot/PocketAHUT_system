package client

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	"golang.org/x/net/publicsuffix"
)

type JwxtClient struct {
	BaseClient
	transport *http.Transport
	proxyURL  string
}

func NewJwxtClient(transport *http.Transport, proxyURL string) *JwxtClient {
	httpClient := httputil.NewRestyClient(constants.JwxtBaseURL, transport, proxyURL, map[string]string{
		"User-Agent":   constants.UA,
		"Content-Type": "application/x-www-form-urlencoded",
	})

	return &JwxtClient{
		BaseClient: NewBaseClient(httpClient),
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
	req := c.NewRequest(ctx, WithCookies(cookies))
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
	loginClient := httputil.NewLoginClient(constants.JwxtBaseURL, c.transport, c.proxyURL, httputil.DefaultHTTPTimeout, jar, map[string]string{"User-Agent": constants.UA, "Content-Type": "application/x-www-form-urlencoded"})

	baseURL, _ := url.Parse(constants.JwxtBaseURL)

	var sessionID string
	for attempt := range 2 {
		resp, err := loginClient.R().SetContext(ctx).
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
			sessionID = extractSessionID(jar, baseURL)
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

	return collectCookies(jar, baseURL), nil
}

// extractSessionID 从 cookie jar 中取出 jwxt 会话 Cookie 值；缺失返回空串。
func extractSessionID(jar *cookiejar.Jar, baseURL *url.URL) string {
	for _, cookie := range jar.Cookies(baseURL) {
		if cookie.Name == constants.JwxtCookieSession {
			return cookie.Value
		}
	}
	return ""
}

// collectCookies 把 cookie jar 中的 Cookie 展开为 name→value 映射。
func collectCookies(jar *cookiejar.Jar, baseURL *url.URL) map[string]string {
	cookies := jar.Cookies(baseURL)
	result := make(map[string]string, len(cookies))
	for _, cookie := range cookies {
		result[cookie.Name] = cookie.Value
	}
	return result
}

func (c *JwxtClient) doDirect(ctx context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
	req := c.NewRequest(ctx, WithCookies(cookies), WithQuery(params))

	resp, err := doByMethod(req, method, path)
	if err != nil {
		return nil, "", err
	}

	for _, cookie := range resp.Cookies() {
		if cookie.Name == constants.JwxtCookieSession {
			return resp.Body(), cookie.Value, nil
		}
	}
	return resp.Body(), "", nil
}

// ---------- 工具函数 ----------

func BuildEncoded(sysUserAccount, pwd string) string {
	return base64.StdEncoding.EncodeToString([]byte(sysUserAccount)) + "%%%" + base64.StdEncoding.EncodeToString([]byte(pwd))
}
