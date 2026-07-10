package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/mail"
	storageRedis "github.com/domye/campus/storage/redis"
	userDB "github.com/domye/campus/storage/database/user"
)

const (
	defaultVerificationSubject = "口袋安工大 验证码"
	verificationTemplatePath   = "templates/mail/verification_code.html"
)

var (
	ErrUserEmailNotBound         = errors.New("用户未绑定邮箱")
	ErrVerificationEmailRequired = errors.New("邮箱不能为空")
	ErrVerificationCodeInvalid   = errors.New("验证码错误")
	ErrVerificationCodeExpired   = errors.New("验证码已过期")
	ErrVerificationCodeRateLimit = errors.New("验证码发送过于频繁，请稍后再试")
	ErrVerificationStoreDisabled = errors.New("验证码存储未启用")
)

type UserEmailRepository interface {
	GetUserByID(context.Context, string) (*userDB.User, error)
}

type VerificationCodeStore interface {
	Set(context.Context, string, string, time.Duration) error
	Get(context.Context, string) (string, error)
	Delete(context.Context, string) error
}

type VerificationMailService struct {
	mailGateway client.MailGateway
	userRepo    UserEmailRepository
	codeStore   VerificationCodeStore
	tmpl        *htmltemplate.Template
	subject     string
	codeTTL     time.Duration
	sendGap     time.Duration
	codeLength  int
}

// VerificationCodeTemplate 嵌入的邮件验证码模板 HTML。
// 由 main.go 通过 go:embed 注入。
var VerificationCodeTemplate []byte

type verificationTemplateData struct {
	Code      string
	Username  string
	Email     string
	ExpiresIn int
	Year      int
}

type modelUserEmailRepository struct{}

func (modelUserEmailRepository) GetUserByID(ctx context.Context, userID string) (*userDB.User, error) {
	return userDB.GetUserByID(ctx, userID)
}

type redisVerificationCodeStore struct{}

func (redisVerificationCodeStore) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if !storageRedis.RedisEnabled {
		return ErrVerificationStoreDisabled
	}
	return storageRedis.Set(ctx, key, value, ttl)
}

func (redisVerificationCodeStore) Get(ctx context.Context, key string) (string, error) {
	if !storageRedis.RedisEnabled {
		return "", ErrVerificationStoreDisabled
	}
	value, err := storageRedis.Get(ctx, key)
	if storageRedis.IsNil(err) {
		return "", ErrVerificationCodeExpired
	}
	return value, err
}

func (redisVerificationCodeStore) Delete(ctx context.Context, key string) error {
	if !storageRedis.RedisEnabled {
		return ErrVerificationStoreDisabled
	}
	return storageRedis.Del(ctx, key)
}

func NewVerificationMailService(mailGateway client.MailGateway) (*VerificationMailService, error) {
	if mailGateway == nil {
		return nil, fmt.Errorf("mail gateway 未初始化")
	}

	tmplBytes := VerificationCodeTemplate
	if tmplBytes == nil {
		// 后备：从文件读取（非 embed 场景，如本地开发直接 go run）
		var err error
		tmplBytes, err = os.ReadFile(verificationTemplatePath)
		if err != nil {
			return nil, fmt.Errorf("读取验证码邮件模板失败: %w", err)
		}
	}

	tmpl, err := htmltemplate.New("verification_code_email").Parse(string(tmplBytes))
	if err != nil {
		return nil, fmt.Errorf("解析验证码邮件模板失败: %w", err)
	}

	return &VerificationMailService{
		mailGateway: mailGateway,
		userRepo:    modelUserEmailRepository{},
		codeStore:   redisVerificationCodeStore{},
		tmpl:        tmpl,
		subject:     defaultVerificationSubject,
		codeTTL:     config.EmailVerifyCodeTTL(),
		sendGap:     config.EmailVerifySendGap(),
		codeLength:  config.EmailVerifyCodeLength(),
	}, nil
}

func (s *VerificationMailService) SendVerificationCode(ctx context.Context, userID string) error {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("查询用户失败: %w", err)
	}

	userEmail := ""
	if user.Email != nil {
		userEmail = strings.TrimSpace(*user.Email)
	}
	if userEmail == "" {
		return ErrUserEmailNotBound
	}

	return s.sendVerificationCode(ctx, verificationCodeCacheKey(userID), verificationCodeRateLimitKey(userID), userEmail, strings.TrimSpace(user.Username))
}

func (s *VerificationMailService) SendVerificationCodeToEmail(ctx context.Context, email string) error {
	normalizedEmail := normalizeVerificationEmail(email)
	if normalizedEmail == "" {
		return ErrVerificationEmailRequired
	}

	return s.sendVerificationCode(ctx, verificationCodeEmailCacheKey(normalizedEmail), verificationCodeEmailRateLimitKey(normalizedEmail), normalizedEmail, "")
}

