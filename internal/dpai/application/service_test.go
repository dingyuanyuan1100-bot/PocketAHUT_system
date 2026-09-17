package application

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- 测试替身 ----------

type stubGateway struct {
	authCalls    atomic.Int64
	openCalls    atomic.Int64
	recordsCalls atomic.Int64
	chatCalls    atomic.Int64

	failAuth              error
	failOpen              error
	chatErr               error
	chatUnauthorizedFirst bool
	records               []dpaiDomain.ChatRecord
	recordsErr            error

	lastToken   string
	lastConv    string
	lastMessage string
}

func (g *stubGateway) Authenticate(ctx context.Context) (string, error) {
	if g.failAuth != nil {
		return "", g.failAuth
	}
	return "tok-" + itoa(g.authCalls.Add(1)), nil
}

func (g *stubGateway) OpenConversation(ctx context.Context, token string) (string, error) {
	if g.failOpen != nil {
		return "", g.failOpen
	}
	return "conv-" + itoa(g.openCalls.Add(1)), nil
}

func (g *stubGateway) ChatMessage(ctx context.Context, token, conversationID, message string) (io.ReadCloser, error) {
	g.lastToken = token
	g.lastConv = conversationID
	g.lastMessage = message
	if g.chatUnauthorizedFirst && g.chatCalls.Add(1) == 1 {
		return nil, dpaiDomain.ErrUnauthorized
	}
	if g.chatErr != nil {
		return nil, g.chatErr
	}
	return io.NopCloser(strings.NewReader("data: {\"is_end\":true}\n\n")), nil
}

func (g *stubGateway) ChatRecords(ctx context.Context, token, conversationID string, page, size int) ([]dpaiDomain.ChatRecord, error) {
	g.lastToken = token
	g.lastConv = conversationID
	if g.recordsErr != nil && g.recordsCalls.Add(1) == 1 {
		return nil, g.recordsErr
	}
	return g.records, nil
}

func itoa(n int64) string { return string(rune('0' + n)) }

// memStore 内存会话缓存。
type memStore struct {
	data map[string]*dpaiDomain.Session
}

func newMemStore() *memStore {
	return &memStore{data: map[string]*dpaiDomain.Session{}}
}

func (s *memStore) Get(ctx context.Context, userID string) (*dpaiDomain.Session, error) {
	return s.data[userID], nil
}

func (s *memStore) Save(ctx context.Context, userID string, session *dpaiDomain.Session) error {
	s.data[userID] = session
	return nil
}

// createConversation 预建会话，返回其 ID。
func createConversation(t *testing.T, svc *Service, userID int) string {
	t.Helper()
	conversationID, appErr := svc.Conversation(context.Background(), userID)
	require.Nil(t, appErr)
	return conversationID
}

// ---------- 会话建立 ----------

func TestConversationCreatesAndCachesSession(t *testing.T) {
	gw := &stubGateway{}
	svc := NewService(gw, newMemStore())

	first := createConversation(t, svc, 42)
	second := createConversation(t, svc, 42)

	assert.Equal(t, first, second, "二次调用应复用缓存会话")
	assert.Equal(t, int64(1), gw.authCalls.Load())
	assert.Equal(t, int64(1), gw.openCalls.Load())
}

func TestConversationIsolatedPerUser(t *testing.T) {
	gw := &stubGateway{}
	svc := NewService(gw, newMemStore())

	first := createConversation(t, svc, 1)
	second := createConversation(t, svc, 2)

	assert.NotEqual(t, first, second, "不同用户必须拿到各自会话")
	assert.Equal(t, int64(2), gw.openCalls.Load(), "每用户独立认证与建会话")
}

func TestConversationAuthenticateFailureSurfacesUpstreamError(t *testing.T) {
	svc := NewService(&stubGateway{failAuth: errors.New("boom")}, newMemStore())

	_, appErr := svc.Conversation(context.Background(), 1)

	require.NotNil(t, appErr)
	assert.Equal(t, "UPSTREAM_ERROR", string(appErr.Code))
}

func TestConversationOpenFailureSurfacesUpstreamError(t *testing.T) {
	svc := NewService(&stubGateway{failOpen: errors.New("boom")}, newMemStore())

	_, appErr := svc.Conversation(context.Background(), 1)

	require.NotNil(t, appErr)
	assert.Equal(t, "UPSTREAM_ERROR", string(appErr.Code))
}

// ---------- 发消息 ----------

func TestSendMessageRejectsEmptyMessage(t *testing.T) {
	svc := NewService(&stubGateway{}, newMemStore())

	_, appErr := svc.SendMessage(context.Background(), 1, "   ")

	require.NotNil(t, appErr)
	assert.Equal(t, "INVALID_PARAM", string(appErr.Code))
}

func TestSendMessageUsesCachedConversation(t *testing.T) {
	gw := &stubGateway{}
	svc := NewService(gw, newMemStore())
	conversationID := createConversation(t, svc, 7)

	stream, appErr := svc.SendMessage(context.Background(), 7, "你好")

	require.Nil(t, appErr)
	defer stream.Close()
	assert.Equal(t, conversationID, gw.lastConv)
	assert.Equal(t, "你好", gw.lastMessage)
	assert.Equal(t, int64(1), gw.openCalls.Load(), "已有会话不应重复创建")
}

func TestSendMessageRefreshesTokenOnUnauthorizedKeepingConversation(t *testing.T) {
	gw := &stubGateway{chatUnauthorizedFirst: true}
	store := newMemStore()
	svc := NewService(gw, store)
	original := createConversation(t, svc, 7)
	oldToken := store.data["7"].Token

	stream, appErr := svc.SendMessage(context.Background(), 7, "你好")

	require.Nil(t, appErr)
	defer stream.Close()
	assert.Equal(t, int64(2), gw.chatCalls.Load(), "401 后应重试一次")
	assert.Equal(t, int64(2), gw.authCalls.Load(), "401 后应重新认证")
	assert.Equal(t, original, gw.lastConv, "会话应保留，token 过期不应丢历史")
	assert.Equal(t, original, store.data["7"].ConversationID)
	assert.NotEqual(t, oldToken, store.data["7"].Token, "token 应被刷新")
}

func TestSendMessageUpstreamFailureIsWrapped(t *testing.T) {
	svc := NewService(&stubGateway{chatErr: errors.New("dial fail")}, newMemStore())

	_, appErr := svc.SendMessage(context.Background(), 1, "hi")

	require.NotNil(t, appErr)
	assert.Equal(t, "UPSTREAM_ERROR", string(appErr.Code))
}

// ---------- 历史消息 ----------

func TestHistoryNormalizesPagingAndReturnsRecords(t *testing.T) {
	gw := &stubGateway{records: []dpaiDomain.ChatRecord{{ID: "r1"}}}
	svc := NewService(gw, newMemStore())

	records, appErr := svc.History(context.Background(), 1, 0, 999)

	require.Nil(t, appErr)
	require.Len(t, records, 1)
	assert.Equal(t, "r1", records[0].ID)
}

func TestHistoryRefreshesTokenOnUnauthorized(t *testing.T) {
	gw := &stubGateway{recordsErr: dpaiDomain.ErrUnauthorized}
	store := newMemStore()
	svc := NewService(gw, store)
	original := createConversation(t, svc, 9)

	_, appErr := svc.History(context.Background(), 9, 1, 20)

	require.Nil(t, appErr)
	assert.Equal(t, original, store.data["9"].ConversationID, "会话应保留")
	assert.Equal(t, int64(2), gw.authCalls.Load())
}
