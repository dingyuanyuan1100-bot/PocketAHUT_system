// Package interfaces 提供安工小智（dpai）的 HTTP 接口层。
//
// OpenAI Chat Completions 协议适配：请求解析、流式/完整响应改写、错误协议。
// 上游 Dify 私有 API 的分块格式改写集中在此，不外泄。
package interfaces

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-gonic/gin"
)

// ---------- 协议常量 ----------

const (
	objectChatCompletion      = "chat.completion"
	objectChatCompletionChunk = "chat.completion.chunk"
	defaultCompletionModel    = "angong-xiaozhi"
	roleAssistant             = "assistant"
	roleUser                  = "user"
	finishReasonStop          = "stop"
)

// ---------- 请求体 ----------

// chatCompletionRequest OpenAI Chat Completions 请求体。
// 上游 Dify 私有接口只接受单条 message，故这里只取最后一条用户输入。
type chatCompletionRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   *bool         `json:"stream"`
}

type chatMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// userPrompt 取 messages 中最后一条内容非空的 user 消息，并返回可直接展示的空因。
func (r *chatCompletionRequest) userPrompt() (string, string) {
	if prompt := lastUserText(r.Messages); prompt != "" {
		return prompt, ""
	}
	if hasUserMessage(r.Messages) {
		return "", "最后一条用户消息的 content 为空"
	}
	return "", "messages 里没有 role=user 的消息"
}

func lastUserText(messages []chatMessage) string {
	for _, message := range slices.Backward(messages) {
		if message.Role != roleUser {
			continue
		}
		if text := messageContentText(message.Content); text != "" {
			return text
		}
	}
	return ""
}

func hasUserMessage(messages []chatMessage) bool {
	for i := range messages {
		if messages[i].Role == roleUser {
			return true
		}
	}
	return false
}

// messageContentText 兼容 content 为字符串或 [{type,text}] 数组两种写法。
func messageContentText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text
	}
	var parts []struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return ""
	}
	var joined strings.Builder
	for _, part := range parts {
		joined.WriteString(part.Text)
	}
	return joined.String()
}

// ---------- 响应结构 ----------

type chatCompletionResponse struct {
	ID      string           `json:"id"`
	Object  string           `json:"object"`
	Created int64            `json:"created"`
	Model   string           `json:"model"`
	Choices []chatCompletion `json:"choices"`
	Usage   *usageBody       `json:"usage,omitempty"`
}

type chatCompletion struct {
	Index        int       `json:"index"`
	Message      chatDelta `json:"message"`
	FinishReason string    `json:"finish_reason"`
}

type chatCompletionChunk struct {
	ID      string       `json:"id"`
	Object  string       `json:"object"`
	Created int64        `json:"created"`
	Model   string       `json:"model"`
	Choices []chatChoice `json:"choices"`
	Usage   *usageBody   `json:"usage,omitempty"`
}

type chatChoice struct {
	Index        int       `json:"index"`
	Delta        chatDelta `json:"delta"`
	FinishReason *string   `json:"finish_reason"`
}

type chatDelta struct {
	Role             string `json:"role,omitempty"`
	Content          string `json:"content,omitempty"`
	ReasoningContent string `json:"reasoning_content,omitempty"`
}

type usageBody struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ---------- 流式改写器 ----------

// chatCompletionStream 把上游 Chunk 序列改写成 Chat Completions SSE 格式。
// 刻意只依赖 io.Writer（不依赖 gin/http），协议形状可用纯输出断言测试。
type chatCompletionStream struct {
	w       io.Writer
	id      string
	model   string
	created int64
	closed  bool
}

func newChatCompletionStream(w io.Writer, model string, now time.Time) *chatCompletionStream {
	return &chatCompletionStream{
		w:       w,
		id:      newCompletionID(now),
		model:   model,
		created: now.Unix(),
	}
}

func (s *chatCompletionStream) Start() {
	_ = s.emit(chatDelta{Role: roleAssistant}, nil, nil)
}

func (s *chatCompletionStream) Chunk(chunk dpaiDomain.Chunk) bool {
	if s.closed {
		return false
	}
	if delta := (chatDelta{Content: chunk.Content, ReasoningContent: chunk.ReasoningContent}); delta != (chatDelta{}) {
		if err := s.emit(delta, nil, nil); err != nil {
			return false
		}
	}
	if !chunk.IsEnd {
		return true
	}
	stop := finishReasonStop
	_ = s.emit(chatDelta{}, &stop, &usageBody{
		PromptTokens:     chunk.Usage.PromptTokens,
		CompletionTokens: chunk.Usage.CompletionTokens,
		TotalTokens:      chunk.Usage.TotalTokens,
	})
	_ = s.close()
	return false
}

