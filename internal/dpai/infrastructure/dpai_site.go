package infrastructure

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/internal/client"
)

const dpaiDiscoverTimeout = 10 * time.Second

// dpaiChatUIPrefix 站点首页 302 的跳转前缀：/ui/chat/<access_token>
const dpaiChatUIPrefix = "/ui/chat/"

func (c *Adapter) accessTokenFor(ctx context.Context) (string, error) {
	if c.configuredAccessToken != "" {
		return c.configuredAccessToken, nil
	}
	c.mu.RLock()
	cached := c.accessToken
	c.mu.RUnlock()
	if cached != "" {
		return cached, nil
	}
	discovered, err := c.discoverAccessToken(ctx)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	c.accessToken = discovered
	c.mu.Unlock()
	return discovered, nil
}

func (c *Adapter) applicationIDFor(token string) (string, error) {
	if c.configuredAppID != "" {
		return c.configuredAppID, nil
	}
	c.mu.RLock()
	cached := c.appID
	c.mu.RUnlock()
	if cached != "" {
		return cached, nil
	}
	appID, err := parseApplicationID(token)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	c.appID = appID
	c.mu.Unlock()
	return appID, nil
}

func (c *Adapter) discoverAccessToken(ctx context.Context) (string, error) {
	discoverCtx, cancel := context.WithTimeout(ctx, dpaiDiscoverTimeout)
	defer cancel()
	httpClient := &http.Client{
		Transport: c.transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(discoverCtx, http.MethodGet, strings.TrimRight(c.baseURL, "/")+"/", nil)
	if err != nil {
		return "", fmt.Errorf("构造站点探测请求失败: %w", err)
	}
	req.Header.Set("User-Agent", client.UA)
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("探测站点 access_token 失败: %w", err)
	}
	defer resp.Body.Close()
	token := parseAccessTokenFromLocation(resp.Header.Get("Location"))
	if token == "" {
		return "", fmt.Errorf("未能从站点跳转解析 access_token（状态码 %d）", resp.StatusCode)
	}
	return token, nil
}

func parseAccessTokenFromLocation(location string) string {
	if location == "" {
		return ""
	}
	path := location
	if u, err := url.Parse(location); err == nil && u.Path != "" {
		path = u.Path
	}
	idx := strings.Index(path, dpaiChatUIPrefix)
	if idx < 0 {
		return ""
	}
	token := path[idx+len(dpaiChatUIPrefix):]
	if i := strings.IndexAny(token, "/?#"); i >= 0 {
		token = token[:i]
	}
	return token
}

func parseApplicationID(token string) (string, error) {
	payload := token
	if i := strings.Index(token, ":"); i >= 0 {
		payload = token[:i]
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		raw, err = base64.URLEncoding.DecodeString(payload)
	}
	if err != nil {
		return "", fmt.Errorf("解析会话 token 失败: %w", err)
	}
	var claims struct {
		ApplicationID string `json:"application_id"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil {
		return "", fmt.Errorf("解析会话 token 载荷失败: %w", err)
	}
	if claims.ApplicationID == "" {
		return "", errors.New("会话 token 中缺少 application_id")
	}
	return claims.ApplicationID, nil
}
