package client

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/mail"
)

// MailMessage 邮件消息体（保持向下兼容）。
type MailMessage struct {
	To          []string
	Subject     string
	Body        string
	ContentType mail.ContentType
}

// MailTask 邮件投递任务（保持向下兼容）。
type MailTask struct {
	ID          string
	Message     MailMessage
	CreatedAt   int64
	Attempt     int
	MaxAttempts int
}

// MailGateway 邮件网关抽象，负责发送邮件（保持向下兼容）。
type MailGateway interface {
	Enqueue(ctx context.Context, message MailMessage) (string, error)
	Send(ctx context.Context, message MailMessage) error
	Close(ctx context.Context) error
}

// PoolMailGateway 基于 mail.Pool 的邮件网关实现。
type PoolMailGateway struct {
	pool   *mail.Pool
	closed bool
	mu     sync.Mutex
}

// NewMailClient 创建基于多账号池的邮件网关。
func NewMailClient() (MailGateway, error) {
	cfg, err := mail.LoadConfig("")
	if err != nil {
		return nil, fmt.Errorf("加载邮件配置失败: %w", err)
	}

	pool, err := mail.NewPool(cfg)
	if err != nil {
		return nil, fmt.Errorf("初始化邮件发送池失败: %w", err)
	}

	logger.SysLog(fmt.Sprintf("mail client initialized: accounts=%v", pool.AccountNames()))
	return &PoolMailGateway{pool: pool}, nil
}

// NewMailClientWithConfig 使用指定配置路径创建邮件网关。
func NewMailClientWithConfig(configPath string) (MailGateway, error) {
	cfg, err := mail.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("加载邮件配置失败: %w", err)
	}

	pool, err := mail.NewPool(cfg)
	if err != nil {
		return nil, fmt.Errorf("初始化邮件发送池失败: %w", err)
	}

	return &PoolMailGateway{pool: pool}, nil
}

func toMailMessage(msg MailMessage) *mail.Message {
	return &mail.Message{
		To:          msg.To,
		Subject:     msg.Subject,
		Body:        msg.Body,
		ContentType: msg.ContentType,
	}
}

// ensureOpen 检查网关未关闭，已关闭时返回错误。
func (g *PoolMailGateway) ensureOpen() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return fmt.Errorf("邮件网关已关闭")
	}
	return nil
}

// Enqueue 将邮件提交到池中发送。
func (g *PoolMailGateway) Enqueue(ctx context.Context, message MailMessage) (string, error) {
	if err := g.ensureOpen(); err != nil {
		return "", err
	}

	mailMsg := toMailMessage(message)
	if err := g.pool.Send(ctx, mailMsg); err != nil {
		return "", err
	}

	return fmt.Sprintf("mail-%d", time.Now().UnixNano()), nil
}

// Send 直接同步发送邮件。
func (g *PoolMailGateway) Send(ctx context.Context, message MailMessage) error {
	if err := g.ensureOpen(); err != nil {
		return err
	}

	mailMsg := toMailMessage(message)
	return g.pool.Send(ctx, mailMsg)
}

// Close 关闭邮件网关。
func (g *PoolMailGateway) Close(ctx context.Context) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.closed {
		return nil
	}
	g.closed = true

	done := make(chan struct{})
	gopool.Go(func() {
		_ = g.pool.Close()
		close(done)
	})

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		logger.SysLog("mail gateway stopped")
		return nil
	}
}
