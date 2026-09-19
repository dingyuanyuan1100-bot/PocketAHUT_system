// Package application 编排安工小智（dpai）会话：上游适配、用户维度会话缓存与重认证。
package application

import (
	"context"
	"errors"
	"strconv"
	"strings"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/pkg/apperror"
	"golang.org/x/sync/singleflight"
)

// Gateway 安工小智上游接口。并发语义：实现须支持并发调用。
//
// 会话失效契约：任何**使用 token** 的方法在收到上游 401 时必须返回
// dpaiDomain.ErrUnauthorized，由本层统一决定刷新 token 并重试一次。
// Authenticate 是例外：它校验的是站点 access_token，不代表用户会话失效，
// 因此返回普通错误（否则会被当成会话失效而反复重试）。
type Gateway interface {
	Authenticate(ctx context.Context) (string, error)
	OpenConversation(ctx context.Context, token string) (string, error)
	// ChatMessageStream 逐块回调上游回答；fn 返回 false 表示调用方不再需要后续分块。
	ChatMessageStream(ctx context.Context, token, conversationID, message string, fn func(dpaiDomain.Chunk) bool) error
	ChatRecords(ctx context.Context, token, conversationID string, page, size int) ([]dpaiDomain.ChatRecord, error)
	ChatClientList(ctx context.Context, token string, page, size int) ([]dpaiDomain.ClientConversation, error)
}

// SessionStore 用户会话缓存。
type SessionStore interface {
	Get(ctx context.Context, userID string) (*dpaiDomain.Session, error)
	Save(ctx context.Context, userID string, session *dpaiDomain.Session) error
}

// Service 安工小智服务。
// 并发语义：会话缓存以 userID 为键；同一用户并发首聊由 singleflight 合并为一次建会话，
// 合并由首个调用者的 ctx 驱动（其取消会让等待者一并失败，下次调用重建）。
type Service struct {
	client       Gateway
	sessions     SessionStore
	systemPrompt string
	group        singleflight.Group
}

// NewService 创建安工小智服务。systemPrompt 非空时前置拼接到每条用户消息。
func NewService(client Gateway, sessions SessionStore, systemPrompt string) *Service {
	return &Service{client: client, sessions: sessions, systemPrompt: systemPrompt}
}

// withSystemPrompt 把系统指令前置到用户消息。
// 上游 chat_message 没有 system 字段、应用也未声明可注入的输入变量，
// 所以这是后端影响提示词的唯一途径。
func (s *Service) withSystemPrompt(message string) string {
	if s.systemPrompt == "" {
		return message
	}
	return s.systemPrompt + "\n\n" + message
}

// 历史消息分页上界，防御客户端传入超大 size。
const (
	defaultHistorySize = 20
	maxHistorySize     = 50
)

// Conversation 返回当前用户的会话 ID，不存在时创建。
func (s *Service) Conversation(ctx context.Context, userID int) (string, *apperror.AppError) {
	ctx = dpaiDomain.WithUserID(ctx, strconv.Itoa(userID))
	session, appErr := s.ensureSession(ctx, userID)
	if appErr != nil {
		return "", appErr
	}
	return session.ConversationID, nil
}

// NewConversation 为当前用户开启一条新会话（旧会话不再被引用）。
// 复用既有 token：上游 chat/open 每次都会分配新的 conversation_id，因此无需重新认证；
// token 失效时由 runWithSession 刷新后重试。
func (s *Service) NewConversation(ctx context.Context, userID int) (string, *apperror.AppError) {
	ctx = dpaiDomain.WithUserID(ctx, strconv.Itoa(userID))
	var conversationID string
	appErr := s.runWithSession(ctx, userID, func(token, _ string) *apperror.AppError {
		opened, err := s.client.OpenConversation(ctx, token)
		if err != nil {
			return apperror.WrapAppError(apperror.ErrCodeUpstreamError, "创建安工小智会话失败", err)
		}
		if _, appErr := s.saveSession(ctx, userID, token, opened); appErr != nil {
			return appErr
		}
		conversationID = opened
		return nil
	})
	if appErr != nil {
		return "", appErr
	}
	return conversationID, nil
}

// SendMessageStream 发送消息，把回答分块逐块交给 fn。
// fn 返回 false 时提前停止读取上游（不视为错误）。
func (s *Service) SendMessageStream(ctx context.Context, userID int, message string, fn func(dpaiDomain.Chunk) bool) *apperror.AppError {
	ctx = dpaiDomain.WithUserID(ctx, strconv.Itoa(userID))
	if strings.TrimSpace(message) == "" {
		return apperror.NewAppError(apperror.ErrCodeInvalidParam, "消息不能为空")
	}
	message = s.withSystemPrompt(message)
	return s.runWithSession(ctx, userID, func(token, conversationID string) *apperror.AppError {
		err := s.client.ChatMessageStream(ctx, token, conversationID, message, fn)
		if errors.Is(err, dpaiDomain.ErrStreamIncomplete) {
			// 上游未给出终止标记：内容可能被截断，标记为部分结果而不是当作完整回答。
			return apperror.WrapAppError(apperror.ErrCodeUpstreamPartialResult, "回答可能不完整，请重试", err)
		}
		if err != nil {
			return apperror.WrapAppError(apperror.ErrCodeUpstreamError, "安工小智回复失败，请稍后重试", err)
		}
		return nil
	})
}

