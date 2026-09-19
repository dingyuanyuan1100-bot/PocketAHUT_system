package interfaces

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/pkg/logger"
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

type usageBody = dpaiDomain.Usage

// ---------- 错误协议 ----------

// openAIErrorBody 用于 writeOpenAIError 的 typed struct，替代 gin.H 避免 map 分配
// ponytail: typed struct 省去 map[string]any 的 interface boxing

type openAIErrorBody struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

func writeOpenAIError(c *gin.Context, status int, message string) {
	var body openAIErrorBody
	body.Error.Message = message
	body.Error.Type = openAIErrorType(status)
	c.JSON(status, body)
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

// ---------- SSE 工具 ----------

// sseWriteDeadlineWarnOnce 只首次记录「不支持清除写截止」。
var sseWriteDeadlineWarnOnce sync.Once

// prepareSSE 设置 SSE 响应头、清除本请求的写截止并立即提交。
func prepareSSE(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Accel-Buffering", "no")
	if err := http.NewResponseController(c.Writer).SetWriteDeadline(time.Time{}); err != nil {
		sseWriteDeadlineWarnOnce.Do(func() {
			logger.SysError("清除流式响应写截止失败，长回答将受全局 WriteTimeout 约束: " + err.Error())
		})
	}
	c.Status(http.StatusOK)
	c.Writer.Flush()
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
	u := chunk.Usage
	_ = s.emit(chatDelta{}, &stop, &u)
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
	// ponytail: 直接写入避免 fmt.Fprintf 的反射分配
	if sw, ok := s.w.(io.StringWriter); ok {
		_, err = sw.WriteString("data: ")
	} else {
		_, err = s.w.Write([]byte("data: "))
	}
	if err != nil {
		return err
	}
	_, err = s.w.Write(data)
	if err != nil {
		return err
	}
	_, err = io.WriteString(s.w, "\n\n")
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
