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
	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	storageRedis "github.com/domye/campus/storage/redis"
	"github.com/domye/campus/mail"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

var serviceTestConfigOnce sync.Once

// ensureServiceTestConfig 初始化测试所需的最小配置，避免每个用例重复装配。
func ensureServiceTestConfig(t *testing.T) {
	t.Helper()
	serviceTestConfigOnce.Do(func() {
		config.SetForTesting(config.Config{
			App:         config.AppConfig{ConfigVersion: "test", GinMode: "test", Port: 3000, LogDir: "./logs", Debug: true},
			Auth:        config.AuthConfig{JWTSecret: "unit-test-secret", AdminSecret: "unit-test-admin"},
			Dorm:        config.DormConfig{TaskID: "test-task"},
			Database:    config.DatabaseConfig{DSN: "test-dsn", SysPasswordEncryptKey: "test-key"},
			Electricity: config.ElectricityConfig{Username: "test-user", Password: "test-pass"},
			Mail:        config.MailConfig{Host: "localhost", Port: 465, Username: "tester", Password: "secret", From: "tester@example.com"},
			EmailVerify: config.EmailVerifyConfig{CodeLength: 6, CodeTTL: 600, SendGap: 60},
		})
	})
}

// mockMailGateway 模拟邮件网关，用于捕获入队请求和注入失败场景。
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

// mockUserEmailRepo 模拟用户仓储，便于按测试场景返回不同邮箱信息。
type mockUserEmailRepo struct {
	getUserByIDFn func(context.Context, string) (*userDB.User, error)
}

func (m *mockUserEmailRepo) GetUserByID(ctx context.Context, userID string) (*userDB.User, error) {
	return m.getUserByIDFn(ctx, userID)
}

// mockVerificationCodeStore 模拟验证码存储，并记录写入与删除行为用于断言。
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

// newVerificationMailServiceForTest 构造测试服务实例，集中复用默认模板与依赖。
func newVerificationMailServiceForTest(t *testing.T, store *mockVerificationCodeStore, gateway *mockMailGateway) *VerificationMailService {
	t.Helper()
	ensureServiceTestConfig(t)

	tmpl := template.Must(template.New("mail").Parse("code={{.Code}};user={{.Username}};email={{.Email}};expires={{.ExpiresIn}}"))
	return &VerificationMailService{
		mailGateway: gateway,
		userRepo: &mockUserEmailRepo{getUserByIDFn: func(context.Context, string) (*userDB.User, error) {
			return &userDB.User{Username: "tester", Email: common.StringPtr("tester@example.com")}, nil
		}},
		codeStore:  store,
		tmpl:       tmpl,
		subject:    "test subject",
		codeTTL:    5 * time.Minute,
		sendGap:    0,
		codeLength: 6,
	}
}

func disableRedisForVerificationTest(t *testing.T) {
	t.Helper()
	oldEnabled := storageRedis.RedisEnabled
	oldRDB := storageRedis.RDB
	storageRedis.RedisEnabled = false
	storageRedis.RDB = nil
	t.Cleanup(func() {
		storageRedis.RedisEnabled = oldEnabled
		storageRedis.RDB = oldRDB
	})
}

func TestNewVerificationMailServiceRequiresGateway(t *testing.T) {
	ensureServiceTestConfig(t)

	svc, err := NewVerificationMailService(nil)

	require.Nil(t, svc)
	require.Error(t, err)
}

func TestNewVerificationMailServiceParsesEmbeddedTemplate(t *testing.T) {
	ensureServiceTestConfig(t)
	oldTemplate := VerificationCodeTemplate
	VerificationCodeTemplate = []byte("code={{.Code}};email={{.Email}}")
	t.Cleanup(func() {
		VerificationCodeTemplate = oldTemplate
	})

	svc, err := NewVerificationMailService(&mockMailGateway{})
	require.NoError(t, err)

	body, err := svc.renderVerificationTemplate(verificationTemplateData{
		Code:  "123456",
		Email: "tester@example.com",
	})
	require.NoError(t, err)
	require.Equal(t, "code=123456;email=tester@example.com", body)
}

func TestNewVerificationMailServiceRejectsInvalidEmbeddedTemplate(t *testing.T) {
	ensureServiceTestConfig(t)
	oldTemplate := VerificationCodeTemplate
	VerificationCodeTemplate = []byte("{{")
	t.Cleanup(func() {
		VerificationCodeTemplate = oldTemplate
	})

	svc, err := NewVerificationMailService(&mockMailGateway{})

	require.Nil(t, svc)
	require.Error(t, err)
}

// TestNormalizeVerificationEmail 验证邮箱会被去除首尾空白并统一转成小写。
func TestNormalizeVerificationEmail(t *testing.T) {
	require.Equal(t, "user@example.com", normalizeVerificationEmail("  User@Example.com  "))
}

// TestVerificationCodeKeys 验证验证码相关缓存键的格式符合预期。
func TestVerificationCodeKeys(t *testing.T) {
	require.Equal(t, "verify:email:42", verificationCodeCacheKey("42"))
	require.Equal(t, "verify:email:raw:user@example.com", verificationCodeEmailCacheKey("user@example.com"))
	require.Equal(t, "verify:email:limit:42", verificationCodeRateLimitKey("42"))
	require.Equal(t, "verify:email:raw:limit:user@example.com", verificationCodeEmailRateLimitKey("user@example.com"))
}