// SendMessageCollect 发送消息并等整条回答结束，返回完整正文与用量（非流式调用方使用）。
func (s *Service) SendMessageCollect(ctx context.Context, userID int, message string) (string, dpaiDomain.Usage, *apperror.AppError) {
	var content strings.Builder
	var usage dpaiDomain.Usage
	appErr := s.SendMessageStream(ctx, userID, message, func(chunk dpaiDomain.Chunk) bool {
		content.WriteString(chunk.Content)
		if chunk.IsEnd {
			usage = chunk.Usage
			return false
		}
		return true
	})
	if appErr != nil {
		return "", dpaiDomain.Usage{}, appErr
	}
	return content.String(), usage, nil
}

// ClientList 查询当前用户的对话列表（分页）。
func (s *Service) ClientList(ctx context.Context, userID, page, size int) ([]dpaiDomain.ClientConversation, *apperror.AppError) {
	ctx = dpaiDomain.WithUserID(ctx, strconv.Itoa(userID))
	page, size = normalizePaging(page, size)
	var convs []dpaiDomain.ClientConversation
	appErr := s.runWithSession(ctx, userID, func(token, _ string) *apperror.AppError {
		result, err := s.client.ChatClientList(ctx, token, page, size)
		if err != nil {
			return apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询对话列表失败", err)
		}
		convs = result
		return nil
	})
	if appErr != nil {
		return nil, appErr
	}
	return convs, nil
}

// History 查询指定对话的历史消息（升序）。
// conversationID 为空时走缓存会话，非空时查指定对话（支持切换）。
func (s *Service) History(ctx context.Context, userID int, conversationID string, page, size int) ([]dpaiDomain.ChatRecord, *apperror.AppError) {
	ctx = dpaiDomain.WithUserID(ctx, strconv.Itoa(userID))
	page, size = normalizePaging(page, size)
	var records []dpaiDomain.ChatRecord
	appErr := s.runWithSession(ctx, userID, func(token, cid string) *apperror.AppError {
		target := cid
		if conversationID != "" {
			target = conversationID
		}
		result, err := s.client.ChatRecords(ctx, token, target, page, size)
		if err != nil {
			return apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询聊天记录失败", err)
		}
		records = result
		return nil
	})
	if appErr != nil {
		return nil, appErr
	}
	return records, nil
}

// runWithSession 在有效会话上执行一次操作；上游报 token 失效时刷新 token 后重试一次
// （只换 token、保留 conversation，避免丢失上下文）。
func (s *Service) runWithSession(ctx context.Context, userID int, op func(token, conversationID string) *apperror.AppError) *apperror.AppError {
	session, appErr := s.ensureSession(ctx, userID)
	if appErr != nil {
		return appErr
	}
	// opErr 成功时为 typed-nil（*AppError），必须先判空：typed-nil 传给 errors.Is
	// 会被当成非 nil error 并调用 Unwrap 而崩溃。
	opErr := op(session.Token, session.ConversationID)
	if opErr == nil || !errors.Is(opErr, dpaiDomain.ErrUnauthorized) {
		return opErr
	}
	if session, appErr = s.refreshToken(ctx, userID, session); appErr != nil {
		return appErr
	}
	return op(session.Token, session.ConversationID)
}

// normalizePaging 收敛分页参数到上游可接受范围。
func normalizePaging(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = defaultHistorySize
	}
	if size > maxHistorySize {
		size = maxHistorySize
	}
	return page, size
}


// ensureSession 返回可用会话；缓存缺失时创建并落库。
func (s *Service) ensureSession(ctx context.Context, userID int) (*dpaiDomain.Session, *apperror.AppError) {
	session, err := s.sessions.Get(ctx, strconv.Itoa(userID))
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "读取安工小智会话失败", err)
	}
	if session != nil && session.Token != "" && session.ConversationID != "" {
		return session, nil
	}
	return s.newSession(ctx, userID)
}

// newSession 首次建立会话；同一 userID 的并发调用合并为一次。
// 不合并会各建一个会话并互相覆盖，留下不再被引用的「孤儿会话」，
// 落在其中的消息上下文随之丢失。
func (s *Service) newSession(ctx context.Context, userID int) (*dpaiDomain.Session, *apperror.AppError) {
	value, err, _ := s.group.Do(strconv.Itoa(userID), func() (any, error) {
		session, appErr := s.createSession(ctx, userID)
		if appErr != nil {
			return nil, appErr
		}
		return session, nil
	})
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "创建安工小智会话失败", err)
	}
	session, ok := value.(*dpaiDomain.Session)
	if !ok {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "安工小智会话缓存类型异常")
	}
	return session, nil
}

// createSession 真实建立会话：认证 + 创建 conversation + 落库。
func (s *Service) createSession(ctx context.Context, userID int) (*dpaiDomain.Session, *apperror.AppError) {
	token, err := s.client.Authenticate(ctx)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "安工小智登录失败，请稍后重试", err)
	}
	conversationID, err := s.client.OpenConversation(ctx, token)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "创建安工小智会话失败", err)
	}
	return s.saveSession(ctx, userID, token, conversationID)
}

// refreshToken 重新认证但保留既有会话：上游 conversation 在换 token 后仍可读写，
// 因此 token 过期不应丢弃用户的聊天历史。
func (s *Service) refreshToken(ctx context.Context, userID int, current *dpaiDomain.Session) (*dpaiDomain.Session, *apperror.AppError) {
	token, err := s.client.Authenticate(ctx)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "安工小智登录失败，请稍后重试", err)
	}
	return s.saveSession(ctx, userID, token, current.ConversationID)
}

// saveSession 落库并返回会话。
func (s *Service) saveSession(ctx context.Context, userID int, token, conversationID string) (*dpaiDomain.Session, *apperror.AppError) {
	session := &dpaiDomain.Session{Token: token, ConversationID: conversationID}
	if err := s.sessions.Save(ctx, strconv.Itoa(userID), session); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "保存安工小智会话失败", err)
	}
	return session, nil
}
