package client

import (
	"context"
	"testing"

	"github.com/domye/campus/pkg/mail"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestToMailMessage 业务消息体转换为 mail.Message。
func TestToMailMessage(t *testing.T) {
	got := toMailMessage(MailMessage{
		To:      []string{"a@x.com"},
		Subject: "主题",
		Body:    "内容",
	})
	assert.Equal(t, []string{"a@x.com"}, got.To)
	assert.Equal(t, "主题", got.Subject)
	assert.Equal(t, "内容", got.Body)
	assert.Equal(t, mail.ContentType(""), got.ContentType)
}

// TestPoolMailGatewayEnsureOpen 开启状态通过，关闭状态报错。
func TestPoolMailGatewayEnsureOpen(t *testing.T) {
	open := &PoolMailGateway{closed: false}
	require.NoError(t, open.ensureOpen())

	closed := &PoolMailGateway{closed: true}
	require.Error(t, closed.ensureOpen())
	assert.Contains(t, closed.ensureOpen().Error(), "邮件网关已关闭")
}

// TestPoolMailGatewaySendClosed 关闭后发送直接报错（不触达发送池）。
func TestPoolMailGatewaySendClosed(t *testing.T) {
	g := &PoolMailGateway{closed: true}
	err := g.Send(context.Background(), MailMessage{To: []string{"a@x.com"}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "邮件网关已关闭")
}

// TestPoolMailGatewayEnqueueClosed 关闭后入队报错。
func TestPoolMailGatewayEnqueueClosed(t *testing.T) {
	g := &PoolMailGateway{closed: true}
	_, err := g.Enqueue(context.Background(), MailMessage{To: []string{"a@x.com"}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "邮件网关已关闭")
}

// TestPoolMailGatewayCloseIdempotent 已关闭的网关再次 Close 直接返回 nil。
func TestPoolMailGatewayCloseIdempotent(t *testing.T) {
	g := &PoolMailGateway{closed: true}
	require.NoError(t, g.Close(context.Background()))
}

// TestNewMailClientWithConfigBadPath 配置路径不存在时构造报错。
func TestNewMailClientWithConfigBadPath(t *testing.T) {
	_, err := NewMailClientWithConfig("configs/definitely-not-exist.toml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "加载邮件配置失败")
}
