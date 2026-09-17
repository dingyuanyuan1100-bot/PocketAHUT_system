package interfaces

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-gonic/gin"
)

// chatCompletionRequest OpenAI Chat Completions 请求体。
// 同时兼容本模块早期的 `{message}` 简写形式。
type chatCompletionRequest struct {
	Model    string        `json:"model"`
	Message  string        `json:"message"`
	Messages []chatMessage `json:"messages"`
	Stream   *bool         `json:"stream"`
}

// chatMessage 请求中的一条消息；content 允许字符串或 [{type,text}] 数组。
type chatMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// userPrompt 取用户提问：优先显式 message，其次 messages 中最后一条 user 消息。
func (r *chatCompletionRequest) userPrompt() string {
	if strings.TrimSpace(r.Message) != "" {
		return r.Message
	}
	for i := len(r.Messages) - 1; i >= 0; i-- {
		if r.Messages[i].Role == roleUser {
			return messageContentText(r.Messages[i].Content)
		}
	}
	return ""
}

// messageContentText 兼容 content 为字符串或分片数组两种写法。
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

// Chat godoc
// @Summary 与安工小智对话（OpenAI Chat Completions 兼容）
// @Description 请求体兼容 OpenAI Chat Completions（messages）与本模块早期的 message 简写；
// @Description 默认流式返回 `data: {chat.completion.chunk}` 分块并以 `data: [DONE]` 结束，
// @Description 传 `stream: false` 时返回完整 `chat.completion` 对象。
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
	prompt := req.userPrompt()
	if strings.TrimSpace(prompt) == "" {
		writeOpenAIError(c, http.StatusBadRequest, "消息不能为空")
		return
	}
	model := req.Model
	if model == "" {
		model = defaultCompletionModel
	}
	// 缺省沿用本模块原有的流式行为。
	if req.Stream == nil || *req.Stream {
		h.streamCompletion(c, userID, prompt, model)
		return
	}
	h.completeOnce(c, userID, prompt, model)
}

// streamCompletion 以 Chat Completions 分块流式返回回答。
// 协议形状由 chatCompletionStream 独占，这里只做会话预建、SSE 头与 flush。
func (h *Handler) streamCompletion(c *gin.Context, userID int, prompt, model string) {
	ctx := c.Request.Context()
	// 先建立会话：失败时尚能返回标准错误响应，而不是已提交的 200 流。
	if _, appErr := h.svc.Conversation(ctx, userID); appErr != nil {
		writeOpenAIError(c, apperror.CodeToHTTPStatus(appErr.Code), appErr.Message)
		return
	}

	prepareSSE(c)
	stream := newChatCompletionStream(c.Writer, model, time.Now())
	_ = stream.Start()
	c.Writer.Flush()

	appErr := h.svc.SendMessageStream(ctx, userID, prompt, func(chunk dpaiDomain.Chunk) bool {
		keepGoing := stream.Chunk(chunk)
		c.Writer.Flush()
		return keepGoing
	})
	if appErr != nil {
		// 响应头已提交，无法回退为 4xx：按 Chat Completions 惯例在流内报错后正常收尾。
		_ = stream.Fail(appErr.Message)
		c.Writer.Flush()
	}
}

// completeOnce 以完整 chat.completion 对象返回回答（stream=false）。
func (h *Handler) completeOnce(c *gin.Context, userID int, prompt, model string) {
	ctx := c.Request.Context()
	content, usage, appErr := h.svc.SendMessageCollect(ctx, userID, prompt)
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

// writeOpenAIError 返回 OpenAI 风格错误对象，便于 SDK 直接读取 error.message。
// 这里是本模块刻意不复用项目响应信封的地方：OpenAI 兼容面需要它自己的错误形状。
func writeOpenAIError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": gin.H{"message": message, "type": openAIErrorType(status)}})
}

// openAIErrorType 把 HTTP 状态映射为 OpenAI 错误分类。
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
