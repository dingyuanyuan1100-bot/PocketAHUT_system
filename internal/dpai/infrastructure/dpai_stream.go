package infrastructure

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
)

// ---------- SSE 流解析 ----------

const (
	dpaiSSEDataPrefix = "data:"
	maxDpaiChunkBytes = 1 << 20
)

type dpaiStreamPayload struct {
	Content          string           `json:"content"`
	ReasoningContent string           `json:"reasoning_content"`
	IsEnd            bool             `json:"is_end"`
	Usage            dpaiDomain.Usage `json:"usage"`
}

func scanDpaiChatStream(r io.Reader, fn func(dpaiDomain.Chunk) bool) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxDpaiChunkBytes)
	sawEnd := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, dpaiSSEDataPrefix) {
			continue
		}
		// ponytail: trimPrefix 后直接 trim 空格，省一次中间 string 分配
		data := strings.TrimSpace(line[len(dpaiSSEDataPrefix):])
		var payload dpaiStreamPayload
		if err := json.Unmarshal([]byte(data), &payload); err != nil {
			return fmt.Errorf("解析上游流分块失败: %w", err)
		}
		if payload.IsEnd {
			sawEnd = true
		}
		if !fn(dpaiDomain.Chunk{
			Content:          payload.Content,
			ReasoningContent: payload.ReasoningContent,
			IsEnd:            payload.IsEnd,
			Usage:            payload.Usage,
		}) {
			return nil
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if !sawEnd {
		return dpaiDomain.ErrStreamIncomplete
	}
	return nil
}

// ---------- 历史记录映射 ----------

type dpaiChatRecordPayload struct {
	ID          string `json:"id"`
	ChatID      string `json:"chat_id"`
	ProblemText string `json:"problem_text"`
	AnswerText  string `json:"answer_text"`
	CreatedAt   string `json:"create_time"`
}

func toChatRecords(payloads []dpaiChatRecordPayload) []dpaiDomain.ChatRecord {
	records := make([]dpaiDomain.ChatRecord, 0, len(payloads))
	for _, p := range payloads {
		records = append(records, dpaiDomain.ChatRecord{
			ID:             p.ID,
			ConversationID: p.ChatID,
			Question:       p.ProblemText,
			Answer:         p.AnswerText,
			CreatedAt:      p.CreatedAt,
		})
	}
	return records
}

// ---------- 对话列表映射 ----------

type dpaiChatClientPayload struct {
	ID            string `json:"id"`
	ApplicationID string `json:"application_id"`
	Abstract      string `json:"abstract"`
	ClientID      string `json:"client_id"`
}

func toClientConversations(payloads []dpaiChatClientPayload) []dpaiDomain.ClientConversation {
	convs := make([]dpaiDomain.ClientConversation, 0, len(payloads))
	for _, p := range payloads {
		name := p.Abstract
		if len(name) > 40 {
			name = name[:40] + "…"
		}
		if name == "" {
			name = "新对话"
		}
		convs = append(convs, dpaiDomain.ClientConversation{
			ID:       p.ID,
			Name:     name,
			ClientID: p.ClientID,
		})
	}
	return convs
}
