package application

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/pkg/apperror"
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
	openUnauthorizedFirst bool
	chatErr               error
	chatUnauthorizedFirst bool
	chunks                []dpaiDomain.Chunk
	records               []dpaiDomain.ChatRecord
	recordsErr            error

	lastToken   string
	lastConv    string
	lastMessage string

	// authBlock 非 nil 时 Authenticate 阻塞至其关闭，用于制造并发首聊窗口。
	authBlock chan struct{}
}

func (g *stubGateway) Authenticate(ctx context.Context) (string, error) {
	if g.authBlock != nil {
		<-g.authBlock
	}
	if g.failAuth != nil {
		return "", g.failAuth
	}
	return "tok-" + itoa(g.authCalls.Add(1)), nil
}

func (g *stubGateway) OpenConversation(ctx context.Context, token string) (string, error) {
	n := g.openCalls.Add(1)
	if g.openUnauthorizedFirst && n == 1 {
		return "", dpaiDomain.ErrUnauthorized
	}
	if g.failOpen != nil {
		return "", g.failOpen
	}
	return "conv-" + itoa(n), nil
}

func (g *stubGateway) ChatMessageStream(ctx context.Context, token, conversationID, message string, fn func(dpaiDomain.Chunk) bool) error {
	g.lastToken = token
	g.lastConv = conversationID
	g.lastMessage = message
	if g.chatUnauthorizedFirst && g.chatCalls.Add(1) == 1 {
		return dpaiDomain.ErrUnauthorized
	}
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
	g.lastToken = token
	g.lastConv = conversationID
	if g.recordsErr != nil && g.recordsCalls.Add(1) == 1 {
		return nil, g.recordsErr
	}
	return g.records, nil
}

func (g *stubGateway) ChatClientList(ctx context.Context, token string, page, size int) ([]dpaiDomain.ClientConversation, error) {
	return nil, nil
}

func itoa(n int64) string { return string(rune('0' + n)) }

// memStore 内存会话缓存。并发调用（并发首聊测试）下必须加锁：map 并发写会 fatal。
type memStore struct {
	mu   sync.Mutex
	data map[string]*dpaiDomain.Session
}

func newMemStore() *memStore {
	return &memStore{data: map[string]*dpaiDomain.Session{}}
}

func (s *memStore) Get(ctx context.Context, userID string) (*dpaiDomain.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data[userID], nil
}

func (s *memStore) Save(ctx context.Context, userID string, session *dpaiDomain.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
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

// collectStream 收集一次流式回答的正文。
func collectStream(t *testing.T, svc *Service, userID int, message string) (string, *apperror.AppError) {
	t.Helper()
	var sb strings.Builder
	appErr := svc.SendMessageStream(context.Background(), userID, message, func(chunk dpaiDomain.Chunk) bool {
		sb.WriteString(chunk.Content)
		return !chunk.IsEnd
	})
	return sb.String(), appErr
}

// ---------- 会话建立 ----------

func TestConversationCreatesAndCachesSession(t *testing.T) {
	gw := &stubGateway{}
	svc := NewService(gw, newMemStore(), "")

	first := createConversation(t, svc, 42)
	second := createConversation(t, svc, 42)

	assert.Equal(t, first, second, "二次调用应复用缓存会话")
	assert.Equal(t, int64(1), gw.authCalls.Load())
	assert.Equal(t, int64(1), gw.openCalls.Load())
}

func TestConversationIsolatedPerUser(t *testing.T) {
	gw := &stubGateway{}
	svc := NewService(gw, newMemStore(), "")

	first := createConversation(t, svc, 1)
	second := createConversation(t, svc, 2)

	assert.NotEqual(t, first, second, "不同用户必须拿到各自会话")
	assert.Equal(t, int64(2), gw.openCalls.Load(), "每用户独立认证与建会话")
}

// TestConversationConcurrentFirstCallCreatesSingleSession 并发首聊只能建出一个会话。
// 回归：缓存都 miss 时各建一个会话，后写覆盖后会留下不再被引用的「孤儿会话」，
// 落在其中的消息上下文随之丢失。
func TestConversationConcurrentFirstCallCreatesSingleSession(t *testing.T) {
	gw := &stubGateway{authBlock: make(chan struct{})}
	store := newMemStore()
	svc := NewService(gw, store, "")

	const n = 8
	ids := make([]string, n)
	errs := make([]*apperror.AppError, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ids[idx], errs[idx] = svc.Conversation(context.Background(), 5)
		}(i)
	}

	// 等所有 goroutine 都进入 ensureSession（首个阻塞在 Authenticate，其余等待合并）。
	time.Sleep(200 * time.Millisecond)
	close(gw.authBlock)
	wg.Wait()

	for i, appErr := range errs {
		require.Nil(t, appErr, "index=%d", i)
	}
	for i := range ids {
		assert.Equal(t, ids[0], ids[i], "并发首聊应拿到同一会话")
	}
	assert.Equal(t, int64(1), gw.authCalls.Load(), "只应认证一次")
	assert.Equal(t, int64(1), gw.openCalls.Load(), "只应创建一个会话")
}

