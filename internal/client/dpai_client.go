package client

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

// DpaiClient dpai 上游客户端：只用 token 调上游业务接口。
//
// 站点级引导（access_token / app_id 的发现与缓存）由 dpaiCredentials 承担，
// 两者生命周期不同：站点常量 vs 逐请求传输。
//
// 并发安全：无可变状态（缓存在 dpaiCredentials 内部）。
type DpaiClient struct {
	BaseClient
	creds *dpaiCredentials
}

// NewDpaiClient 初始化 dpai 客户端；accessToken/appID 为空时由 dpaiCredentials 自动发现。
func NewDpaiClient(transport *http.Transport, proxyURL, baseURL, accessToken, appID string) *DpaiClient {
	httpClient := httputil.NewRestyClient(baseURL, transport, proxyURL, map[string]string{
		"Accept":          "application/json, text/plain, */*",
		"Content-Type":    "application/json",
		"Accept-Language": "zh-CN",
	})
	return &DpaiClient{
		BaseClient: NewBaseClient(httpClient),
		creds:      newDpaiCredentials(httpClient, accessToken, appID),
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
	accessToken, err := c.creds.AccessToken(ctx)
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
	if _, err := c.creds.ApplicationID(token); err != nil {
		return "", err
	}
	return token, nil
}

// OpenConversation 创建新会话，返回 conversation_id。
func (c *DpaiClient) OpenConversation(ctx context.Context, token string) (string, error) {
	appID, err := c.creds.ApplicationID(token)
	if err != nil {
		return "", err
	}

	var env dpaiEnvelope
	resp, err := c.NewRequest(ctx, WithHeaders(dpaiAuthHeader(token)), WithResult(&env)).
		Get(fmt.Sprintf(dpaiChatOpenPath, appID))
	if err != nil {
		return "", fmt.Errorf("创建会话失败: %w", err)
	}
	if dpaiSessionExpired(resp.StatusCode()) {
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

// dpaiChatRecordPayload 上游历史记录形状。
// 私有字段名（problem_text/answer_text/chat_id）只允许出现在适配层，
// 转成 domain.ChatRecord 后就不再外泄。
type dpaiChatRecordPayload struct {
	ID          string `json:"id"`
	ChatID      string `json:"chat_id"`
	ProblemText string `json:"problem_text"`
	AnswerText  string `json:"answer_text"`
	CreatedAt   string `json:"created_at"`
}

// ChatRecords 拉取会话历史消息（升序）。
// 上游要求 order_asc 参数，缺失时返回 500。
func (c *DpaiClient) ChatRecords(ctx context.Context, token, conversationID string, page, size int) ([]dpaiDomain.ChatRecord, error) {
	appID, err := c.creds.ApplicationID(token)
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
		WithHeaders(dpaiAuthHeader(token)),
		WithQuery(map[string]string{"order_asc": dpaiChatRecordOrder}),
		WithResult(&env),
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

// toChatRecords 把上游记录映射为对外视图。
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

// dpaiSessionExpired 判断响应是否表示用户会话失效。
// 判定集中在一处：Gateway 契约要求每个使用 token 的方法都归一为 ErrUnauthorized，
// 漏掉一处会让重认证静默失效。
func dpaiSessionExpired(status int) bool {
	return status == http.StatusUnauthorized
}

// dpaiAuthHeader 构造上游要求的裸 AUTHORIZATION 头。
func dpaiAuthHeader(token string) map[string]string {
	return map[string]string{"AUTHORIZATION": token}
}

// dpaiSSEDataPrefix 上游 SSE 行的数据前缀（`data: {json}`）。
const dpaiSSEDataPrefix = "data:"

// maxDpaiChunkBytes 单行上限；长回答的分块可能较大，留足余量。
const maxDpaiChunkBytes = 1 << 20

// dpaiStreamPayload 上游分块中与业务相关的字段（其余 node_*/view_type 等属上游内部结构，不透出）。
type dpaiStreamPayload struct {
	Content          string           `json:"content"`
	ReasoningContent string           `json:"reasoning_content"`
	IsEnd            bool             `json:"is_end"`
	Usage            dpaiDomain.Usage `json:"usage"`
}

// ChatMessageStream 发送消息并把上游分块逐块回调；fn 返回 false 时提前停止（不视为错误）。
func (c *DpaiClient) ChatMessageStream(ctx context.Context, token, conversationID, message string, fn func(dpaiDomain.Chunk) bool) error {
	stream, err := c.ChatMessage(ctx, token, conversationID, message)
	if err != nil {
		return err
	}
	defer stream.Close()
	return scanDpaiChatStream(stream, fn)
}

// scanDpaiChatStream 逐块解析上游 SSE；fn 返回 false 时提前停止（不视为错误）。
//
// 完成契约由本函数独占：读到 EOF 却从未见过终止标记时返回 ErrStreamIncomplete，
// 避免「把截断的流当完整回答」散到各消费者自行兜底。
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

// dpaiChatUIPrefix 站点首页 302 的跳转前缀：/ui/chat/<access_token>
const dpaiChatUIPrefix = "/ui/chat/"

// dpaiDiscoverTimeout access_token 自动发现的探测超时。
const dpaiDiscoverTimeout = 10 * time.Second

// dpaiCredentials 负责站点级引导：access_token 与 app_id 的发现与缓存。
//
// 这两者是站点常量（只在站点变更时改变），与逐请求聊天传输是两种生命周期，
// 因此独立成一个 module：interface 只有两个方法，implementation 藏住探测、
// 解析 Django 签名 token 与进程内缓存。
//
// 并发语义：发现结果由 RWMutex 保护；发现失败不写缓存，下次调用可重试。
type dpaiCredentials struct {
	configuredAccessToken string
	configuredAppID       string
	baseURL               string
	transport             http.RoundTripper

	mu          sync.RWMutex
	accessToken string
	appID       string
}

// newSiteCredentials 创建站点凭据解析器；两个入参为空时按站点自动发现。
func newDpaiCredentials(restyClient *resty.Client, accessToken, appID string) *dpaiCredentials {
	return &dpaiCredentials{
		configuredAccessToken: accessToken,
		configuredAppID:       appID,
		baseURL:               restyClient.BaseURL,
		transport:             restyClient.GetClient().Transport,
	}
}

// AccessToken 返回站点 access_token：配置优先，其次进程内缓存，最后探测站点根路径。
func (c *dpaiCredentials) AccessToken(ctx context.Context) (string, error) {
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

// ApplicationID 返回应用 ID：配置优先，其次进程内缓存，最后解析签名 token 的 payload。
func (c *dpaiCredentials) ApplicationID(token string) (string, error) {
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

// discoverAccessToken 请求站点根路径，从 302 Location 解析 access_token。
func (c *dpaiCredentials) discoverAccessToken(ctx context.Context) (string, error) {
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
