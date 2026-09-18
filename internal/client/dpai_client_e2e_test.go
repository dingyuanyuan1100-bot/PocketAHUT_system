package client

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/stretchr/testify/require"
)

// TestDpaiE2EAgainstRealUpstream 打真实「安工小智」上游的冒烟测试：
// 认证 → 建会话 → 发消息（SSE）→ 查记录。默认跳过，DPAI_E2E=1 时运行。
func TestDpaiE2EAgainstRealUpstream(t *testing.T) {
	if os.Getenv("DPAI_E2E") != "1" {
		t.Skip("设置 DPAI_E2E=1 运行真实上游冒烟")
	}
	// access_token 与 app_id 留空：走站点自动发现。
	const baseURL = "https://dpai.ahut.edu.cn"
	c := NewDpaiClient(&http.Transport{}, nil, "", baseURL, "", "")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	token, err := c.Authenticate(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	conversationID, err := c.OpenConversation(ctx, token)
	require.NoError(t, err)
	require.NotEmpty(t, conversationID)

	var sawEnd, sawContent bool
	err = c.ChatMessageStream(ctx, token, conversationID, "你好", func(chunk dpaiDomain.Chunk) bool {
		if chunk.Content != "" {
			sawContent = true
		}
		if chunk.IsEnd {
			sawEnd = true
			return false
		}
		return true
	})
	require.NoError(t, err)
	require.True(t, sawContent, "SSE 流应包含回复内容")
	require.True(t, sawEnd, "SSE 流应以 is_end 结束")

	records, err := c.ChatRecords(ctx, token, conversationID, 1, 20)
	require.NoError(t, err)
	require.NotEmpty(t, records, "会话应留下一条记录")
	require.NotEmpty(t, records[0].Question)
	require.NotEmpty(t, records[0].CreatedAt, "create_time 应映射到 CreatedAt（上游无 created_at）")
}
