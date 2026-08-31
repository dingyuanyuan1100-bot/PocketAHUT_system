package client

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// CASLoginer CAS 登录协议接口，供 vpncas 与 wise 复用。
type CASLoginer interface {
	// LoginByCAS 通过 CAS 登录获取 idToken（智慧校园 JWT）。
	LoginByCAS(ctx context.Context, username, password, serviceURL string) (string, error)
}

// CasClient 直连 CAS 的 HTTP 客户端（不经 VPN 代理）。
// 并发安全：底层 *http.Client 支持并发调用。
type CasClient struct {
	httpClient *http.Client
	loginURL   string
}

// NewCasClient 创建直连 CAS 客户端。
// loginURL: CAS 登录页地址（如 https://cas.paas.ahut.edu.cn/cas/login）。
func NewCasClient(transport *http.Transport, loginURL string) *CasClient {
	return &CasClient{
		httpClient: &http.Client{
			Timeout:   30 * time.Second,
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		loginURL: loginURL,
	}
}

// LoginByCAS 通过 CAS 登录获取 idToken。
// serviceURL: CAS service 参数（登录成功后的回跳地址，需 URL 编码前传入）。
func (c *CasClient) LoginByCAS(ctx context.Context, username, password, serviceURL string) (string, error) {
	fullURL := fmt.Sprintf("%s?service=%s", c.loginURL, url.QueryEscape(serviceURL))

	// 1. GET 登录页获取 execution
	execution, err := c.fetchExecution(ctx, fullURL)
	if err != nil {
		return "", fmt.Errorf("获取CAS登录页失败: %w", err)
	}

	// 2. POST 登录获取 ticket
	ticket, err := c.submitLogin(ctx, fullURL, username, password, execution)
	if err != nil {
		return "", fmt.Errorf("CAS登录失败: %w", err)
	}

	// 3. 解码 idToken
	idToken, err := extractIDTokenFromTicket(ticket)
	if err != nil {
		return "", fmt.Errorf("解析idToken失败: %w", err)
	}
	return idToken, nil
}

func (c *CasClient) fetchExecution(ctx context.Context, loginURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", loginURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取登录页失败: %w", err)
	}

	executionRe := regexp.MustCompile(`name="execution"[^>]*value="([^"]*)"`)
	matches := executionRe.FindStringSubmatch(string(bodyBytes))
	if len(matches) < 2 {
		return "", fmt.Errorf("CAS登录页无execution字段，响应长度: %d", len(bodyBytes))
	}
	return matches[1], nil
}

func (c *CasClient) submitLogin(ctx context.Context, loginURL, username, password, execution string) (string, error) {
	form := url.Values{}
	form.Set("username", username)
	form.Set("password", password)
	form.Set("captcha", "")
	form.Set("mfaState", "")
	form.Set("currentMenu", "1")
	form.Set("failN", "-1")
	form.Set("execution", execution)
	form.Set("_eventId", "submit")
	form.Set("submit", "Login1")

	req, err := http.NewRequestWithContext(ctx, "POST", loginURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	loc := resp.Header.Get("Location")
	if strings.Contains(loc, "ticket=") {
		ticket := loc[strings.Index(loc, "ticket=")+7:]
		if idx := strings.Index(ticket, "&"); idx > 0 {
			ticket = ticket[:idx]
		}
		decoded, _ := url.QueryUnescape(ticket)
		return decoded, nil
	}

	// CAS 登录失败：读取响应体检测具体原因
	bodyBytes, _ := io.ReadAll(resp.Body)
	body := string(bodyBytes)
	if strings.Contains(body, "captcha") || strings.Contains(body, "验证码") {
		return "", fmt.Errorf("CAS登录失败: 需要验证码")
	}
	if msg := parseCASLoginError(body); msg != "" {
		return "", fmt.Errorf("CAS登录失败: %s", msg)
	}
	return "", fmt.Errorf("CAS登录失败: status=%d, location=%s", resp.StatusCode, truncate(loc, 100))

}

// extractIDTokenFromTicket 从 CAS ticket（JWT 三段式）中解码 idToken。
func extractIDTokenFromTicket(ticket string) (string, error) {
	parts := strings.Split(ticket, ".")
	if len(parts) < 2 {
		return "", errors.New("ticket格式非法")
	}
	payloadB64 := parts[1]
	if len(payloadB64)%4 != 0 {
		payloadB64 += strings.Repeat("=", 4-len(payloadB64)%4)
	}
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
		return "", errors.New("ticket中无idToken")
	}
	return claims.IDToken, nil
}

// parseCASLoginError 从 CAS 登录失败的 HTML 页面中提取错误消息。
var casErrorRe = regexp.MustCompile(`id="msg"[^>]*>([^<]+)<|class="errors?"[^>]*>([^<]+)<|<span[^>]*>([^<]*(?:密码|账号|错误|失败)[^<]*)</span>`)

func parseCASLoginError(body string) string {
	if m := casErrorRe.FindStringSubmatch(body); len(m) > 1 {
		for _, s := range m[1:] {
			if s != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