// TestConversationConcurrentDifferentUsersAreNotMerged 并发合并只作用于同一 userID。
func TestConversationConcurrentDifferentUsersAreNotMerged(t *testing.T) {
	gw := &stubGateway{}
	svc := NewService(gw, newMemStore(), "")

	const n = 4
	ids := make([]string, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ids[idx], _ = svc.Conversation(context.Background(), 100+idx)
		}(i)
	}
	wg.Wait()

	seen := map[string]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	assert.Len(t, seen, n, "不同用户必须各自建会话")
	assert.Equal(t, int64(n), gw.openCalls.Load())
}

func TestConversationAuthenticateFailureSurfacesUpstreamError(t *testing.T) {
	svc := NewService(&stubGateway{failAuth: errors.New("boom")}, newMemStore(), "")

	_, appErr := svc.Conversation(context.Background(), 1)

	require.NotNil(t, appErr)
	assert.Equal(t, "UPSTREAM_ERROR", string(appErr.Code))
}

func TestConversationOpenFailureSurfacesUpstreamError(t *testing.T) {
	svc := NewService(&stubGateway{failOpen: errors.New("boom")}, newMemStore(), "")

	_, appErr := svc.Conversation(context.Background(), 1)

	require.NotNil(t, appErr)
	assert.Equal(t, "UPSTREAM_ERROR", string(appErr.Code))
}

// ---------- 发消息 ----------

func TestSendMessageRejectsEmptyMessage(t *testing.T) {
	svc := NewService(&stubGateway{}, newMemStore(), "")

	appErr := svc.SendMessageStream(context.Background(), 1, "   ", func(dpaiDomain.Chunk) bool { return true })

	require.NotNil(t, appErr)
	assert.Equal(t, "INVALID_PARAM", string(appErr.Code))
}

func TestSendMessageStreamUsesCachedConversation(t *testing.T) {
	gw := &stubGateway{}
	svc := NewService(gw, newMemStore(), "")
	conversationID := createConversation(t, svc, 7)

	content, appErr := collectStream(t, svc, 7, "你好")

	require.Nil(t, appErr)
	assert.Equal(t, "你好！", content)
	assert.Equal(t, conversationID, gw.lastConv)
	assert.Equal(t, "你好", gw.lastMessage)
	assert.Equal(t, int64(1), gw.openCalls.Load(), "已有会话不应重复创建")
}

func TestSendMessageStreamStopsWhenCallbackReturnsFalse(t *testing.T) {
	gw := &stubGateway{chunks: []dpaiDomain.Chunk{
		{Content: "a"},
		{Content: "b"},
		{Content: "c", IsEnd: true},
	}}
	svc := NewService(gw, newMemStore(), "")

	var seen []string
	appErr := svc.SendMessageStream(context.Background(), 1, "hi", func(chunk dpaiDomain.Chunk) bool {
		seen = append(seen, chunk.Content)
		return false // 只接受第一块
	})

	require.Nil(t, appErr)
	assert.Equal(t, []string{"a"}, seen, "回调返回 false 后不应继续读取")
}

