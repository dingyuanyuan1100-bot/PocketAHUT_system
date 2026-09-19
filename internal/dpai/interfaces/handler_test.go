package interfaces

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/domye/campus/config"
	dpaiApp "github.com/domye/campus/internal/dpai/application"
	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain 初始化测试配置：路由注册时 Auth/APIRateLimit 会读取 config。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		App:      config.AppConfig{ConfigVersion: "test", GinMode: gin.TestMode, LogDir: "./logs"},
		Auth:     config.AuthConfig{JWTSecret: "test-secret", AdminSecret: "test-admin"},
		Database: config.DatabaseConfig{DSN: "test-dsn", SysPasswordEncryptKey: "test-key"},
		Dorm:     config.DormConfig{TaskID: "t"},
		Dpai:     config.DpaiConfig{BaseURL: "http://127.0.0.1", AccessToken: "t", AppID: "a"},
	})
	os.Exit(m.Run())
}

// ---------- 测试替身 ----------

type stubGateway struct {
	chunks    []dpaiDomain.Chunk
	chatErr   error
	lastMsg   string
	records   []dpaiDomain.ChatRecord
	convErr   error
	openCalls atomic.Int64
}

func (g *stubGateway) Authenticate(ctx context.Context) (string, error) { return "tok", nil }

func (g *stubGateway) OpenConversation(ctx context.Context, token string) (string, error) {
	if g.convErr != nil {
		return "", g.convErr
	}
	return "conv-" + strconv.Itoa(int(g.openCalls.Add(1))), nil
}

func (g *stubGateway) ChatMessageStream(ctx context.Context, token, conversationID, message string, fn func(dpaiDomain.Chunk) bool) error {
	g.lastMsg = message
	if g.chatErr != nil {
		return g.chatErr
	}
	chunks := g.chunks
	if chunks == nil {
		chunks = []dpaiDomain.Chunk{
			{Content: "你好"},
			{Content: "！", IsEnd: true, Usage: dpaiDomain.Usage{PromptTokens: 3, CompletionTokens: 2, TotalTokens: 5}},
		}
	}
	for _, chunk := range chunks {
		if !fn(chunk) {
			return nil
		}
	}
	return nil
}

func (g *stubGateway) ChatRecords(ctx context.Context, token, conversationID string, page, size int) ([]dpaiDomain.ChatRecord, error) {
	return g.records, nil
}

func (g *stubGateway) ChatClientList(ctx context.Context, token string, page, size int) ([]dpaiDomain.ClientConversation, error) {
	return nil, nil
}

type memStore struct{ session *dpaiDomain.Session }

func (s *memStore) Get(ctx context.Context, userID string) (*dpaiDomain.Session, error) {
	return s.session, nil
}

func (s *memStore) Save(ctx context.Context, userID string, session *dpaiDomain.Session) error {
	s.session = session
	return nil
}

func newHandler(gw *stubGateway) *Handler {
	return NewHandler(dpaiApp.NewService(gw, &memStore{session: &dpaiDomain.Session{Token: "tok", ConversationID: "conv-1"}}, ""))
}

// newHandlerWithoutSession 无预置会话：首次调用会真正建会话（用于验证建会话失败的路径）。
func newHandlerWithoutSession(gw *stubGateway) *Handler {
	return NewHandler(dpaiApp.NewService(gw, &memStore{}, ""))
}

// newGin 构造 gin 测试上下文；withUser 为 false 时模拟未认证请求。
func newGin(t *testing.T, method, target, body string, withUser bool) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	if withUser {
		c.Set(middleware.ContextKeyUserID, "42")
	}
	return c, w
}

// sseChunks 解析响应体里的 SSE 分块为 JSON 对象。
func sseChunks(t *testing.T, body string) []map[string]any {
	t.Helper()
	var chunks []map[string]any
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			chunks = append(chunks, map[string]any{"done": true})
			continue
		}
		var obj map[string]any
		require.NoError(t, json.Unmarshal([]byte(payload), &obj), "SSE 分块应为合法 JSON: %s", payload)
		chunks = append(chunks, obj)
	}
	return chunks
}

// ---------- 会话 ----------

func TestGetConversationReturnsCachedSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{})

	c, w := newGin(t, http.MethodGet, "/dpai/conversation", "", true)
	h.GetConversation(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Data ConversationResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "conv-1", resp.Data.ConversationID)
}