// TestGenerateNumericVerificationCode 验证生成的验证码长度正确且仅包含数字。
func TestGenerateNumericVerificationCode(t *testing.T) {
	ensureServiceTestConfig(t)

	code := generateNumericVerificationCode(8)
	require.Len(t, code, 8)
	require.Regexp(t, `^[0-9]+$`, code)

	defaultCode := generateNumericVerificationCode(0)
	require.Len(t, defaultCode, config.EmailVerifyCodeLength())
	require.Regexp(t, `^[0-9]+$`, defaultCode)
}

// TestSendVerificationCodeToEmailRequiresEmail 验证空邮箱参数会被直接拒绝。
func TestSendVerificationCodeToEmailRequiresEmail(t *testing.T) {
	svc := newVerificationMailServiceForTest(t, &mockVerificationCodeStore{}, &mockMailGateway{})
	err := svc.SendVerificationCodeToEmail(context.Background(), "   ")
	require.ErrorIs(t, err, ErrVerificationEmailRequired)
}

func TestAcquireSendPermissionSkipsWhenSendGapDisabled(t *testing.T) {
	disableRedisForVerificationTest(t)
	svc := newVerificationMailServiceForTest(t, &mockVerificationCodeStore{}, &mockMailGateway{})
	svc.sendGap = 0

	err := svc.acquireSendPermission(context.Background(), verificationCodeRateLimitKey("42"))

	require.NoError(t, err)
}

func TestAcquireSendPermissionRequiresRedisWhenSendGapEnabled(t *testing.T) {
	disableRedisForVerificationTest(t)
	svc := newVerificationMailServiceForTest(t, &mockVerificationCodeStore{}, &mockMailGateway{})
	svc.sendGap = time.Minute

	err := svc.acquireSendPermission(context.Background(), verificationCodeRateLimitKey("42"))

	require.ErrorIs(t, err, ErrVerificationStoreDisabled)
}

func TestReleaseSendPermissionIgnoresDisabledRedis(t *testing.T) {
	disableRedisForVerificationTest(t)
	svc := newVerificationMailServiceForTest(t, &mockVerificationCodeStore{}, &mockMailGateway{})

	require.NotPanics(t, func() {
		svc.releaseSendPermission(context.Background(), verificationCodeRateLimitKey("42"))
	})
}

// TestSendVerificationCodeToEmailStoresCodeAndEnqueuesMail 验证成功发送时会缓存验证码并创建邮件任务。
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
	require.Equal(t, mail.ContentTypeHTML, queued.ContentType)
	require.True(t, strings.Contains(queued.Body, "email=user@example.com"))
	require.True(t, strings.Contains(queued.Body, "expires=5"))
}

// TestSendVerificationCodeToEmailDeletesCodeWhenEnqueueFails 验证邮件入队失败后会回滚已保存的验证码。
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

// TestVerifyCodeRejectsBlankCode 验证空白验证码输入会被判定为无效。
func TestVerifyCodeRejectsBlankCode(t *testing.T) {
	store := &mockVerificationCodeStore{getFn: func(context.Context, string) (string, error) {
		return "123456", nil
	}}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})

	err := svc.VerifyCode(context.Background(), "42", "   ")
	require.ErrorIs(t, err, ErrVerificationCodeInvalid)
}

// TestVerifyCodeRejectsMismatchedCode 验证输入验证码与缓存不一致时会返回无效错误。
func TestVerifyCodeRejectsMismatchedCode(t *testing.T) {
	store := &mockVerificationCodeStore{getFn: func(context.Context, string) (string, error) {
		return "123456", nil
	}}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})

	err := svc.VerifyCode(context.Background(), "42", "654321")
	require.ErrorIs(t, err, ErrVerificationCodeInvalid)
}

func TestVerifyCodeReturnsStoreReadError(t *testing.T) {
	storeErr := errors.New("store unavailable")
	store := &mockVerificationCodeStore{getFn: func(context.Context, string) (string, error) {
		return "", storeErr
	}}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})

	err := svc.VerifyCode(context.Background(), "42", "123456")

	require.ErrorIs(t, err, storeErr)
	require.Empty(t, store.deleteCalls)
}

// TestVerifyCodeDeletesCodeAfterSuccess 验证验证码校验成功后会删除缓存，防止重复使用。
func TestVerifyCodeDeletesCodeAfterSuccess(t *testing.T) {
	store := &mockVerificationCodeStore{getFn: func(context.Context, string) (string, error) {
		return "123456", nil
	}}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})

	err := svc.VerifyCode(context.Background(), "42", "123456")
	require.NoError(t, err)
	require.Equal(t, []string{verificationCodeCacheKey("42")}, store.deleteCalls)
}

func TestVerifyCodeIgnoresDeleteFailureAfterSuccess(t *testing.T) {
	store := &mockVerificationCodeStore{
		getFn: func(context.Context, string) (string, error) {
			return "123456", nil
		},
		deleteFn: func(context.Context, string) error {
			return errors.New("delete failed")
		},
	}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})

	err := svc.VerifyCode(context.Background(), "42", "123456")

	require.NoError(t, err)
	require.Equal(t, []string{verificationCodeCacheKey("42")}, store.deleteCalls)
}

// TestUserSendVerificationCodeRequiresBoundEmail 验证按用户发送验证码前必须已绑定有效邮箱。
func TestUserSendVerificationCodeRequiresBoundEmail(t *testing.T) {
	store := &mockVerificationCodeStore{}
	svc := newVerificationMailServiceForTest(t, store, &mockMailGateway{})
	svc.userRepo = &mockUserEmailRepo{getUserByIDFn: func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{Username: "tester", Email: common.StringPtr("    ")}, nil
	}}

	err := svc.SendVerificationCode(context.Background(), "42")
	require.ErrorIs(t, err, ErrUserEmailNotBound)
}