func (s *VerificationMailService) sendVerificationCode(ctx context.Context, codeKey, rateLimitKey, email, username string) error {
	if err := s.acquireSendPermission(ctx, rateLimitKey); err != nil {
		return err
	}

	code := generateNumericVerificationCode(s.codeLength)
	if err := s.codeStore.Set(ctx, codeKey, code, s.codeTTL); err != nil {
		s.releaseSendPermission(ctx, rateLimitKey)
		return fmt.Errorf("保存验证码失败: %w", err)
	}

	body, err := s.renderVerificationTemplate(verificationTemplateData{
		Code:      code,
		Username:  username,
		Email:     email,
		ExpiresIn: int(s.codeTTL / time.Minute),
		Year:      time.Now().Year(),
	})
	if err != nil {
		return fmt.Errorf("渲染验证码邮件模板失败: %w", err)
	}

	_, err = s.mailGateway.Enqueue(ctx, client.MailMessage{
		To:          []string{email},
		Subject:     s.subject,
		Body:        body,
		ContentType: mail.ContentTypeHTML,
	})
	if err != nil {
		_ = s.codeStore.Delete(ctx, codeKey)
		s.releaseSendPermission(ctx, rateLimitKey)
		return fmt.Errorf("提交验证码邮件发送任务失败: %w", err)
	}

	common.SysLog(fmt.Sprintf("verification email queued: email=%s", email))
	return nil
}

func verifyEmailCode(ctx context.Context, email, code string) error {
	normalizedEmail := normalizeVerificationEmail(email)
	if normalizedEmail == "" {
		return ErrVerificationEmailRequired
	}

	if strings.TrimSpace(code) == "" {
		return ErrVerificationCodeInvalid
	}

	storedCode, err := redisVerificationCodeStore{}.Get(ctx, verificationCodeEmailCacheKey(normalizedEmail))
	if err != nil {
		return err
	}

	if storedCode != strings.TrimSpace(code) {
		return ErrVerificationCodeInvalid
	}

	if err := (redisVerificationCodeStore{}).
		Delete(ctx, verificationCodeEmailCacheKey(normalizedEmail)); err != nil {
		common.SysError("删除已使用邮箱验证码失败: " + err.Error())
	}

	return nil
}

func (s *VerificationMailService) acquireSendPermission(ctx context.Context, userID string) error {
	if s.sendGap <= 0 {
		return nil
	}

	if !storageRedis.RedisEnabled || storageRedis.RDB == nil {
		return ErrVerificationStoreDisabled
	}

	ok, err := storageRedis.RDB.SetNX(ctx, userID, "1", s.sendGap).Result()
	if err != nil {
		return fmt.Errorf("校验验证码发送频率失败: %w", err)
	}
	if !ok {
		return ErrVerificationCodeRateLimit
	}

	return nil
}

func (s *VerificationMailService) releaseSendPermission(ctx context.Context, rateLimitKey string) {
	if !storageRedis.RedisEnabled || storageRedis.RDB == nil {
		return
	}

	if err := storageRedis.Del(ctx, rateLimitKey); err != nil {
		common.SysError("释放验证码发送频率限制失败: " + err.Error())
	}
}

func (s *VerificationMailService) VerifyCode(ctx context.Context, userID, code string) error {
	storedCode, err := s.codeStore.Get(ctx, verificationCodeCacheKey(userID))
	if err != nil {
		return err
	}

	if strings.TrimSpace(code) == "" || storedCode != strings.TrimSpace(code) {
		return ErrVerificationCodeInvalid
	}

	if err := s.codeStore.Delete(ctx, verificationCodeCacheKey(userID)); err != nil {
		common.SysError("删除已使用验证码失败: " + err.Error())
	}

	return nil
}

func (s *VerificationMailService) renderVerificationTemplate(data verificationTemplateData) (string, error) {
	var buf bytes.Buffer
	if err := s.tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func verificationCodeCacheKey(userID string) string {
	return "verify:email:" + userID
}

func verificationCodeEmailCacheKey(email string) string {
	return "verify:email:raw:" + email
}

func verificationCodeRateLimitKey(userID string) string {
	return "verify:email:limit:" + userID
}

func verificationCodeEmailRateLimitKey(email string) string {
	return "verify:email:raw:limit:" + email
}

func normalizeVerificationEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func generateNumericVerificationCode(length int) string {
	if length <= 0 {
		length = config.EmailVerifyCodeLength()
	}

	var builder strings.Builder
	builder.Grow(length)
	for i := 0; i < length; i++ {
		builder.WriteString(strconv.Itoa(int(common.GetRandomString(1)[0]) % 10))
	}

	code := builder.String()
	if len(code) < length {
		return code + strings.Repeat("0", length-len(code))
	}
	return code[:length]
}