func TestGetConversationWithoutUserIsRejected(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{})

	c, w := newGin(t, http.MethodGet, "/dpai/conversation", "", false)
	h.GetConversation(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

// ---------- 对话：流式（Chat Completions 分块） ----------

// TestChatStreamsChatCompletionChunks 输出必须是 OpenAI Chat Completions 分块流。
func TestChatStreamsChatCompletionChunks(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{})

	c, w := newGin(t, http.MethodPost, "/dpai/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`, true)
	h.Chat(c)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/event-stream")
	assert.Equal(t, "no", w.Header().Get("X-Accel-Buffering"))

	chunks := sseChunks(t, w.Body.String())
	require.NotEmpty(t, chunks)

	// 首块声明 role。
	first := chunks[0]
	assert.Equal(t, objectChatCompletionChunk, first["object"])
	assert.Contains(t, first["id"], "chatcmpl-")
	choices, ok := first["choices"].([]any)
	require.True(t, ok)
	require.Len(t, choices, 1)
	choice := choices[0].(map[string]any)
	assert.Equal(t, "assistant", choice["delta"].(map[string]any)["role"])

	// 正文增量。
	var text strings.Builder
	for _, chunk := range chunks {
		cs, ok := chunk["choices"].([]any)
		if !ok || len(cs) == 0 {
			continue
		}
		delta, ok := cs[0].(map[string]any)["delta"].(map[string]any)
		if !ok {
			continue
		}
		if content, ok := delta["content"].(string); ok {
			text.WriteString(content)
		}
	}
	assert.Equal(t, "你好！", text.String())

	// 结束块：finish_reason + usage，并以 [DONE] 收尾。
	last := chunks[len(chunks)-1]
	assert.Equal(t, true, last["done"], "流必须以 data: [DONE] 结束")
	final := chunks[len(chunks)-2]
	finalChoice := final["choices"].([]any)[0].(map[string]any)
	assert.Equal(t, finishReasonStop, finalChoice["finish_reason"])
	usage := final["usage"].(map[string]any)
	assert.Equal(t, float64(3), usage["prompt_tokens"])
	assert.Equal(t, float64(5), usage["total_tokens"])
}

// TestChatAcceptsOpenAIMessagesBody 支持 OpenAI SDK 的 messages 请求体。
func TestChatAcceptsOpenAIMessagesBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubGateway{}
	h := newHandler(gw)

	body := `{"model":"gpt-4o-mini","messages":[{"role":"system","content":"x"},{"role":"user","content":[{"type":"text","text":"你好"}]}],"stream":true}`
	c, w := newGin(t, http.MethodPost, "/dpai/v1/chat/completions", body, true)
	h.Chat(c)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "你好", gw.lastMsg, "应取最后一条 user 消息")
	assert.Contains(t, w.Body.String(), `"model":"gpt-4o-mini"`, "model 应回显")
	assert.Contains(t, w.Body.String(), "data: [DONE]")
}

// TestChatStreamFalseReturnsCompletion stream=false 时返回完整 chat.completion 对象。
func TestChatStreamFalseReturnsCompletion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{})

	c, w := newGin(t, http.MethodPost, "/dpai/v1/chat/completions", `{"messages":[{"role":"user","content":"你好"}],"stream":false}`, true)
	h.Chat(c)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, objectChatCompletion, resp["object"])
	assert.Equal(t, defaultCompletionModel, resp["model"])
	choice := resp["choices"].([]any)[0].(map[string]any)
	assert.Equal(t, finishReasonStop, choice["finish_reason"])
	message := choice["message"].(map[string]any)
	assert.Equal(t, "assistant", message["role"])
	assert.Equal(t, "你好！", message["content"])
	usage := resp["usage"].(map[string]any)
	assert.Equal(t, float64(2), usage["completion_tokens"])
}

