package mail

import (
	"context"
	"fmt"
	"sync"

	"github.com/domye/campus/pkg/logger"
)

// Gateway 邮件网关抽象，负责发送邮件。
type Gateway interface {
	Send(ctx context.Context, message Message) error
	Close(ctx context.Context) error
}

// PoolGateway 基于 Pool 的邮件网关实现。
type PoolGateway struct {
	pool   *Pool
	closed bool
	mu     sync.Mutex
}

// NewGateway 创建基于多账号配置的邮件网关。
func NewGateway() (Gateway, error) {
	return newGatewayWithConfig("")
}

// newGatewayWithConfig 使用指定配置路径创建邮件网关（空路径取默认）。
func newGatewayWithConfig(configPath string) (Gateway, error) {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("加载邮件配置失败: %w", err)
	}

	pool, err := NewPool(cfg)
	if err != nil {
		return nil, fmt.Errorf("初始化邮件发送池失败: %w", err)
	}

	logger.SysLog(fmt.Sprintf("mail client initialized: accounts=%v", pool.AccountNames()))
	return &PoolGateway{pool: pool}, nil
}

// ensureOpen 检查网关未关闭，已关闭时返回错误。
func (g *PoolGateway) ensureOpen() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return fmt.Errorf("邮件网关已关闭")
	}
	return nil
}

// Send 直接同步发送邮件。
func (g *PoolGateway) Send(ctx context.Context, message Message) error {
	if err := g.ensureOpen(); err != nil {
		return err
	}
	return g.pool.Send(ctx, &message)
}

// Close 关闭邮件网关（gomail dialer 无连接池资源，仅标记关闭拦截后续发送）。
func (g *PoolGateway) Close(_ context.Context) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.closed {
		return nil
	}
	g.closed = true
	logger.SysLog("mail gateway stopped")
	return nil
}