func (s *chatCompletionStream) Fail(message string) error {
	if s.closed {
		return nil
	}
	if err := s.send(map[string]any{
		"error": map[string]any{"message": message, "type": "upstream_error"},
	}); err != nil {
		return err
	}
	return s.close()
}

func (s *chatCompletionStream) emit(delta chatDelta, finishReason *string, usage *usageBody) error {
	return s.send(chatCompletionChunk{
		ID:      s.id,
		Object:  objectChatCompletionChunk,
		Created: s.created,
		Model:   s.model,
		Choices: []chatChoice{{Index: 0, Delta: delta, FinishReason: finishReason}},
		Usage:   usage,
	})
}

func (s *chatCompletionStream) send(payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(s.w, "data: %s\n\n", data)
	return err
}

func (s *chatCompletionStream) close() error {
	s.closed = true
	_, err := io.WriteString(s.w, "data: [DONE]\n\n")
	return err
}

func newCompletionID(now time.Time) string {
	return "chatcmpl-" + strconv.FormatInt(now.UnixNano(), 36)
}

// ---------- Handler 方法 ----------

// Chat godoc
// @Summary 与安工小智对话（OpenAI Chat Completions 兼容）
// @Tags 安工小智
// @Security BearerAuth
// @Accept json
// @Produce text/event-stream
// @Param request body chatCompletionRequest true "对话请求"
// @Success 200 {string} string "SSE 流或 chat.completion 对象"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Failure 502 {object} response.Response "上游不可用"
// @Router /dpai/v1/chat/completions [post]
func (h *Handler) Chat(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}
	var req chatCompletionRequest
	if !httputil.BindJSON(c, &req) {
		return
	}
	prompt, reason := req.userPrompt()
	if prompt == "" {
		writeOpenAIError(c, http.StatusBadRequest, reason)
		return
	}
	model := req.Model
	if model == "" {
		model = defaultCompletionModel
	}
	if req.Stream == nil || *req.Stream {
		h.streamCompletion(c, userID, prompt, model)
		return
	}
	h.completeOnce(c, userID, prompt, model)
}

func (h *Handler) streamCompletion(c *gin.Context, userID int, prompt, model string) {
	ctx := c.Request.Context()
	if _, appErr := h.svc.Conversation(ctx, userID); appErr != nil {
		writeOpenAIError(c, apperror.CodeToHTTPStatus(appErr.Code), appErr.Message)
		return
	}

	prepareSSE(c)
	stream := newChatCompletionStream(c.Writer, model, time.Now())
	stream.Start()
	c.Writer.Flush()

	appErr := h.svc.SendMessageStream(ctx, userID, prompt, func(chunk dpaiDomain.Chunk) bool {
		keepGoing := stream.Chunk(chunk)
		c.Writer.Flush()
		return keepGoing
	})
	if appErr != nil {
		_ = stream.Fail(appErr.Message)
		c.Writer.Flush()
	}
}

func (h *Handler) completeOnce(c *gin.Context, userID int, prompt, model string) {
	content, usage, appErr := h.svc.SendMessageCollect(c.Request.Context(), userID, prompt)
	if appErr != nil {
		writeOpenAIError(c, apperror.CodeToHTTPStatus(appErr.Code), appErr.Message)
		return
	}
	now := time.Now()
	c.JSON(http.StatusOK, chatCompletionResponse{
		ID:      newCompletionID(now),
		Object:  objectChatCompletion,
		Created: now.Unix(),
		Model:   model,
		Choices: []chatCompletion{{
			Index:        0,
			Message:      chatDelta{Role: roleAssistant, Content: content},
			FinishReason: finishReasonStop,
		}},
		Usage: &usageBody{
			PromptTokens:     usage.PromptTokens,
			CompletionTokens: usage.CompletionTokens,
			TotalTokens:      usage.TotalTokens,
		},
	})
}

func writeOpenAIError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": gin.H{"message": message, "type": openAIErrorType(status)}})
}

func openAIErrorType(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "invalid_request_error"
	case http.StatusUnauthorized, http.StatusForbidden:
		return "authentication_error"
	case http.StatusTooManyRequests:
		return "rate_limit_error"
	case http.StatusNotFound:
		return "not_found_error"
	default:
		return "api_error"
	}
}
