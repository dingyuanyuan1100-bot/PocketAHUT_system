// Package application 编排安工小智（dpai）会话：上游适配、用户维度会话缓存与重认证。
package application

import (
	"context"
	"errors"
	"io"
	"strconv"
	"strings"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/pkg/apperror"
)

// Gateway 安工小智上游接口。并发语义：实现须支持并发调用。
type Gateway interface {
	Authenticate(ctx context.Context) (string, error)
	OpenConversation(ctx context.Context, token string) (string, error)
	ChatMessage(ctx context.Context, token, conversationID, message string) (io.ReadCloser, error)
	ChatRecords(ctx context.Context, token, conversationID string, page, size int) ([]dpaiDomain.ChatRecord, error)
}

// SessionStore 用户会话缓存。
type SessionStore interface {
	Get(ctx context.Context, userID string) (*dpaiDomain.Session, error)
	Save(ctx context.Context, userID string, session *dpaiDomain.Session) error
}

// Service 安工小智服务。
// 并发语义：会话缓存以 userID 为键；同一用户并发首聊可能各自建一次会话，
// 后写覆盖（无害：旧会话不再被引用）。
type Service struct {
	client   Gateway
	sessions SessionStore
}

// NewService 创建安工小智服务。
func NewService(client Gateway, sessions SessionStore) *Service {
	return &Service{client: client, sessions: sessions}
}

// 历史消息分页上界，防御客户端传入超大 size。
const (
	defaultHistorySize = 20
	maxHistorySize     = 50
)

// Conversation 返回当前用户的会话 ID，不存在时创建。
func (s *Service) Conversation(ctx context.Context, userID int) (string, *apperror.AppError) {
	session, appErr := s.ensureSession(ctx, userID)
	if appErr != nil {
		return "", appErr
	}
	return session.ConversationID, nil
}

// SendMessage 发送消息，返回上游 SSE 流（调用方负责 Close 并透传给客户端）。
func (s *Service) SendMessage(ctx context.Context, userID int, message string) (io.ReadCloser, *apperror.AppError) {
	if strings.TrimSpace(message) == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "消息不能为空")
	}
	session, appErr := s.ensureSession(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}
	stream, err := s.client.ChatMessage(ctx, session.Token, session.ConversationID, message)
	if errors.Is(err, dpaiDomain.ErrUnauthorized) {
		// token 失效：只换 token，保留既有会话（上游 conversation 跨 token 有效）。
		if session, appErr = s.refreshToken(ctx, userID, session); appErr != nil {
			return nil, appErr
		}
		stream, err = s.client.ChatMessage(ctx, session.Token, session.ConversationID, message)
	}
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "安工小智回复失败，请稍后重试", err)
	}
	return stream, nil
}

// History 查询当前用户会话的历史消息（升序）。
func (s *Service) History(ctx context.Context, userID, page, size int) ([]dpaiDomain.ChatRecord, *apperror.AppError) {
	page, size = normalizePaging(page, size)
	session, appErr := s.ensureSession(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}
	records, err := s.client.ChatRecords(ctx, session.Token, session.ConversationID, page, size)
	if errors.Is(err, dpaiDomain.ErrUnauthorized) {
		if session, appErr = s.refreshToken(ctx, userID, session); appErr != nil {
			return nil, appErr
		}
		records, err = s.client.ChatRecords(ctx, session.Token, session.ConversationID, page, size)
	}
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询聊天记录失败", err)
	}
	return records, nil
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

// toKey 会话缓存键：与其余 sys_cred 一致，用 userID 字符串。
func toKey(userID int) string { return strconv.Itoa(userID) }

// ensureSession 返回可用会话；缓存缺失时创建并落库。
func (s *Service) ensureSession(ctx context.Context, userID int) (*dpaiDomain.Session, *apperror.AppError) {
	session, err := s.sessions.Get(ctx, toKey(userID))
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "读取安工小智会话失败", err)
	}
	if session != nil && session.Token != "" && session.ConversationID != "" {
		return session, nil
	}
	return s.newSession(ctx, userID)
}

// newSession 首次建立会话：认证并创建 conversation，覆盖写入缓存。
func (s *Service) newSession(ctx context.Context, userID int) (*dpaiDomain.Session, *apperror.AppError) {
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
	if err := s.sessions.Save(ctx, toKey(userID), session); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "保存安工小智会话失败", err)
	}
	return session, nil
}
