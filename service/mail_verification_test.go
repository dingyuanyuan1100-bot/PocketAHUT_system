package service

import (
	"context"
	"errors"
	"html/template"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/config"
	"github.com/domye/campus/model"
	"github.com/stretchr/testify/require"
)

var serviceTestConfigOnce sync.Once

func ensureServiceTestConfig(t *testing.T) {
	t.Helper()
	serviceTestConfigOnce.Do(func() {
		config.SetForTesting(config.Config{
			App: config.AppConfig{ConfigVersion: "test", GinMode: "test", Port: 3000, LogDir: "./logs", Debug: true},
			Auth: config.AuthConfig{JWTSecret: "unit-test-secret", AdminSecret: "unit-test-admin"},
			Dorm: config.DormConfig{TaskID: "test-task"},
			Database: config.DatabaseConfig{DSN: "test-dsn", SysPasswordEncryptKey: "test-key"},
			Electricity: config.ElectricityConfig{Username: "test-user", Password: "test-pass"},
			Mail: config.MailConfig{Host: "localhost", Port: 465, Username: "tester", Password: "secret", From: "tester@example.com"},
			EmailVerify: config.EmailVerifyConfig{CodeLength: 6, CodeTTL: 600, SendGap: 60},
		})
	})
}

type mockMailGateway struct {
	enqueueFn func(context.Context, client.MailMessage) (string, error)
}

func (m *mockMailGateway) Enqueue(ctx context.Context, msg client.MailMessage) (string, error) {
	if m.enqueueFn != nil {
		return m.enqueueFn(ctx, msg)
	}
	return "task-1", nil
}

func (m *mockMailGateway) Send(context.Context, client.MailMessage) error { return nil }
func (m *mockMailGateway) Close(context.Context) error                    { return nil }

type mockUserEmailRepo struct {
	getUserByIDFn func(context.Context, string) (*model.User, error)
}

func (m *mockUserEmailRepo) GetUserByID(ctx context.Context, userID string) (*model.User, error) {
	return m.getUserByIDFn(ctx, userID)
}

type mockVerificationCodeStore struct {
	setFn    func(context.Context, string, string, time.Duration) error
	getFn    func(context.Context, string) (string, error)
	deleteFn func(context.Context, string) error

	setCalls    []setCall
	deleteCalls []string
}

type setCall struct {
	key   string
	value string
	ttl   time.Duration
}

func (m *mockVerificationCodeStore) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	m.setCalls = append(m.setCalls, setCall{key: key, value: value, ttl: ttl})
	if m.setFn != nil {
		return m.setFn(ctx, key, value, ttl)
	}
	return nil
}

func (m *mockVerificationCodeStore) Get(ctx context.Context, key string) (string, error) {
	if m.getFn != nil {
		return m.getFn(ctx, key)
	}
	return "", nil
}

func (m *mockVerificationCodeStore) Delete(ctx context.Context, key string) error {
	m.deleteCalls = append(m.deleteCalls, key)
	if m.deleteFn != nil {
		return m.deleteFn(ctx, key)
	}
	return nil
}

func newVerificationMailServiceForTest(t *testing.T, store *mockVerificationCodeStore, gateway *mockMailGateway) *VerificationMailService {
	t.Helper()
	ensureServiceTestConfig(t)

	tmpl := template.Must(template.New("mail").Parse("code={{.Code}};user={{.Username}};email={{.Email}};expires={{.ExpiresIn}}"))
	return &VerificationMailService{
		mailGateway: gateway,
		userRepo: &mockUserEmailRepo{getUserByIDFn: func(context.Context, string) (*model.User, error) {
			return &model.User{Username: "tester", Email: "tester@example.com"}, nil
		}},
		codeStore:  store,
		tmpl:       tmpl,
		subject:    "test subject",
		codeTTL:    5 * time.Minute,
		sendGap:    0,
		codeLength: 6,
	}
}

func TestNormalizeVerificationEmail(t *testing.T) {
	require.Equal(t, "user@example.com", normalizeVerificationEmail("  User@Example.com  "))
}

func TestVerificationCodeKeys(t *testing.T) {
	require.Equal(t, "verify:email:42", verificationCodeCacheKey("42"))
	require.Equal(t, "verify:email:raw:user@example.com", verificationCodeEmailCacheKey("user@example.com"))
	require.Equal(t, "verify:email:limit:42", verificationCodeRateLimitKey("42"))
	require.Equal(t, "verify:email:raw:limit:user@example.com", verificationCodeEmailRateLimitKey("user@example.com"))
}