func TestSendMessageStreamRefreshesTokenOnUnauthorizedKeepingConversation(t *testing.T) {
	gw := &stubGateway{chatUnauthorizedFirst: true}
	store := newMemStore()
	svc := NewService(gw, store, "")
	original := createConversation(t, svc, 7)
	oldToken := store.data["7"].Token

	_, appErr := collectStream(t, svc, 7, "你好")

	require.Nil(t, appErr)
	assert.Equal(t, int64(2), gw.chatCalls.Load(), "401 后应重试一次")
	assert.Equal(t, int64(2), gw.authCalls.Load(), "401 后应重新认证")
	assert.Equal(t, original, gw.lastConv, "会话应保留，token 过期不应丢历史")
	assert.Equal(t, original, store.data["7"].ConversationID)
	assert.NotEqual(t, oldToken, store.data["7"].Token, "token 应被刷新")
}

func TestSendMessageStreamUpstreamFailureIsWrapped(t *testing.T) {
	svc := NewService(&stubGateway{chatErr: errors.New("dial fail")}, newMemStore(), "")

	_, appErr := collectStream(t, svc, 1, "hi")

	require.NotNil(t, appErr)
	assert.Equal(t, "UPSTREAM_ERROR", string(appErr.Code))
}

// ---------- 非流式聚合 ----------

func TestSendMessageCollectAggregatesContentAndUsage(t *testing.T) {
	svc := NewService(&stubGateway{}, newMemStore(), "")

	content, usage, appErr := svc.SendMessageCollect(context.Background(), 1, "你好")

	require.Nil(t, appErr)
	assert.Equal(t, "你好！", content)
	assert.Equal(t, dpaiDomain.Usage{PromptTokens: 3, CompletionTokens: 2, TotalTokens: 5}, usage)
}

// ---------- 历史消息 ----------

func TestHistoryNormalizesPagingAndReturnsRecords(t *testing.T) {
	gw := &stubGateway{records: []dpaiDomain.ChatRecord{{ID: "r1"}}}
	svc := NewService(gw, newMemStore(), "")

	records, appErr := svc.History(context.Background(), 1, "", 0, 999)

	require.Nil(t, appErr)
	require.Len(t, records, 1)
	assert.Equal(t, "r1", records[0].ID)
}

func TestHistoryRefreshesTokenOnUnauthorized(t *testing.T) {
	gw := &stubGateway{recordsErr: dpaiDomain.ErrUnauthorized}
	store := newMemStore()
	svc := NewService(gw, store, "")
	original := createConversation(t, svc, 9)

	_, appErr := svc.History(context.Background(), 9, "", 1, 20)

	require.Nil(t, appErr)
	assert.Equal(t, original, store.data["9"].ConversationID, "会话应保留")
	assert.Equal(t, int64(2), gw.authCalls.Load())
}

// TestSendMessageStreamIncompleteStreamIsPartialResult 截断的流标记为部分结果，而不是当作完整回答。
func TestSendMessageStreamIncompleteStreamIsPartialResult(t *testing.T) {
	svc := NewService(&stubGateway{chatErr: dpaiDomain.ErrStreamIncomplete}, newMemStore(), "")

	_, appErr := collectStream(t, svc, 1, "hi")

	require.NotNil(t, appErr)
	assert.Equal(t, "UPSTREAM_PARTIAL_RESULT", string(appErr.Code))
}

// TestGatewayUnauthorizedContractRefreshesTokenOnce 任何走会话的方法遇到会话失效，
// 都应恰好刷新一次 token 并保留既有会话。
func TestGatewayUnauthorizedContractRefreshesTokenOnce(t *testing.T) {
	cases := []struct {
		name    string
		gateway *stubGateway
		run     func(t *testing.T, svc *Service)
	}{
		{
			name:    "History",
			gateway: &stubGateway{recordsErr: dpaiDomain.ErrUnauthorized},
			run: func(t *testing.T, svc *Service) {
				t.Helper()
				records, appErr := svc.History(context.Background(), 3, "", 1, 20)
				require.Nil(t, appErr)
				assert.Empty(t, records)
			},
		},
		{
			name:    "SendMessageStream",
			gateway: &stubGateway{chatUnauthorizedFirst: true},
			run: func(t *testing.T, svc *Service) {
				t.Helper()
				_, appErr := collectStream(t, svc, 3, "hi")
				require.Nil(t, appErr)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newMemStore()
			svc := NewService(tc.gateway, store, "")
			original := createConversation(t, svc, 3)
			authBefore := tc.gateway.authCalls.Load()

			tc.run(t, svc)

			assert.Equal(t, authBefore+1, tc.gateway.authCalls.Load(), "会话失效应恰好刷新一次 token")
			assert.Equal(t, original, store.data["3"].ConversationID, "会话应保留")
		})
	}
}

