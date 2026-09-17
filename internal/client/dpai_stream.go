package client

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
)

// dpaiSSEDataPrefix 上游 SSE 行的数据前缀（`data: {json}`）。
const dpaiSSEDataPrefix = "data:"

// maxDpaiChunkBytes 单行上限；长回答的分块可能较大，留足余量。
const maxDpaiChunkBytes = 1 << 20

// dpaiStreamPayload 上游分块中与业务相关的字段（其余 node_*/view_type 等属上游内部结构，不透出）。
type dpaiStreamPayload struct {
	Content          string           `json:"content"`
	ReasoningContent string           `json:"reasoning_content"`
	IsEnd            bool             `json:"is_end"`
	Usage            dpaiDomain.Usage `json:"usage"`
}

// ChatMessageStream 发送消息并把上游分块逐块回调；fn 返回 false 时提前停止（不视为错误）。
func (c *DpaiClient) ChatMessageStream(ctx context.Context, token, conversationID, message string, fn func(dpaiDomain.Chunk) bool) error {
	stream, err := c.ChatMessage(ctx, token, conversationID, message)
	if err != nil {
		return err
	}
	defer stream.Close()
	return scanDpaiChatStream(stream, fn)
}

// scanDpaiChatStream 逐块解析上游 SSE；fn 返回 false 时提前停止（不视为错误）。
func scanDpaiChatStream(r io.Reader, fn func(dpaiDomain.Chunk) bool) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxDpaiChunkBytes)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, dpaiSSEDataPrefix) {
			continue
		}
		var payload dpaiStreamPayload
		if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, dpaiSSEDataPrefix))), &payload); err != nil {
			return fmt.Errorf("解析上游流分块失败: %w", err)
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
	return scanner.Err()
}
