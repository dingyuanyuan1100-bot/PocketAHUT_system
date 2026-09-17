package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// upstreamSSE 上游原始分块（含 node_* 等内部字段，解析时应被忽略）。
const upstreamSSE = "data: {\"chat_id\":\"c1\",\"content\":\"你\",\"is_end\":false,\"node_id\":\"n1\",\"usage\":{\"prompt_tokens\":0,\"completion_tokens\":0,\"total_tokens\":0}}\n\n" +
	"data: {\"content\":\"好\",\"reasoning_content\":\"想一想\",\"is_end\":false}\n\n" +
	"data: {\"content\":\"\",\"is_end\":true,\"usage\":{\"prompt_tokens\":3,\"completion_tokens\":2,\"total_tokens\":5}}\n\n"

func TestScanDpaiChatStreamParsesChunks(t *testing.T) {
	var chunks []dpaiDomain.Chunk

	err := scanDpaiChatStream(strings.NewReader(upstreamSSE), func(chunk dpaiDomain.Chunk) bool {
		chunks = append(chunks, chunk)
		return true
	})

	require.NoError(t, err)
	require.Len(t, chunks, 3)
	assert.Equal(t, "你", chunks[0].Content)
	assert.False(t, chunks[0].IsEnd)
	assert.Equal(t, "好", chunks[1].Content)
	assert.Equal(t, "想一想", chunks[1].ReasoningContent)
	assert.True(t, chunks[2].IsEnd)
	assert.Equal(t, dpaiDomain.Usage{PromptTokens: 3, CompletionTokens: 2, TotalTokens: 5}, chunks[2].Usage)
}

func TestScanDpaiChatStreamStopsOnFalse(t *testing.T) {
	var count int

	err := scanDpaiChatStream(strings.NewReader(upstreamSSE), func(dpaiDomain.Chunk) bool {
		count++
		return false
	})

	require.NoError(t, err, "提前停止不是错误")
	assert.Equal(t, 1, count)
}

func TestScanDpaiChatStreamRejectsMalformedChunk(t *testing.T) {
	err := scanDpaiChatStream(strings.NewReader("data: {not json}\n\n"), func(dpaiDomain.Chunk) bool { return true })

	require.Error(t, err)
	assert.Contains(t, err.Error(), "解析上游流分块失败")
}

func TestScanDpaiChatStreamIgnoresNonDataLines(t *testing.T) {
	var count int

	err := scanDpaiChatStream(strings.NewReader(": keep-alive\n\nevent: ping\n\ndata: {\"content\":\"a\",\"is_end\":true}\n\n"), func(dpaiDomain.Chunk) bool {
		count++
		return true
	})

	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestDpaiChatMessageStreamCallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/application/chat_message/conv-1", r.URL.Path)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(upstreamSSE))
	}))
	t.Cleanup(srv.Close)

	var content strings.Builder
	err := newDpaiClient(srv).ChatMessageStream(context.Background(), "tok-1", "conv-1", "hi", func(chunk dpaiDomain.Chunk) bool {
		content.WriteString(chunk.Content)
		return true
	})

	require.NoError(t, err)
	assert.Equal(t, "你好", content.String())
}

func TestDpaiChatMessageStreamPropagatesUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	err := newDpaiClient(srv).ChatMessageStream(context.Background(), "tok-1", "conv-1", "hi", func(dpaiDomain.Chunk) bool { return true })

	require.ErrorIs(t, err, dpaiDomain.ErrUnauthorized)
}
