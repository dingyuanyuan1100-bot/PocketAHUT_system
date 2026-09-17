package interfaces

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-gonic/gin"
)

// chatCompletionRequest OpenAI Chat Completions 请求体。
// 上游 Dify 私有接口只接受单条 message，故这里只取最后一条用户输入。
type chatCompletionRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   *bool         `json:"stream"`
}

// chatMessage 请求中的一条消息；content 允许字符串或 [{type,text}] 数组。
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

// lastUserText 取最后一条内容非空的 user 消息文本。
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

// hasUserMessage 判断是否存在任意 user 消息（用于区分“没有用户消息”与“内容为空”）。
func hasUserMessage(messages []chatMessage) bool {
	for i := range messages {
		if messages[i].Role == roleUser {
			return true
		}
	}
	return false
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
// @Description 请求体为 OpenAI Chat Completions 的 messages；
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
	prompt, reason := req.userPrompt()
	if prompt == "" {
		writeOpenAIError(c, http.StatusBadRequest, reason)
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
	stream.Start()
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
