package client

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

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
	c := NewDpaiClient(&http.Transport{}, "", baseURL, "", "")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	token, err := c.Authenticate(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	conversationID, err := c.OpenConversation(ctx, token)
	require.NoError(t, err)
	require.NotEmpty(t, conversationID)

	stream, err := c.ChatMessage(ctx, token, conversationID, "你好")
	require.NoError(t, err)
	defer stream.Close()

	var sawEnd, sawContent bool
	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		var chunk struct {
			Content string `json:"content"`
			IsEnd   bool   `json:"is_end"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data:")), &chunk); err != nil {
			t.Fatalf("SSE 分块不是合法 JSON: %v", err)
		}
		if chunk.Content != "" {
			sawContent = true
		}
		if chunk.IsEnd {
			sawEnd = true
			break
		}
	}
	require.True(t, sawContent, "SSE 流应包含回复内容")
	require.True(t, sawEnd, "SSE 流应以 is_end 结束")

	records, err := c.ChatRecords(ctx, token, conversationID, 1, 20)
	require.NoError(t, err)
	require.NotEmpty(t, records, "会话应留下一条记录")
	require.NotEmpty(t, records[0].ProblemText)
}
