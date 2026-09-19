// Package domain 定义 dpai（安工小智，Dify v1.10 私有 App API）的领域模型。
package domain

import "errors"

// ErrUnauthorized 上游返回 401（token 失效）。
// 定义在 domain 层：上游适配层负责识别，业务层负责重建会话，两边都不互相依赖。
var ErrUnauthorized = errors.New("dpai token 失效")

// ErrStreamIncomplete 上游流在结束前未给出终止标记（is_end）。
// 只有上游适配层知道终止标记是否必需，故完成契约在此定义，消费者不再自行猜测。
var ErrStreamIncomplete = errors.New("dpai 流未正常结束")

// Session 用户在 dpai 上的会话状态。
//
// Token 由 access_token 换取，其内部 client_id 决定 chat/client 列表可见范围，
// 因此必须按用户独立保存（共享 token 会让所有人看到彼此的会话列表）。
// ConversationID 为当前会话，向上游校验时跨 token 有效，故后端把它作为授权边界：
// 只允许访问本用户会话，拒绝客户端传入任意 conversation_id。
type Session struct {
	Token          string `json:"token"`
	ConversationID string `json:"conversation_id"`
}

// ChatRecord 会话内的一条问答记录（对外视图）。
// 使用本项目词汇：上游私有字段名（problem_text/answer_text/chat_id 等）由适配层吸收，
// 否则上游重命名会直接变成我们对外契约的破坏性变更。
type ChatRecord struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	Question       string `json:"question"`
	Answer         string `json:"answer"`
	CreatedAt      string `json:"createdAt,omitempty"`
}

// Chunk 上游流式回答的一个分块（已归一化为本项目词汇）。
type Chunk struct {
	// Content 回答正文增量；ReasoningContent 推理过程增量（思考型模型）。
	Content          string
	ReasoningContent string
	// IsEnd 标记流的最后一块（仅它携带 Usage）。
	IsEnd bool
	Usage Usage
}

// Usage 一次回答的 token 用量。
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ClientConversation 对话列表中的一条记录（对外视图）。
type ClientConversation struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ClientID string `json:"clientId"`
}