func TestGenerateNumericVerificationCode(t *testing.T) {
	ensureServiceTestConfig(t)

	code := generateNumericVerificationCode(8)
	require.Len(t, code, 8)
	require.Regexp(t, `^[0-9]+$`, code)

	defaultCode := generateNumericVerificationCode(0)
	require.Len(t, defaultCode, config.EmailVerifyCodeLength())
	require.Regexp(t, `^[0-9]+$`, defaultCode)
}

func TestSendVerificationCodeToEmailRequiresEmail(t *testing.T) {
	svc := newVerificationMailServiceForTest(t, &mockVerificationCodeStore{}, &mockMailGateway{})
	err := svc.SendVerificationCodeToEmail(context.Background(), "   ")
	require.ErrorIs(t, err, ErrVerificationEmailRequired)
}

func TestSendVerificationCodeToEmailStoresCodeAndEnqueuesMail(t *testing.T) {
	store := &mockVerificationCodeStore{}
	var queued client.MailMessage
	gateway := &mockMailGateway{enqueueFn: func(_ context.Context, msg client.MailMessage) (string, error) {
		queued = msg
		return "task-1", nil
	}}
	svc := newVerificationMailServiceForTest(t, store, gateway)

	err := svc.SendVerificationCodeToEmail(context.Background(), " User@Example.com ")
	require.NoError(t, err)
	require.Len(t, store.setCalls, 1)
	require.Equal(t, verificationCodeEmailCacheKey("user@example.com"), store.setCalls[0].key)
	require.Len(t, store.setCalls[0].value, 6)
	require.Equal(t, 5*time.Minute, store.setCalls[0].ttl)
	require.Equal(t, []string{"user@example.com"}, queued.To)
	require.Equal(t, "test subject", queued.Subject)
	require.Equal(t, client.MailContentTypeHTML, queued.ContentType)
	require.True(t, strings.Contains(queued.Body, "email=user@example.com"))
	require.True(t, strings.Contains(queued.Body, "expires=5"))
}

func TestSendVerificationCodeToEmailDeletesCodeWhenEnqueueFails(t *testing.T) {
	store := &mockVerificationCodeStore{}
	gateway := &mockMailGateway{enqueueFn: func(context.Context, client.MailMessage) (string, error) {
		return "", errors.New("queue failed")
	}}
	svc := newVerificationMailServiceForTest(t, store, gateway)

	err := svc.SendVerificationCodeToEmail(context.Background(), "user@example.com")
	require.Error(t, err)
	require.ErrorContains(t, err, "提交验证码邮件发送任务失败")
	require.Equal(t, []string{verificationCodeEmailCacheKey("user@example.com")}, store.deleteCalls)
}

func TestVerifyCodeRejectsBlankCode(t *testing.T) {
	store := &mockVerificationCodeStore{getFn: func(context.Context, string) (string, error) {
		return "123456", nil
	}}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})

	err := svc.VerifyCode(context.Background(), "42", "   ")
	require.ErrorIs(t, err, ErrVerificationCodeInvalid)
}

func TestVerifyCodeRejectsMismatchedCode(t *testing.T) {
	store := &mockVerificationCodeStore{getFn: func(context.Context, string) (string, error) {
		return "123456", nil
	}}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})

	err := svc.VerifyCode(context.Background(), "42", "654321")
	require.ErrorIs(t, err, ErrVerificationCodeInvalid)
}

func TestVerifyCodeDeletesCodeAfterSuccess(t *testing.T) {
	store := &mockVerificationCodeStore{getFn: func(context.Context, string) (string, error) {
		return "123456", nil
	}}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})

	err := svc.VerifyCode(context.Background(), "42", "123456")
	require.NoError(t, err)
	require.Equal(t, []string{verificationCodeCacheKey("42")}, store.deleteCalls)
}

func TestUserSendVerificationCodeRequiresBoundEmail(t *testing.T) {
	store := &mockVerificationCodeStore{}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})
	svc.userRepo = &mockUserEmailRepo{getUserByIDFn: func(context.Context, string) (*model.User, error) {
		return &model.User{Username: "tester", Email: "   "}, nil
	}}

	err := svc.SendVerificationCode(context.Background(), "42")
	require.ErrorIs(t, err, ErrUserEmailNotBound)
}
