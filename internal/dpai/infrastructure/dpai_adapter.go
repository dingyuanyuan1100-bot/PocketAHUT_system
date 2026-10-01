package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/strutil"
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
	dpaiChatClientPath  = "/api/application/%s/chat/client/%d/%d"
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

	// ponytail: atomic.Pointer 替代 RWMutex：token/appID 只写一次（首次发现），之后只读
	accessToken atomic.Pointer[string]
	appID       atomic.Pointer[string]
}

// NewAdapter 初始化 dpai 客户端；accessToken/appID 为空时自动发现。
// rt 非 nil 时作为实际传输层（如智慧校园 VPN 隧道）；nil 时用 transport 直连。
func NewAdapter(transport *http.Transport, rt http.RoundTripper, proxyURL, baseURL, accessToken, appID string) *Adapter {
	httpClient := httputil.NewRestyClient(baseURL, transport, proxyURL, map[string]string{
		"Accept":          "application/json, text/plain, */*",
		"Content-Type":    "application/json",
		"Accept-Language": "zh-CN",
	})
	httpClient.SetRedirectPolicy(resty.NoRedirectPolicy())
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
	_, err = doEnvelope(ctx, c, &token,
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
	resp, err := doEnvelope(ctx, c, &conversationID,
		[]client.RequestOption{client.WithHeaders(dpaiAuthHeader(token))},
		http.MethodGet, strutil.Build("/api/application/", appID, "/chat/open"), "创建会话")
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
	resp, err := req.Post(strutil.Build("/api/application/chat_message/", conversationID))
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
	var data struct {
		Records []dpaiChatRecordPayload `json:"records"`
	}
	resp, err := doEnvelope(ctx, c, &data,
		[]client.RequestOption{
			client.WithHeaders(dpaiAuthHeader(token)),
			client.WithQuery(map[string]string{"order_asc": dpaiChatRecordOrder}),
		},
		http.MethodGet, strutil.Build("/api/application/", appID, "/chat/", conversationID, "/chat_record/", strconv.Itoa(page), "/", strconv.Itoa(size)), "查询会话记录")
	if err != nil {
		return nil, err
	}
	if dpaiSessionExpired(resp.StatusCode()) {
		return nil, dpaiDomain.ErrUnauthorized
	}
	return toChatRecords(data.Records), nil
}

// ChatClientList 拉取对话列表（分页）。
func (c *Adapter) ChatClientList(ctx context.Context, token string, page, size int) ([]dpaiDomain.ClientConversation, error) {
	appID, err := c.applicationIDFor(token)
	if err != nil {
		return nil, err
	}
	var data struct {
		Total   int                    `json:"total"`
		Records []dpaiChatClientPayload `json:"records"`
		Current int                    `json:"current"`
		Size    int                    `json:"size"`
	}
	resp, err := doEnvelope(ctx, c, &data,
		[]client.RequestOption{
			client.WithHeaders(dpaiAuthHeader(token)),
		},
		http.MethodGet, strutil.Build("/api/application/", appID, "/chat/client/", strconv.Itoa(page), "/", strconv.Itoa(size)), "查询对话列表")
	if err != nil {
		return nil, err
	}
	if dpaiSessionExpired(resp.StatusCode()) {
		return nil, dpaiDomain.ErrUnauthorized
	}
	return toClientConversations(data.Records), nil
}

// ---------- 信封与通用解析 ----------

// doEnvelope 发起请求并解析标准 {code,message,data} 信封，返回 data 反序列化到 result。
func doEnvelope[T any](ctx context.Context, c *Adapter, result *T, opts []client.RequestOption, method, path, opName string) (*resty.Response, error) {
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
	if resp.StatusCode() != http.StatusOK {
		if dpaiSessionExpired(resp.StatusCode()) {
			// 401 是会话过期信号，由调用方触发刷新，不得当成普通上游错误吞掉。
			return resp, nil
		}
		// 非 200 不得当成「空成功」：上游 5xx/门户错误页会被误报为「无数据」。
		return resp, fmt.Errorf("%s失败: 上游返回 %d", opName, resp.StatusCode())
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
