package client

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	gomail "gopkg.in/mail.v2"
)

const (
	defaultMailQueueSize   = 256
	defaultMailWorkerCount = 2
)

var (
	ErrMailQueueFull      = errors.New("邮件发送队列已满")
	ErrMailGatewayClosed  = errors.New("邮件网关已关闭")
	ErrEmptyMailRecipient = errors.New("收件人不能为空")
	ErrEmptyMailSubject   = errors.New("邮件主题不能为空")
	ErrEmptyMailBody      = errors.New("邮件正文不能为空")
)

type MailContentType string

const (
	// MailContentTypeText 纯文本邮件内容类型
	MailContentTypeText MailContentType = "text/plain"
	// MailContentTypeHTML HTML 邮件内容类型
	MailContentTypeHTML MailContentType = "text/html"
)

// MailMessage 邮件消息体
type MailMessage struct {
	To          []string
	Subject     string
	Body        string
	ContentType MailContentType
}

// MailTask 邮件投递任务
type MailTask struct {
	ID          string
	Message     MailMessage
	CreatedAt   time.Time
	Attempt     int
	MaxAttempts int
}

// MailGateway 邮件网关抽象，负责同步发送、异步入队与关闭
type MailGateway interface {
	Enqueue(context.Context, MailMessage) (string, error)
	Send(context.Context, MailMessage) error
	Close(context.Context) error
}

// MailSender 邮件发送器抽象，负责实际投递邮件
type MailSender interface {
	Send(context.Context, MailTask) error
}

// MailQueue 邮件任务队列抽象，负责缓冲和分发待发送任务
type MailQueue interface {
	Enqueue(context.Context, MailTask) error
	Dequeue() <-chan MailTask
	Close()
	Drain() <-chan MailTask
}

// BufferedMailQueue 基于 channel 的内存邮件队列
type BufferedMailQueue struct {
	ch        chan MailTask
	closed    atomic.Bool
	closeOnce sync.Once
}

// NewBufferedMailQueue 创建带缓冲的内存邮件队列
func NewBufferedMailQueue(size int) *BufferedMailQueue {
	if size <= 0 {
		size = defaultMailQueueSize
	}

	return &BufferedMailQueue{ch: make(chan MailTask, size)}
}

// Enqueue 将邮件任务压入队列；若队列已满则立即返回错误
func (q *BufferedMailQueue) Enqueue(ctx context.Context, task MailTask) error {
	if q.closed.Load() {
		return ErrMailGatewayClosed
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case q.ch <- task:
		return nil
	default:
		return ErrMailQueueFull
	}
}

// Dequeue 返回底层任务读取通道，供 worker 消费
func (q *BufferedMailQueue) Dequeue() <-chan MailTask {
	return q.ch
}

// Close 关闭队列，阻止后续入队并通知消费者退出
func (q *BufferedMailQueue) Close() {
	q.closeOnce.Do(func() {
		q.closed.Store(true)
		close(q.ch)
	})
}

// Drain 返回队列通道，用于关闭阶段尽可能消费剩余任务
func (q *BufferedMailQueue) Drain() <-chan MailTask {
	return q.ch
}

// GomailSender 基于 gomail 的 SMTP 发送器
type GomailSender struct {
	dialer   *gomail.Dialer
	from     string
	fromName string
}

// NewGomailSender 根据配置创建 gomail 发送器
func NewGomailSender() *GomailSender {
	dialer := gomail.NewDialer(
		config.MailHost(),
		config.MailPort(),
		config.MailUsername(),
		config.MailPassword(),
	)
	dialer.Timeout = time.Duration(config.MailTimeout()) * time.Second
	dialer.SSL = config.MailUseTLS()
	dialer.TLSConfig = &tls.Config{ServerName: config.MailHost()}

	return &GomailSender{
		dialer:   dialer,
		from:     config.MailFrom(),
		fromName: config.MailFromName(),
	}
}

// Send 通过 SMTP 立即发送单个邮件任务
func (s *GomailSender) Send(ctx context.Context, task MailTask) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	msg := gomail.NewMessage()
	msg.SetAddressHeader("From", s.from, s.fromName)
	msg.SetHeader("To", task.Message.To...)
	msg.SetHeader("Subject", task.Message.Subject)
	msg.SetBody(string(task.Message.ContentType), task.Message.Body)

	if err := s.dialer.DialAndSend(msg); err != nil {
		return fmt.Errorf("发送邮件失败: %w", err)
	}

	return nil
}

// AsyncMailGateway 异步邮件网关，负责入队、派发 worker 和优雅关闭
type AsyncMailGateway struct {
	sender    MailSender
	queue     MailQueue
	workerNum int
	closed    atomic.Bool
	closeOnce sync.Once
	sequence  atomic.Uint64
	wg        sync.WaitGroup
}

