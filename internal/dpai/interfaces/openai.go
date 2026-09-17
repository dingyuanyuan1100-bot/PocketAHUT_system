package interfaces

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-gonic/gin"
)

// 本模块对外输出遵循 OpenAI Chat Completions 协议（流式分块 / 完整对象），
// 以便直接用 OpenAI SDK 或兼容前端对接；上游 Dify 私有分块在本层被改写，不外泄。
const (
	objectChatCompletion      = "chat.completion"
	objectChatCompletionChunk = "chat.completion.chunk"
	defaultCompletionModel    = "angong-xiaozhi"
	roleAssistant             = "assistant"
	roleUser                  = "user"
	finishReasonStop          = "stop"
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

// ---------- 响应结构 ----------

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

type usageBody struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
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
// @Router /dpai/chat [post]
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
func (h *Handler) streamCompletion(c *gin.Context, userID int, prompt, model string) {
	ctx := c.Request.Context()
	// 先建立会话：失败时尚能返回标准错误响应，而不是已提交的 200 流。
	if _, appErr := h.svc.Conversation(ctx, userID); appErr != nil {
		writeOpenAIError(c, apperror.CodeToHTTPStatus(appErr.Code), appErr.Message)
		return
	}

	id := newCompletionID()
	created := time.Now().Unix()
	prepareSSE(c)
	// 首块声明 role，符合 Chat Completions 约定。
	_ = writeChunk(c.Writer, id, model, created, chatDelta{Role: roleAssistant}, nil, nil)
	c.Writer.Flush()

	finished := false
	appErr := h.svc.SendMessageStream(ctx, userID, prompt, func(chunk dpaiDomain.Chunk) bool {
		delta := chatDelta{Content: chunk.Content, ReasoningContent: chunk.ReasoningContent}
		if delta != (chatDelta{}) {
			if err := writeChunk(c.Writer, id, model, created, delta, nil, nil); err != nil {
				return false
			}
			c.Writer.Flush()
		}
		if chunk.IsEnd {
			finished = true
			writeFinalChunk(c.Writer, id, model, created, &usageBody{
				PromptTokens:     chunk.Usage.PromptTokens,
				CompletionTokens: chunk.Usage.CompletionTokens,
				TotalTokens:      chunk.Usage.TotalTokens,
			})
			return false
		}
		return true
	})
	if appErr != nil {
		// 响应头已提交，无法回退为 4xx：按 Chat Completions 惯例在流内报错后正常收尾。
		_ = writeStreamError(c.Writer, appErr.Message)
		_, _ = io.WriteString(c.Writer, "data: [DONE]\n\n")
		c.Writer.Flush()
		return
	}
	if !finished {
		// 上游流意外结束（未给 is_end）：补上正常结束块，避免客户端一直等 [DONE]。
		writeFinalChunk(c.Writer, id, model, created, nil)
	}
}

// writeFinalChunk 写结束块（finish_reason=stop，可带 usage）并跟一个 [DONE]。
func writeFinalChunk(w io.Writer, id, model string, created int64, usage *usageBody) {
	stop := finishReasonStop
	_ = writeChunk(w, id, model, created, chatDelta{}, &stop, usage)
	_, _ = io.WriteString(w, "data: [DONE]\n\n")
}

// completeOnce 以完整 chat.completion 对象返回回答（stream=false）。
func (h *Handler) completeOnce(c *gin.Context, userID int, prompt, model string) {
	ctx := c.Request.Context()
	content, usage, appErr := h.svc.SendMessageCollect(ctx, userID, prompt)
	if appErr != nil {
		writeOpenAIError(c, apperror.CodeToHTTPStatus(appErr.Code), appErr.Message)
		return
	}
	c.JSON(http.StatusOK, chatCompletionResponse{
		ID:      newCompletionID(),
		Object:  objectChatCompletion,
		Created: time.Now().Unix(),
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

// writeChunk 写一个 Chat Completions 分块；usage 非 nil 时附在结束块上。
func writeChunk(w io.Writer, id, model string, created int64, delta chatDelta, finishReason *string, usage *usageBody) error {
	chunk := chatCompletionChunk{
		ID:      id,
		Object:  objectChatCompletionChunk,
		Created: created,
		Model:   model,
		Choices: []chatChoice{{Index: 0, Delta: delta, FinishReason: finishReason}},
		Usage:   usage,
	}
	data, err := json.Marshal(chunk)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "data: %s\n\n", data)
	return err
}

// writeStreamError 在已开始的流内报告错误（OpenAI 兼容客户端识别 error 字段）。
func writeStreamError(w io.Writer, message string) error {
	data, err := json.Marshal(gin.H{"error": gin.H{"message": message, "type": "upstream_error"}})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "data: %s\n\n", data)
	return err
}

// writeOpenAIError 返回 OpenAI 风格错误对象，便于 SDK 直接读取 error.message。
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

// newCompletionID 生成本次回答的 id（chatcmpl- 前缀与 OpenAI 一致）。
func newCompletionID() string {
	return "chatcmpl-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}
