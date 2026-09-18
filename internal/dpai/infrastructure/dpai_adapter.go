// Package infrastructure 提供安工小智（dpai）的外部系统适配器：上游 HTTP 客户端与 VPN 隧道传输层。
package infrastructure

import (
	"bufio"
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
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

// dpai（安工小智）私有 App API 契约。
// 所有请求带裸 AUTHORIZATION 头（无 Bearer 前缀），响应统一 {code,message,data} 信封。
const (
	dpaiAuthPath        = "/api/application/authentication"
	dpaiChatOpenPath    = "/api/application/%s/chat/open"
	dpaiChatMessagePath = "/api/application/chat_message/%s"
	dpaiChatRecordPath  = "/api/application/%s/chat/%s/chat_record/%d/%d"
	dpaiChatRecordOrder = "true"
)

// Adapter dpai 上游 HTTP 适配器：站点引导（access_token / app_id 的发现与缓存）
// 加逐请求聊天传输。
//
// 并发安全：站点常量由 RWMutex 保护；发现失败不写缓存，下次调用可重试。
type Adapter struct {
	client.BaseClient

	configuredAccessToken string
	configuredAppID       string
	baseURL               string
	transport             http.RoundTripper

	mu          sync.RWMutex
	accessToken string
	appID       string
}

// NewAdapter 初始化 dpai 客户端；accessToken/appID 为空时自动发现。
// rt 非 nil 时作为实际传输层（如智慧校园 VPN 隧道）；nil 时用 transport 直连。
func NewAdapter(transport *http.Transport, rt http.RoundTripper, proxyURL, baseURL, accessToken, appID string) *Adapter {
	httpClient := httputil.NewRestyClient(baseURL, transport, proxyURL, map[string]string{
		"Accept":          "application/json, text/plain, */*",
		"Content-Type":    "application/json",
		"Accept-Language": "zh-CN",
	})
	if rt != nil {
		httpClient.SetTransport(rt)
	}
	return &Adapter{
		BaseClient:            client.NewBaseClient(httpClient),
		configuredAccessToken: accessToken,
		configuredAppID:       appID,
		baseURL:               baseURL,
		transport:             httpClient.GetClient().Transport,
	}
}

// ---------- 请求方法 ----------

// Authenticate 换取 App 会话 token。
func (c *Adapter) Authenticate(ctx context.Context) (string, error) {
	accessToken, err := c.accessTokenFor(ctx)
	if err != nil {
		return "", err
	}
	var token string
	_, err = doEnvelope(c, ctx, &token,
		[]client.RequestOption{client.WithBody(map[string]string{"access_token": accessToken})},
		http.MethodPost, dpaiAuthPath, "换取会话 token")
	if err != nil {
		return "", err
	}
	if token == "" {
		return "", errors.New("换取会话 token 失败: 响应为空")
	}
	if _, err := c.applicationIDFor(token); err != nil {
		return "", err
	}
	return token, nil
}

// OpenConversation 创建新会话，返回 conversation_id。
func (c *Adapter) OpenConversation(ctx context.Context, token string) (string, error) {
	appID, err := c.applicationIDFor(token)
	if err != nil {
		return "", err
	}
	var conversationID string
	resp, err := doEnvelope(c, ctx, &conversationID,
		[]client.RequestOption{client.WithHeaders(dpaiAuthHeader(token))},
		http.MethodGet, fmt.Sprintf(dpaiChatOpenPath, appID), "创建会话")
	if err != nil {
		return "", err
	}
	if dpaiSessionExpired(resp.StatusCode()) {
		return "", dpaiDomain.ErrUnauthorized
	}
	if conversationID == "" {
		return "", errors.New("创建会话失败: 响应为空")
	}
	return conversationID, nil
}

// chatMessage 发送消息并返回上游 SSE 响应体，由调用方负责 Close。
func (c *Adapter) chatMessage(ctx context.Context, token, conversationID, message string) (io.ReadCloser, error) {
	body := map[string]any{
		"message":   message,
		"re_chat":   false,
		"form_data": map[string]any{},
	}
	req := c.NewRequest(ctx, client.WithHeaders(dpaiAuthHeader(token)), client.WithBody(body)).SetDoNotParseResponse(true)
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

// ChatMessageStream 发送消息并把上游分块逐块回调；fn 返回 false 时提前停止。
func (c *Adapter) ChatMessageStream(ctx context.Context, token, conversationID, message string, fn func(dpaiDomain.Chunk) bool) error {
	stream, err := c.chatMessage(ctx, token, conversationID, message)
	if err != nil {
		return err
	}
	defer stream.Close()
	return scanDpaiChatStream(stream, fn)
}

// ChatRecords 拉取会话历史消息（升序）。
func (c *Adapter) ChatRecords(ctx context.Context, token, conversationID string, page, size int) ([]dpaiDomain.ChatRecord, error) {
	appID, err := c.applicationIDFor(token)
	if err != nil {
		return nil, err
	}
	var env struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Records []dpaiChatRecordPayload `json:"records"`
		} `json:"data"`
	}
	resp, err := c.NewRequest(ctx,
		client.WithHeaders(dpaiAuthHeader(token)),
		client.WithQuery(map[string]string{"order_asc": dpaiChatRecordOrder}),
		client.WithResult(&env),
	).Get(fmt.Sprintf(dpaiChatRecordPath, appID, conversationID, page, size))
	if err != nil {
		return nil, fmt.Errorf("查询会话记录失败: %w", err)
	}
	if dpaiSessionExpired(resp.StatusCode()) {
		return nil, dpaiDomain.ErrUnauthorized
	}
	if env.Code != 0 && env.Code != 200 {
		return nil, fmt.Errorf("查询会话记录失败: %s", env.Message)
	}
	return toChatRecords(env.Data.Records), nil
}

