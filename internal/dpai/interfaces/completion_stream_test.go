package interfaces

import (
	"bytes"
	"testing"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 协议形状用纯输出断言，不经过 gin/HTTP —— 这是把协议状态机独立成 module 的收益。

func TestChatCompletionStreamWritesRoleDeltaFinishAndDone(t *testing.T) {
	var buf bytes.Buffer
	now := time.Unix(1700000000, 0)
	s := newChatCompletionStream(&buf, "m", now)

	require.NoError(t, s.Start())
	require.True(t, s.Chunk(dpaiDomain.Chunk{Content: "你"}))
	require.True(t, s.Chunk(dpaiDomain.Chunk{ReasoningContent: "想"}))
	require.False(t, s.Chunk(dpaiDomain.Chunk{
		IsEnd: true,
		Usage: dpaiDomain.Usage{PromptTokens: 1, CompletionTokens: 2, TotalTokens: 3},
	}))

	chunks := sseChunks(t, buf.String())
	require.Len(t, chunks, 5)

	require.Equal(t, objectChatCompletionChunk, chunks[0]["object"])
	require.Equal(t, "m", chunks[0]["model"])
	require.Equal(t, float64(1700000000), chunks[0]["created"])
	require.Contains(t, chunks[0]["id"], "chatcmpl-")

	deltaOf := func(chunk map[string]any) map[string]any {
		return chunk["choices"].([]any)[0].(map[string]any)["delta"].(map[string]any)
	}
	assert.Equal(t, roleAssistant, deltaOf(chunks[0])["role"])
	assert.Equal(t, "你", deltaOf(chunks[1])["content"])
	assert.Equal(t, "想", deltaOf(chunks[2])["reasoning_content"])

	final := chunks[3]
	finalChoice := final["choices"].([]any)[0].(map[string]any)
	assert.Equal(t, finishReasonStop, finalChoice["finish_reason"])
	usage := final["usage"].(map[string]any)
	assert.Equal(t, float64(3), usage["total_tokens"])

	assert.Equal(t, true, chunks[4]["done"])
}

func TestChatCompletionStreamSkipsEmptyDelta(t *testing.T) {
	var buf bytes.Buffer
	s := newChatCompletionStream(&buf, "m", time.Unix(0, 0))
	require.NoError(t, s.Start())

	require.True(t, s.Chunk(dpaiDomain.Chunk{Content: ""}))

	// 只有 role 首块，空分块不应产生额外数据行（流未结束，故没有 [DONE]）。
	assert.Len(t, sseChunks(t, buf.String()), 1)
}

func TestChatCompletionStreamIsClosedAfterEnd(t *testing.T) {
	var buf bytes.Buffer
	s := newChatCompletionStream(&buf, "m", time.Unix(0, 0))
	require.NoError(t, s.Start())
	require.False(t, s.Chunk(dpaiDomain.Chunk{IsEnd: true}))

	assert.False(t, s.Chunk(dpaiDomain.Chunk{Content: "late"}), "收尾后不再接受分块")
	assert.Equal(t, 1, bytes.Count(buf.Bytes(), []byte("data: [DONE]")), "[DONE] 只应写一次")
}

func TestChatCompletionStreamFailWritesErrorThenDone(t *testing.T) {
	var buf bytes.Buffer
	s := newChatCompletionStream(&buf, "m", time.Unix(0, 0))
	require.NoError(t, s.Start())

	require.NoError(t, s.Fail("上游炸了"))

	chunks := sseChunks(t, buf.String())
	require.Len(t, chunks, 3)
	errObj := chunks[1]["error"].(map[string]any)
	assert.Equal(t, "上游炸了", errObj["message"])
	assert.Equal(t, "upstream_error", errObj["type"])
	assert.Equal(t, true, chunks[2]["done"])

	// Fail 幂等：已收尾的流不再重复写错误。
	require.NoError(t, s.Fail("again"))
	assert.Len(t, sseChunks(t, buf.String()), 3, "已收尾的流不应重复写")
}