// ---------- 新建对话 ----------

// TestNewConversationRotatesConversationAndKeepsToken 新建对话只換 conversation_id，保留 token。
func TestNewConversationRotatesConversationAndKeepsToken(t *testing.T) {
	gw := &stubGateway{}
	store := newMemStore()
	svc := NewService(gw, store, "")
	original := createConversation(t, svc, 7)
	tokenBefore := store.data["7"].Token

	opened, appErr := svc.NewConversation(context.Background(), 7)

	require.Nil(t, appErr)
	assert.NotEqual(t, original, opened, "应拿到一条新会话")
	assert.Equal(t, opened, store.data["7"].ConversationID, "新会话应覆盖缓存")
	assert.Equal(t, tokenBefore, store.data["7"].Token, "无需重新认证，token 应保留")
	assert.Equal(t, int64(2), gw.openCalls.Load())
	assert.Equal(t, int64(1), gw.authCalls.Load(), "只应在首次建会话时认证一次")
}

// TestNewConversationRefreshesTokenOnUnauthorized 会话失效时先刷新 token 再建新会话。
func TestNewConversationRefreshesTokenOnUnauthorized(t *testing.T) {
	gw := &stubGateway{openUnauthorizedFirst: true}
	store := newMemStore()
	// 预置已有会话：建新会话时的首次 chat/open 即返回 401。
	store.data["7"] = &dpaiDomain.Session{Token: "tok-seed", ConversationID: "conv-seed"}
	svc := NewService(gw, store, "")

	opened, appErr := svc.NewConversation(context.Background(), 7)

	require.Nil(t, appErr)
	assert.Equal(t, "conv-2", opened, "刷新 token 后重试应成功")
	assert.Equal(t, opened, store.data["7"].ConversationID)
	assert.Equal(t, int64(1), gw.authCalls.Load(), "应重新认证一次")
	assert.NotEqual(t, "tok-seed", store.data["7"].Token, "token 应被刷新")
}

// ---------- 系统提示词 ----------

// TestSendMessageStreamPrependsSystemPrompt 配置了系统提示词时前置拼接到用户消息。
func TestSendMessageStreamPrependsSystemPrompt(t *testing.T) {
	gw := &stubGateway{}
	svc := NewService(gw, newMemStore(), "只回答校内问题")

	_, appErr := collectStream(t, svc, 1, "你好")

	require.Nil(t, appErr)
	assert.Equal(t, "只回答校内问题\n\n你好", gw.lastMessage)
}

// TestSendMessageStreamWithoutSystemPromptSendsRawMessage 未配置时不改动用户消息。
func TestSendMessageStreamWithoutSystemPromptSendsRawMessage(t *testing.T) {
	gw := &stubGateway{}
	svc := NewService(gw, newMemStore(), "")

	_, appErr := collectStream(t, svc, 1, "你好")

	require.Nil(t, appErr)
	assert.Equal(t, "你好", gw.lastMessage)
}

// TestHistoryDoesNotCarrySystemPrompt 系统提示词只作用于发消息，不影响历史查询。
func TestHistoryDoesNotCarrySystemPrompt(t *testing.T) {
	gw := &stubGateway{records: []dpaiDomain.ChatRecord{{ID: "r1"}}}
	svc := NewService(gw, newMemStore(), "只回答校内问题")

	records, appErr := svc.History(context.Background(), 1, "", 1, 20)

	require.Nil(t, appErr)
	require.Len(t, records, 1)
	assert.Equal(t, "conv-1", gw.lastConv)
	assert.Empty(t, gw.lastMessage, "历史查询不应触发消息拼接")
}
