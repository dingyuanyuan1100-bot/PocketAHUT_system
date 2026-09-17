package interfaces

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
)

// 本模块对外输出遵循 OpenAI Chat Completions 协议（流式分块 / 完整对象），
// 上游 Dify 私有分块的改写集中在本文件，不外泄。
const (
	objectChatCompletion      = "chat.completion"
	objectChatCompletionChunk = "chat.completion.chunk"
	defaultCompletionModel    = "angong-xiaozhi"
	roleAssistant             = "assistant"
	roleUser                  = "user"
	finishReasonStop          = "stop"
)

// ---------- 协议结构 ----------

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

// ---------- 流式改写 ----------

// chatCompletionStream 把上游 Chunk 序列改写成 Chat Completions 线格式。
//
// 它是协议状态的唯一持有者：首块 role、增量 delta、结束块（finish_reason + usage）、
// 流内错误、`data: [DONE]` 收尾。刻意只依赖 io.Writer（不依赖 gin/http），
// 因此协议形状可以用纯输出断言测试，而不必起 HTTP 栈。
type chatCompletionStream struct {
	w       io.Writer
	id      string
	model   string
	created int64
	closed  bool
}

// newChatCompletionStream 创建一次回答的协议改写器。
func newChatCompletionStream(w io.Writer, model string, now time.Time) *chatCompletionStream {
	return &chatCompletionStream{
		w:       w,
		id:      newCompletionID(now),
		model:   model,
		created: now.Unix(),
	}
}

// Start 写首块（role=assistant），符合 Chat Completions 约定。
// 不返回错误：写失败只能放弃本次流，由 Chunk 的返回值统一表达。
func (s *chatCompletionStream) Start() {
	_ = s.emit(chatDelta{Role: roleAssistant}, nil, nil)
}

// Chunk 写一个上游分块；返回 false 表示本流已收尾，调用方应停止读取上游。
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

// Fail 在已提交头的流内报告错误（OpenAI 兼容客户端识别 error 字段），随后收尾。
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

// emit 写一个 Chat Completions 分块。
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

// send 序列化并写出一条 SSE 数据行。
func (s *chatCompletionStream) send(payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(s.w, "data: %s\n\n", data)
	return err
}

// close 写 `data: [DONE]` 并标记流结束（幂等）。
func (s *chatCompletionStream) close() error {
	s.closed = true
	_, err := io.WriteString(s.w, "data: [DONE]\n\n")
	return err
}

// newCompletionID 生成本次回答的 id（chatcmpl- 前缀与 OpenAI 一致）。
func newCompletionID(now time.Time) string {
	return "chatcmpl-" + strconv.FormatInt(now.UnixNano(), 36)
}
