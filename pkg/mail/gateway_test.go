package mail

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPoolGatewayEnsureOpen 开启状态通过，关闭状态报错。
func TestPoolGatewayEnsureOpen(t *testing.T) {
	open := &PoolGateway{closed: false}
	require.NoError(t, open.ensureOpen())

	closed := &PoolGateway{closed: true}
	require.Error(t, closed.ensureOpen())
	assert.Contains(t, closed.ensureOpen().Error(), "邮件网关已关闭")
}

// TestPoolGatewaySendClosed 关闭后发送直接报错（不触达发送池）。
func TestPoolGatewaySendClosed(t *testing.T) {
	g := &PoolGateway{closed: true}
	err := g.Send(context.Background(), Message{To: []string{"a@x.com"}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "邮件网关已关闭")
}

// TestPoolGatewayCloseIdempotent 已关闭的网关再次 Close 直接返回 nil。
func TestPoolGatewayCloseIdempotent(t *testing.T) {
	g := &PoolGateway{closed: true}
	require.NoError(t, g.Close(context.Background()))
}

// TestNewGatewayWithConfigBadPath 配置路径不存在时构造报错。
func TestNewGatewayWithConfigBadPath(t *testing.T) {
	_, err := newGatewayWithConfig("configs/definitely-not-exist.toml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "加载邮件配置失败")
}
