// Package mail 提供多账号邮件发送能力，支持加权轮询与独立配置。
package mail

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrEmptyRecipient     = errors.New("收件人不能为空")
	ErrEmptySubject       = errors.New("邮件主题不能为空")
	ErrEmptyBody          = errors.New("邮件正文不能为空")
	ErrNoAvailableAccount = errors.New("没有可用的邮件账号")
	ErrAllAccountsFailed  = errors.New("所有邮件账号均发送失败")
)

// ContentType 邮件内容类型。
type ContentType string

const (
	ContentTypeText ContentType = "text/plain"
	ContentTypeHTML ContentType = "text/html"
)

// Message 邮件消息体。
type Message struct {
	To          []string
	Subject     string
	Body        string
	ContentType ContentType
}

// Normalize 标准化并校验邮件消息。
func (m *Message) Normalize() error {
	m.Subject = strings.TrimSpace(m.Subject)
	m.Body = strings.TrimSpace(m.Body)

	to := make([]string, 0, len(m.To))
	for _, item := range m.To {
		addr := strings.TrimSpace(item)
		if addr != "" {
			to = append(to, addr)
		}
	}
	m.To = to

	if m.ContentType == "" {
		m.ContentType = ContentTypeText
	}

	if len(m.To) == 0 {
		return ErrEmptyRecipient
	}
	if m.Subject == "" {
		return ErrEmptySubject
	}
	if m.Body == "" {
		return ErrEmptyBody
	}
	if m.ContentType != ContentTypeText && m.ContentType != ContentTypeHTML {
		return fmt.Errorf("不支持的邮件内容类型: %s", m.ContentType)
	}
	return nil
}
