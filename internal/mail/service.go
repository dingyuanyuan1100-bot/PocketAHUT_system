package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"os"
	"strings"
	"time"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/mail"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/storage/database/user"
	kvCache "github.com/domye/campus/storage/redis/kv"
)

const (
	defaultVerificationSubject = "口袋安工大 验证码"
	verificationTemplatePath   = "templates/mail/verification_code.html"
)

// 邮件验证码 Redis key 前缀（集中定义，避免散落）。
const (
	verifyEmailKeyPrefix      = "verify:email:"
	verifyEmailRawKeyPrefix   = verifyEmailKeyPrefix + "raw:"
	verifyEmailLimitKeyPrefix = verifyEmailKeyPrefix + "limit:"
)

var (
	ErrUserEmailNotBound         = errors.New("用户未绑定邮箱")
	ErrVerificationEmailRequired = errors.New("邮箱不能为空")
	ErrVerificationCodeInvalid   = errors.New("验证码错误")
	ErrVerificationCodeExpired   = errors.New("验证码已过期")
	ErrVerificationCodeRateLimit = errors.New("验证码发送过于频繁，请稍后再试")
	ErrVerificationStoreDisabled = errors.New("验证码存储未启用")
)

// UserEmailRepository 用户邮箱查询接口，用于按用户 ID 获取邮箱地址
type UserEmailRepository interface {
	GetUserByID(context.Context, string) (*user.User, error)
}

// VerificationCodeStore 验证码存储接口
type VerificationCodeStore interface {
	Set(context.Context, string, string, time.Duration) error
	Get(context.Context, string) (string, error)
	Delete(context.Context, string) error
}

// Service 邮箱验证码服务
type Service struct {
	cfg         *config.Config
	mailGateway client.MailGateway
	userRepo    UserEmailRepository
	codeStore   VerificationCodeStore
	kvRepo      *kvCache.KvRepo
	tmpl        *htmltemplate.Template
	subject     string
	codeTTL     time.Duration
	sendGap     time.Duration
	codeLength  int
}

type templateData struct {
	Code      string
	Username  string
	Email     string
	ExpiresIn int
	Year      int
}

type modelUserEmailRepository struct {
	repo user.UserRepo
}

func (r modelUserEmailRepository) GetUserByID(ctx context.Context, userID string) (*user.User, error) {
	return r.repo.GetUserByID(ctx, userID)
}

type redisVerificationCodeStore struct {
	repo *kvCache.KvRepo
}

func (s redisVerificationCodeStore) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return s.repo.Set(ctx, key, value, ttl)
}

func (s redisVerificationCodeStore) Get(ctx context.Context, key string) (string, error) {
	value, err := s.repo.Get(ctx, key)
	if s.repo.IsNil(err) {
		return "", ErrVerificationCodeExpired
	}
	return value, err
}

func (s redisVerificationCodeStore) Delete(ctx context.Context, key string) error {
	return s.repo.Del(ctx, key)
}