// TestChatUpstreamFailureBeforeStreamReturnsErrorEnvelope 流开始前的失败仍是标准错误响应。
func TestChatUpstreamFailureBeforeStreamReturnsErrorEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandlerWithoutSession(&stubGateway{convErr: assert.AnError})

	c, w := newGin(t, http.MethodPost, "/dpai/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`, true)
	h.Chat(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Contains(t, resp, "error", "不应是自家信封")
}

// TestChatStreamsErrorInsideStreamWhenUpstreamFailsAfterStart 流已开始后失败改为流内报错。
func TestChatStreamsErrorInsideStreamWhenUpstreamFailsAfterStart(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{chatErr: assert.AnError})

	c, w := newGin(t, http.MethodPost, "/dpai/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`, true)
	h.Chat(c)

	require.Equal(t, http.StatusOK, w.Code, "响应头已提交，不能回退为 4xx")
	body := w.Body.String()
	assert.Contains(t, body, `"error"`)
	assert.True(t, strings.HasSuffix(body, "data: [DONE]\n\n"), "流仍应以 [DONE] 收尾")
}

// ---------- 历史消息 ----------

func TestGetHistoryReturnsRecords(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{records: []dpaiDomain.ChatRecord{{ID: "r1", Question: "hi"}}})

	c, w := newGin(t, http.MethodGet, "/dpai/conversation/messages?page=1&size=20", "", true)
	h.GetHistory(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Data HistoryResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Data.Records, 1)
	assert.Equal(t, "r1", resp.Data.Records[0].ID)
}

// TestChatStreamReportsIncompleteUpstreamInStream 上游流被截断时在流内报错并正常收尾。
func TestChatStreamReportsIncompleteUpstreamInStream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{chatErr: dpaiDomain.ErrStreamIncomplete})

	c, w := newGin(t, http.MethodPost, "/dpai/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`, true)
	h.Chat(c)

	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, `"error"`)
	assert.Contains(t, body, "回答可能不完整")
	assert.True(t, strings.HasSuffix(body, "data: [DONE]\n\n"), "流仍应以 [DONE] 收尾")
}

// ---------- 新建对话 ----------

// TestNewConversationReturnsFreshID 新建对话返回一条新会话 ID。
func TestNewConversationReturnsFreshID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(dpaiApp.NewService(&stubGateway{}, &memStore{}, ""))

	c, w := newGin(t, http.MethodPost, "/dpai/conversation", "", true)
	h.NewConversation(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Data ConversationResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp.Data.ConversationID)
}

// TestNewConversationRotatesOnSecondCall 第二次调用拿到不同会话。
func TestNewConversationRotatesOnSecondCall(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(dpaiApp.NewService(&stubGateway{}, &memStore{}, ""))

	ids := make([]string, 2)
	for i := range ids {
		c, w := newGin(t, http.MethodPost, "/dpai/conversation", "", true)
		h.NewConversation(c)
		require.Equal(t, http.StatusOK, w.Code)
		var resp struct {
			Data ConversationResponse `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		ids[i] = resp.Data.ConversationID
	}

	assert.NotEqual(t, ids[0], ids[1], "每次新建都应拿到不同会话")
}

// TestNewConversationWithoutUserIsRejected 未认证请求被拒。
func TestNewConversationWithoutUserIsRejected(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{})

	c, w := newGin(t, http.MethodPost, "/dpai/conversation", "", false)
	h.NewConversation(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

// ---------- 请求体兼容面 ----------

// ---------- 请求体（只接受 Chat Completions 标准形态） ----------

// TestChatAcceptsMessagesRequest messages 是唯一请求形态；content 支持字符串或分片数组。
func TestChatAcceptsMessagesRequest(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"content-string", `{"messages":[{"role":"user","content":"你好"}]}`},
		{"content-parts", `{"messages":[{"role":"user","content":[{"type":"text","text":"你好"}]}]}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			gw := &stubGateway{}
			h := newHandler(gw)

			c, w := newGin(t, http.MethodPost, "/dpai/v1/chat/completions", tc.body, true)
			h.Chat(c)

			require.Equal(t, http.StatusOK, w.Code, "响应体: %s", w.Body.String())
			assert.Equal(t, "你好", gw.lastMsg)
		})
	}
}

// TestChatEmptyInputReportsActionableReason 取不到用户输入时，错误要指出问题出在哪。
func TestChatEmptyInputReportsActionableReason(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"no-messages", `{}`, "没有 role=user"},
		{"no-user-role", `{"messages":[{"role":"assistant","content":"x"}]}`, "没有 role=user"},
		{"empty-content", `{"messages":[{"role":"user","content":""}]}`, "content 为空"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			h := newHandler(&stubGateway{})

			c, w := newGin(t, http.MethodPost, "/dpai/v1/chat/completions", tc.body, true)
			h.Chat(c)

			require.Equal(t, http.StatusBadRequest, w.Code)
			var resp map[string]any
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			errObj := resp["error"].(map[string]any)
			assert.Contains(t, errObj["message"], tc.want)
			assert.Equal(t, "invalid_request_error", errObj["type"])
		})
	}
}
