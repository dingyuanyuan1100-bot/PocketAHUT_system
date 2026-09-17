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
	"strconv"
	"strings"
	"sync"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/pkg/httputil"
)

// dpai（安工小智）私有 App API 契约。
// 所有请求带裸 AUTHORIZATION 头（无 Bearer 前缀），响应统一 {code,message,data} 信封。
const (
	dpaiAuthPath        = "/api/application/authentication"
	dpaiChatOpenPath    = "/api/application/%s/chat/open"
	dpaiChatMessagePath = "/api/application/chat_message/%s"
	dpaiChatRecordPath  = "/api/application/%s/chat/%s/chat_record/%d/%d"
	dpaiChatRecordOrder = "true"
	// dpaiChatUIPrefix 站点首页 302 的跳转前缀：/ui/chat/<access_token>
	dpaiChatUIPrefix = "/ui/chat/"
	// dpaiDiscoverTimeout access_token 自动发现的探测超时。
	dpaiDiscoverTimeout = 10 * time.Second
)

// DpaiClient dpai 上游客户端。
//
// access_token 与 app_id 都可留空自动发现（站点级常量，解析后进程内缓存，显式配置优先）：
//   - access_token：请求站点根路径，从其 302 Location `/ui/chat/<token>` 解析；
//   - app_id：从 authentication 返回的签名 token payload 里读 application_id。
//
// 并发安全：发现结果由 RWMutex 保护；发现失败不写缓存，下次调用可重试。
type DpaiClient struct {
	BaseClient
	configuredAccessToken string
	configuredAppID       string

	mu          sync.RWMutex
	accessToken string
	appID       string
}

// NewDpaiClient 初始化 dpai 客户端；accessToken/appID 为空时按上述规则自动发现。
func NewDpaiClient(transport *http.Transport, proxyURL, baseURL, accessToken, appID string) *DpaiClient {
	httpClient := httputil.NewRestyClient(baseURL, transport, proxyURL, map[string]string{
		"Accept":          "application/json, text/plain, */*",
		"Content-Type":    "application/json",
		"Accept-Language": "zh-CN",
	})
	return &DpaiClient{
		BaseClient:            NewBaseClient(httpClient),
		configuredAccessToken: accessToken,
		configuredAppID:       appID,
	}
}

// dpaiEnvelope 上游统一响应信封。
type dpaiEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// Authenticate 换取 App 会话 token。
// 每次调用上游都会分配新的 client_id，即一个独立的会话可见域；
// 同时解析 token 内的 application_id 作为 app_id。
func (c *DpaiClient) Authenticate(ctx context.Context) (string, error) {
	accessToken, err := c.accessTokenFor(ctx)
	if err != nil {
		return "", err
	}

	var env dpaiEnvelope
	_, err = c.NewRequest(ctx, WithBody(map[string]string{"access_token": accessToken}), WithResult(&env)).
		Post(dpaiAuthPath)
	if err != nil {
		return "", fmt.Errorf("换取会话 token 失败: %w", err)
	}
	if env.Code != 0 && env.Code != 200 {
		return "", fmt.Errorf("换取会话 token 失败: %s", env.Message)
	}
	var token string
	if err := json.Unmarshal(env.Data, &token); err != nil {
		return "", fmt.Errorf("解析会话 token 失败: %w", err)
	}
	if token == "" {
		return "", errors.New("换取会话 token 失败: 响应为空")
	}
	// 认证同时确认 app_id 可得，避免把「解析不到应用」推迟到后续业务请求才暴露。
	if _, err := c.appIDFor(token); err != nil {
		return "", err
	}
	return token, nil
}

// OpenConversation 创建新会话，返回 conversation_id。
func (c *DpaiClient) OpenConversation(ctx context.Context, token string) (string, error) {
	appID, err := c.appIDFor(token)
	if err != nil {
		return "", err
	}

	var env dpaiEnvelope
	resp, err := c.NewRequest(ctx, WithHeaders(dpaiAuthHeader(token)), WithResult(&env)).
		Get(fmt.Sprintf(dpaiChatOpenPath, appID))
	if err != nil {
		return "", fmt.Errorf("创建会话失败: %w", err)
	}
	if resp.StatusCode() == http.StatusUnauthorized {
		return "", dpaiDomain.ErrUnauthorized
	}
	if env.Code != 0 && env.Code != 200 {
		return "", fmt.Errorf("创建会话失败: %s", env.Message)
	}
	var conversationID string
	if err := json.Unmarshal(env.Data, &conversationID); err != nil {
		return "", fmt.Errorf("解析会话 ID 失败: %w", err)
	}
	if conversationID == "" {
		return "", errors.New("创建会话失败: 响应为空")
	}
	return conversationID, nil
}