// NewService 创建邮箱验证码服务
func NewService(cfg *config.Config, mailGateway client.MailGateway, verificationCodeTemplate []byte, kvRepo *kvCache.KvRepo, userRepo user.UserRepo) (*Service, error) {
	if mailGateway == nil {
		return nil, fmt.Errorf("mail gateway 未初始化")
	}

	tmplBytes := verificationCodeTemplate
	if tmplBytes == nil {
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

	return &Service{
		cfg:         cfg,
		mailGateway: mailGateway,
		userRepo:    modelUserEmailRepository{repo: userRepo},
		codeStore:   redisVerificationCodeStore{repo: kvRepo},
		kvRepo:      kvRepo,
		tmpl:        tmpl,
		subject:     defaultVerificationSubject,
		codeTTL:     time.Duration(cfg.EmailVerify.CodeTTL) * time.Second,
		sendGap:     time.Duration(cfg.EmailVerify.SendGap) * time.Second,
		codeLength:  cfg.EmailVerify.CodeLength,
	}, nil
}

// SendVerificationCode 向当前用户已绑定邮箱发送验证码
func (s *Service) SendVerificationCode(ctx context.Context, userID string) error {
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

// SendVerificationCodeToEmail 向指定邮箱发送验证码（用于注册/忘记密码等未登录场景）
func (s *Service) SendVerificationCodeToEmail(ctx context.Context, email string) error {
	normalizedEmail := normalizeVerificationEmail(email)
	if normalizedEmail == "" {
		return ErrVerificationEmailRequired
	}

	return s.sendVerificationCode(ctx, verificationCodeEmailCacheKey(normalizedEmail), verificationCodeEmailRateLimitKey(normalizedEmail), normalizedEmail, "")
}

func (s *Service) sendVerificationCode(ctx context.Context, codeKey, rateLimitKey, email, username string) error {
	if err := s.acquireSendPermission(ctx, rateLimitKey); err != nil {
		return err
	}

	code, err := generateNumericVerificationCode(s.codeLength)
	if err != nil {
		s.releaseSendPermission(ctx, rateLimitKey)
		return err
	}
	if err := s.codeStore.Set(ctx, codeKey, code, s.codeTTL); err != nil {
		s.releaseSendPermission(ctx, rateLimitKey)
		return fmt.Errorf("保存验证码失败: %w", err)
	}

	body, err := s.renderVerificationTemplate(templateData{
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
		if delErr := s.codeStore.Delete(ctx, codeKey); delErr != nil {
			logger.SysError("发送失败清除验证码失败: " + delErr.Error())
		}
		s.releaseSendPermission(ctx, rateLimitKey)
		return fmt.Errorf("提交验证码邮件发送任务失败: %w", err)
	}

	logger.SysLog(fmt.Sprintf("verification email queued: email=%s", email))
	return nil
}

// VerifyCode 验证用户验证码（按 userID）
func (s *Service) VerifyCode(ctx context.Context, userID, code string) error {
	return s.verifyAndDeleteCode(ctx, verificationCodeCacheKey(userID), code)
}

// VerifyEmailCode 验证邮箱验证码（按 email，用于注册/忘记密码等场景）
func (s *Service) VerifyEmailCode(ctx context.Context, email, code string) error {
	normalizedEmail := normalizeVerificationEmail(email)
	if normalizedEmail == "" {
		return ErrVerificationEmailRequired
	}
	return s.verifyAndDeleteCode(ctx, verificationCodeEmailCacheKey(normalizedEmail), code)
}

// verifyAndDeleteCode 校验验证码并立即删除（防重放）。
// 校验通过但删除失败时仅记录日志，不阻断业务（验证码可能被重放一次）。
func (s *Service) verifyAndDeleteCode(ctx context.Context, cacheKey, code string) error {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return ErrVerificationCodeInvalid
	}

	storedCode, err := s.codeStore.Get(ctx, cacheKey)
	if err != nil {
		return err
	}
	if storedCode != trimmed {
		return ErrVerificationCodeInvalid
	}

	if err := s.codeStore.Delete(ctx, cacheKey); err != nil {
		logger.SysError("删除已使用验证码失败: " + err.Error())
	}
	return nil
}

func (s *Service) acquireSendPermission(ctx context.Context, userID string) error {
	if s.sendGap <= 0 {
		return nil
	}

	ok, err := s.kvRepo.SetNX(ctx, userID, "1", s.sendGap)
	if err != nil {
		return fmt.Errorf("校验验证码发送频率失败: %w", err)
	}
	if !ok {
		return ErrVerificationCodeRateLimit
	}

	return nil
}

func (s *Service) releaseSendPermission(ctx context.Context, rateLimitKey string) {
	if err := s.kvRepo.Del(ctx, rateLimitKey); err != nil {
		logger.SysError("释放验证码发送频率限制失败: " + err.Error())
	}
}

func (s *Service) renderVerificationTemplate(data templateData) (string, error) {
	var buf bytes.Buffer
	if err := s.tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func verificationCodeCacheKey(userID string) string {
	return verifyEmailKeyPrefix + userID
}

func verificationCodeEmailCacheKey(email string) string {
	return verifyEmailRawKeyPrefix + email
}

func verificationCodeRateLimitKey(userID string) string {
	return verifyEmailLimitKeyPrefix + userID
}

func verificationCodeEmailRateLimitKey(email string) string {
	return verifyEmailRawKeyPrefix + "limit:" + email
}

func normalizeVerificationEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// generateNumericVerificationCode 生成 length 位数字验证码（加密安全随机源，均匀分布）。
// 使用 rejection sampling 消除取模偏差：生成 [0, 10^length) 范围内的均匀随机数。
func generateNumericVerificationCode(length int) (string, error) {
	if length <= 0 {
		length = 6
	}

	max := int64(1)
	for range length {
		max *= 10
	}

	// rejection sampling: 生成 uint32，拒绝 >= max 的值
	for {
		var buf [4]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return "", fmt.Errorf("生成验证码失败: %w", err)
		}
		val := int64(buf[0])<<24 | int64(buf[1])<<16 | int64(buf[2])<<8 | int64(buf[3])
		val = val & 0x7FFFFFFF // 确保非负
		if val < max {
			return fmt.Sprintf("%0*d", length, val), nil
		}
	}
}