// ---------- 信封与通用解析 ----------

// doEnvelope 发起请求并解析标准 {code,message,data} 信封，返回 data 反序列化到 result。
// 泛型消除 Authenticate/OpenConversation 中重复的信封处理样板。
func doEnvelope[T any](c *Adapter, ctx context.Context, result *T, opts []client.RequestOption, method, path, opName string) (*resty.Response, error) {
	var env dpaiEnvelope
	req := c.NewRequest(ctx, opts...).SetResult(&env).SetHeaders(map[string]string{"Accept": "application/json"})
	var resp *resty.Response
	var err error
	switch strings.ToUpper(method) {
	case http.MethodGet:
		resp, err = req.Get(path)
	case http.MethodPost:
		resp, err = req.Post(path)
	default:
		return nil, fmt.Errorf("不支持的请求方法: %s", method)
	}
	if err != nil {
		return nil, fmt.Errorf("%s失败: %w", opName, err)
	}
	// 非 200 且非 JSON 信封时 body 可能为空，跳过后续解析。
	if resp.StatusCode() != http.StatusOK {
		return resp, nil
	}
	if env.Code != 0 && env.Code != 200 {
		return resp, fmt.Errorf("%s失败: %s", opName, env.Message)
	}
	if err := json.Unmarshal(env.Data, result); err != nil {
		return resp, fmt.Errorf("解析%s响应失败: %w", opName, err)
	}
	return resp, nil
}

// ---------- 信封与错误处理 ----------

type dpaiEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func dpaiSessionExpired(status int) bool { return status == http.StatusUnauthorized }

func dpaiAuthHeader(token string) map[string]string {
	return map[string]string{"AUTHORIZATION": token}
}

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

// ---------- SSE 流解析 ----------

const (
	dpaiSSEDataPrefix   = "data:"
	maxDpaiChunkBytes   = 1 << 20
	dpaiChatUIPrefix    = "/ui/chat/"
	dpaiDiscoverTimeout = 10 * time.Second
)

type dpaiStreamPayload struct {
	Content          string           `json:"content"`
	ReasoningContent string           `json:"reasoning_content"`
	IsEnd            bool             `json:"is_end"`
	Usage            dpaiDomain.Usage `json:"usage"`
}

func scanDpaiChatStream(r io.Reader, fn func(dpaiDomain.Chunk) bool) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxDpaiChunkBytes)
	sawEnd := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, dpaiSSEDataPrefix) {
			continue
		}
		var payload dpaiStreamPayload
		if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, dpaiSSEDataPrefix))), &payload); err != nil {
			return fmt.Errorf("解析上游流分块失败: %w", err)
		}
		if payload.IsEnd {
			sawEnd = true
		}
		if !fn(dpaiDomain.Chunk{
			Content:          payload.Content,
			ReasoningContent: payload.ReasoningContent,
			IsEnd:            payload.IsEnd,
			Usage:            payload.Usage,
		}) {
			return nil
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if !sawEnd {
		return dpaiDomain.ErrStreamIncomplete
	}
	return nil
}

// ---------- 历史记录映射 ----------

type dpaiChatRecordPayload struct {
	ID          string `json:"id"`
	ChatID      string `json:"chat_id"`
	ProblemText string `json:"problem_text"`
	AnswerText  string `json:"answer_text"`
	CreatedAt   string `json:"create_time"`
}

func toChatRecords(payloads []dpaiChatRecordPayload) []dpaiDomain.ChatRecord {
	records := make([]dpaiDomain.ChatRecord, 0, len(payloads))
	for _, p := range payloads {
		records = append(records, dpaiDomain.ChatRecord{
			ID:             p.ID,
			ConversationID: p.ChatID,
			Question:       p.ProblemText,
			Answer:         p.AnswerText,
			CreatedAt:      p.CreatedAt,
		})
	}
	return records
}

// ---------- 站点 access_token 发现 ----------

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
