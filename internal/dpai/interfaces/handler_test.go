package interfaces

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/domye/campus/config"
	dpaiApp "github.com/domye/campus/internal/dpai/application"
	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/response"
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
	stream  string
	records []dpaiDomain.ChatRecord
	chatErr error
	lastMsg string
}

func (g *stubGateway) Authenticate(ctx context.Context) (string, error) { return "tok", nil }
func (g *stubGateway) OpenConversation(ctx context.Context, token string) (string, error) {
	return "conv-1", nil
}
func (g *stubGateway) ChatMessage(ctx context.Context, token, conversationID, message string) (io.ReadCloser, error) {
	g.lastMsg = message
	if g.chatErr != nil {
		return nil, g.chatErr
	}
	return io.NopCloser(strings.NewReader(g.stream)), nil
}
func (g *stubGateway) ChatRecords(ctx context.Context, token, conversationID string, page, size int) ([]dpaiDomain.ChatRecord, error) {
	return g.records, nil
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
	return NewHandler(dpaiApp.NewService(gw, &memStore{session: &dpaiDomain.Session{Token: "tok", ConversationID: "conv-1"}}))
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

// ---------- 会话 ----------

func TestGetConversationReturnsCachedSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{})

	c, w := newGin(t, http.MethodGet, "/dpai/conversation", "", true)
	h.GetConversation(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Code int                  `json:"code"`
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
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "INVALID_USER_ID", resp.ErrorCode)
}

// ---------- 对话（SSE 透传） ----------

func TestChatStreamsUpstreamSSEVerbatim(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstream := "data: {\"content\":\"你好\",\"is_end\":false}\n\ndata: {\"is_end\":true}\n\n"
	h := newHandler(&stubGateway{stream: upstream})

	c, w := newGin(t, http.MethodPost, "/dpai/chat", `{"message":"hi"}`, true)
	h.Chat(c)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/event-stream")
	assert.Equal(t, "no", w.Header().Get("X-Accel-Buffering"))
	assert.Equal(t, upstream, w.Body.String(), "上游分块应原样透传")
}

func TestChatRejectsEmptyMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{})

	c, w := newGin(t, http.MethodPost, "/dpai/chat", `{"message":""}`, true)
	h.Chat(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	assert.NotContains(t, w.Header().Get("Content-Type"), "text/event-stream")
}

func TestChatUpstreamFailureReturnsErrorEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{chatErr: assert.AnError})

	c, w := newGin(t, http.MethodPost, "/dpai/chat", `{"message":"hi"}`, true)
	h.Chat(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- 历史消息 ----------

func TestGetHistoryReturnsRecords(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{records: []dpaiDomain.ChatRecord{{ID: "r1", ProblemText: "hi"}}})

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

func TestGetHistoryEmptyReturnsArrayNotNull(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&stubGateway{})

	c, w := newGin(t, http.MethodGet, "/dpai/conversation/messages", "", true)
	h.GetHistory(c)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"records":[]`)
}
