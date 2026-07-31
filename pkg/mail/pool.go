package mail

import (
	"context"
	"crypto/tls"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/domye/campus/pkg/logger"
	gomail "gopkg.in/mail.v2"
)

// Pool 多账号邮件发送池，支持加权轮询与故障自动切换。
type Pool struct {
	accounts    []*accountEntry
	totalWeight int
	mu          sync.Mutex
	counter     uint64
}

type accountEntry struct {
	name     string
	weight   int
	dialer   *gomail.Dialer
	from     string
	fromName string
}

// NewPool 根据配置创建邮件发送池。
func NewPool(cfg *Config) (*Pool, error) {
	if cfg == nil {
		return nil, fmt.Errorf("mail: 配置不能为空")
	}

	pool := &Pool{
		accounts: make([]*accountEntry, 0, len(cfg.Accounts)),
	}

	for _, acct := range cfg.Accounts {
		dialer := gomail.NewDialer(acct.Host, acct.Port, acct.Username, acct.Password)
		dialer.Timeout = time.Duration(acct.Timeout) * time.Second
		dialer.SSL = acct.UseTLS
		dialer.TLSConfig = &tls.Config{ServerName: acct.Host}

		pool.totalWeight += acct.Weight
		pool.accounts = append(pool.accounts, &accountEntry{
			name:     acct.Name,
			weight:   acct.Weight,
			dialer:   dialer,
			from:     acct.From,
			fromName: acct.FromName,
		})
	}

	logger.SysLog(fmt.Sprintf("mail pool initialized: accounts=%d total_weight=%d",
		len(pool.accounts), pool.totalWeight))
	return pool, nil
}

// Send 发送邮件，按加权轮询选择账号，失败时自动切换到下一个可用账号。
func (p *Pool) Send(ctx context.Context, msg *Message) error {
	if err := msg.Normalize(); err != nil {
		return err
	}

	p.mu.Lock()
	entries := make([]*accountEntry, len(p.accounts))
	copy(entries, p.accounts)
	poolSize := len(entries)
	totalWeight := p.totalWeight
	p.mu.Unlock()

	if poolSize == 0 {
		return ErrNoAvailableAccount
	}

	// 加权轮询：用 counter 取模 totalWeight
	idx := int(atomic.AddUint64(&p.counter, 1) % uint64(totalWeight))

	startIdx := 0
	cumWeight := 0
	for i, e := range entries {
		cumWeight += e.weight
		if idx < cumWeight {
			startIdx = i
			break
		}
	}

	var lastErr error
	for i := 0; i < poolSize; i++ {
		entry := entries[(startIdx+i)%poolSize]
		err := sendWithEntry(ctx, entry, msg)
		if err == nil {
			return nil
		}
		logger.SysError(fmt.Sprintf("mail pool: account %q 发送失败: %v", entry.name, err))
		lastErr = err
	}

	logger.SysError(fmt.Sprintf("mail pool: 所有账号均发送失败, last_err=%v", lastErr))
	return fmt.Errorf("%w: %v", ErrAllAccountsFailed, lastErr)
}

// SendFrom 使用指定名称的账号发送邮件。
func (p *Pool) SendFrom(ctx context.Context, msg *Message, accountName string) error {
	if err := msg.Normalize(); err != nil {
		return err
	}

	p.mu.Lock()
	entries := make([]*accountEntry, len(p.accounts))
	copy(entries, p.accounts)
	p.mu.Unlock()

	for _, entry := range entries {
		if entry.name == accountName {
			return sendWithEntry(ctx, entry, msg)
		}
	}

	return fmt.Errorf("mail pool: 未找到账号 %q", accountName)
}

// Close 释放池中所有资源。
func (p *Pool) Close() error {
	logger.SysLog("mail pool closed")
	return nil
}

// AccountNames 返回池中所有账号名称。
func (p *Pool) AccountNames() []string {
	p.mu.Lock()
	defer p.mu.Unlock()

	names := make([]string, len(p.accounts))
	for i, e := range p.accounts {
		names[i] = e.name
	}
	return names
}

// PickRandom 随机选取一个账号。
func (p *Pool) PickRandom() (*accountEntry, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.accounts) == 0 {
		return nil, ""
	}
	idx := rand.Intn(len(p.accounts))
	return p.accounts[idx], p.accounts[idx].name
}

func sendWithEntry(ctx context.Context, entry *accountEntry, msg *Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	m := gomail.NewMessage()
	m.SetAddressHeader("From", entry.from, entry.fromName)
	m.SetHeader("To", msg.To...)
	m.SetHeader("Subject", msg.Subject)
	m.SetBody(string(msg.ContentType), msg.Body)

	if err := entry.dialer.DialAndSend(m); err != nil {
		return fmt.Errorf("SMTP 发送失败: %w", err)
	}
	return nil
}