// ChatMessage 发送消息并返回上游 SSE 响应体，由调用方负责 Close。
// 上游以 text/event-stream 逐块返回 `data: {json}\n\n`，此处不解码、不改写。
func (c *DpaiClient) ChatMessage(ctx context.Context, token, conversationID, message string) (io.ReadCloser, error) {
	body := map[string]any{
		"message":   message,
		"re_chat":   false,
		"form_data": map[string]any{},
	}
	req := c.NewRequest(ctx, WithHeaders(dpaiAuthHeader(token)), WithBody(body)).SetDoNotParseResponse(true)
	resp, err := req.Post(fmt.Sprintf(dpaiChatMessagePath, conversationID))
	if err != nil {
		return nil, fmt.Errorf("发送消息失败: %w", err)
	}
	stream := resp.RawResponse.Body
	switch resp.StatusCode() {
	case http.StatusOK:
		return stream, nil
	case http.StatusUnauthorized:
		_ = stream.Close()
		return nil, dpaiDomain.ErrUnauthorized
	case 460:
		_ = stream.Close()
		return nil, errors.New("消息未通过内容审核")
	case 461:
		_ = stream.Close()
		return nil, errors.New("请求过于频繁，请稍后再试")
	default:
		return nil, fmt.Errorf("发送消息失败: %s", upstreamMessage(stream, resp.StatusCode()))
	}
}

// upstreamMessage 读取并关闭错误响应体，提取上游错误文案。
func upstreamMessage(body io.ReadCloser, status int) string {
	defer body.Close()
	raw, err := io.ReadAll(io.LimitReader(body, 4096))
	if err != nil {
		return strconv.Itoa(status)
	}
	var env dpaiEnvelope
	if err := json.Unmarshal(raw, &env); err != nil || env.Message == "" {
		return strconv.Itoa(status)
	}
	return env.Message
}

// ChatRecords 拉取会话历史消息（升序）。
// 上游要求 order_asc 参数，缺失时返回 500。
func (c *DpaiClient) ChatRecords(ctx context.Context, token, conversationID string, page, size int) ([]dpaiDomain.ChatRecord, error) {
	appID, err := c.appIDFor(token)
	if err != nil {
		return nil, err
	}

	var env struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Records []dpaiDomain.ChatRecord `json:"records"`
		} `json:"data"`
	}
	resp, err := c.NewRequest(ctx,
		WithHeaders(dpaiAuthHeader(token)),
		WithQuery(map[string]string{"order_asc": dpaiChatRecordOrder}),
		WithResult(&env),
	).Get(fmt.Sprintf(dpaiChatRecordPath, appID, conversationID, page, size))
	if err != nil {
		return nil, fmt.Errorf("查询会话记录失败: %w", err)
	}
	if resp.StatusCode() == http.StatusUnauthorized {
		return nil, dpaiDomain.ErrUnauthorized
	}
	if env.Code != 0 && env.Code != 200 {
		return nil, fmt.Errorf("查询会话记录失败: %s", env.Message)
	}
	return env.Data.Records, nil
}

// ---------- access_token / app_id 自动发现 ----------

// accessTokenFor 返回站点 access_token：配置优先，其次进程内缓存，最后探测站点根路径。
func (c *DpaiClient) accessTokenFor(ctx context.Context) (string, error) {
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

// discoverAccessToken 请求站点根路径，从 302 Location 解析 access_token。
func (c *DpaiClient) discoverAccessToken(ctx context.Context) (string, error) {
	discoverCtx, cancel := context.WithTimeout(ctx, dpaiDiscoverTimeout)
	defer cancel()

	httpClient := &http.Client{
		Transport: c.Transport(),
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(discoverCtx, http.MethodGet, strings.TrimRight(c.BaseURL(), "/")+"/", nil)
	if err != nil {
		return "", fmt.Errorf("构造站点探测请求失败: %w", err)
	}
	req.Header.Set("User-Agent", UA)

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

// parseAccessTokenFromLocation 从跳转地址中取出 `/ui/chat/<access_token>` 的令牌。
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

// appIDFor 返回应用 ID：配置优先，其次进程内缓存，最后解析签名 token 的 payload。
func (c *DpaiClient) appIDFor(token string) (string, error) {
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

// parseApplicationID 解析 Django 签名 token（base64payload:timestamp:signature）中的 application_id。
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

// dpaiAuthHeader 构造上游要求的裸 AUTHORIZATION 头。
func dpaiAuthHeader(token string) map[string]string {
	return map[string]string{"AUTHORIZATION": token}
}