// NewMailClient 创建默认邮件网关实现
func NewMailClient() MailGateway {
	return NewAsyncMailGateway(NewGomailSender(), NewBufferedMailQueue(defaultMailQueueSize), defaultMailWorkerCount)
}

// NewAsyncMailGateway 创建异步邮件网关
func NewAsyncMailGateway(sender MailSender, queue MailQueue, workerNum int) *AsyncMailGateway {
	if workerNum <= 0 {
		workerNum = defaultMailWorkerCount
	}

	g := &AsyncMailGateway{
		sender:    sender,
		queue:     queue,
		workerNum: workerNum,
	}

	for i := 0; i < g.workerNum; i++ {
		g.wg.Add(1)
		go g.worker(i + 1)
	}

	common.SysLog(fmt.Sprintf("mail gateway initialized: host=%s port=%d workers=%d", config.MailHost(), config.MailPort(), g.workerNum))
	return g
}

// Enqueue 校验并异步投递邮件消息，返回任务 ID
func (g *AsyncMailGateway) Enqueue(ctx context.Context, message MailMessage) (string, error) {
	if g.closed.Load() {
		return "", ErrMailGatewayClosed
	}

	message, err := normalizeMailMessage(message)
	if err != nil {
		return "", err
	}

	task := MailTask{
		ID:          g.nextTaskID(),
		Message:     message,
		CreatedAt:   time.Now(),
		MaxAttempts: 1,
	}

	if err := g.queue.Enqueue(ctx, task); err != nil {
		return "", err
	}

	common.SysLog(fmt.Sprintf("mail task enqueued: id=%s recipients=%d", task.ID, len(task.Message.To)))
	return task.ID, nil
}

// Send 直接同步发送邮件消息，不经过队列
func (g *AsyncMailGateway) Send(ctx context.Context, message MailMessage) error {
	if g.closed.Load() {
		return ErrMailGatewayClosed
	}

	message, err := normalizeMailMessage(message)
	if err != nil {
		return err
	}

	task := MailTask{
		ID:          g.nextTaskID(),
		Message:     message,
		CreatedAt:   time.Now(),
		Attempt:     1,
		MaxAttempts: 1,
	}

	if err := g.sender.Send(ctx, task); err != nil {
		return err
	}

	common.SysLog(fmt.Sprintf("mail sent immediately: id=%s recipients=%d", task.ID, len(task.Message.To)))
	return nil
}

// Close 关闭邮件网关并等待所有 worker 退出
func (g *AsyncMailGateway) Close(ctx context.Context) error {
	g.closeOnce.Do(func() {
		g.closed.Store(true)
		g.queue.Close()
	})

	done := make(chan struct{})
	go func() {
		g.wg.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		common.SysLog("mail gateway stopped")
		return nil
	}
}

// worker 持续消费队列中的邮件任务并执行投递
func (g *AsyncMailGateway) worker(index int) {
	defer g.wg.Done()

	for task := range g.queue.Dequeue() {
		task.Attempt++
		if err := g.sender.Send(context.Background(), task); err != nil {
			common.SysError(fmt.Sprintf("mail worker send failed: worker=%d task=%s err=%v", index, task.ID, err))
			continue
		}

		common.SysLog(fmt.Sprintf("mail sent: worker=%d task=%s recipients=%d", index, task.ID, len(task.Message.To)))
	}
}

// nextTaskID 生成单调递增的邮件任务 ID
func (g *AsyncMailGateway) nextTaskID() string {
	seq := g.sequence.Add(1)
	return fmt.Sprintf("mail-%d-%d", time.Now().UnixNano(), seq)
}

// normalizeMailMessage 标准化并校验邮件消息
func normalizeMailMessage(message MailMessage) (MailMessage, error) {
	message.Subject = strings.TrimSpace(message.Subject)
	message.Body = strings.TrimSpace(message.Body)

	to := make([]string, 0, len(message.To))
	for _, item := range message.To {
		addr := strings.TrimSpace(item)
		if addr != "" {
			to = append(to, addr)
		}
	}
	message.To = to

	if message.ContentType == "" {
		message.ContentType = MailContentTypeText
	}

	if len(message.To) == 0 {
		return MailMessage{}, ErrEmptyMailRecipient
	}
	if message.Subject == "" {
		return MailMessage{}, ErrEmptyMailSubject
	}
	if message.Body == "" {
		return MailMessage{}, ErrEmptyMailBody
	}
	if message.ContentType != MailContentTypeText && message.ContentType != MailContentTypeHTML {
		return MailMessage{}, fmt.Errorf("不支持的邮件内容类型: %s", message.ContentType)
	}

	return message, nil
}
