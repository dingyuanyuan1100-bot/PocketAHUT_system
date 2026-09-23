package interfaces

import (
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/internal/credential"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared/oplog"
	userApp "github.com/domye/campus/internal/user/application"
	"github.com/domye/campus/middleware"
	pkgmail "github.com/domye/campus/pkg/mail"
	"github.com/domye/campus/pkg/password"
	
	userDB "github.com/domye/campus/storage/database/user"
	storageRedis "github.com/domye/campus/storage/redis"
	mailStorage "github.com/domye/campus/storage/redis/mail"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubExtUserRepo 最小 DB 仓库替身。
type stubExtUserRepo struct{}
func (r *stubExtUserRepo) GetSysUserByUserID(_ context.Context, _, _ string) (*credential.BindingInfo, error) { return nil, nil }
func (r *stubExtUserRepo) GetSysUserByUsername(_ context.Context, _, _ string) (*credential.BindingInfo, error) { return nil, nil }
func (r *stubExtUserRepo) ListSysUsersByUserID(_ context.Context, _ string) ([]credential.BindingInfo, error) { return nil, nil }
func (r *stubExtUserRepo) UpsertSysUser(_ context.Context, _, _, _, _ string) error { return nil }
func (r *stubExtUserRepo) DeleteSysUser(_ context.Context, _, _ string) error { return nil }
func (r *stubExtUserRepo) UpdateVpnEnabled(_ context.Context, _, _ string, _ *bool) error { return nil }

// TestMain 初始化配置：RegisterRoutes 构造 Auth/限流中间件时依赖 config.GetConfig()。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{})
	m.Run()
}

// ---------- 测试替身 ----------

// stubRecorder 记录登录/操作日志的 Recorder 替身（串行使用，无锁）。
type stubRecorder struct{}

func (r *stubRecorder) RecordLogin(*oplog.LoginParams) {}
func (r *stubRecorder) RecordOp(*oplog.OpParams)       {}

var _ oplog.Recorder = (*stubRecorder)(nil)

// stubUserRepo 可编程行为的用户仓储替身；未设置的钩子返回零值，不触碰真实 DB。
type stubUserRepo struct {
	onCreateUser        func(ctx context.Context, user *userDB.User) error
	onGetUserByUsername func(ctx context.Context, username string) (*userDB.User, error)
	onGetUserByID       func(ctx context.Context, id string) (*userDB.User, error)
	onGetUserByEmail    func(ctx context.Context, email string) (*userDB.User, error)
	onGetUserByWeChatID func(ctx context.Context, wechatID string) (*userDB.User, error)
	onUpdateLastLogin   func(ctx context.Context, userID int, lastLoginAt int64) error
	onUpdateProfile     func(ctx context.Context, userID int, updates map[string]any) error
	onUpdatePassword    func(ctx context.Context, userID int, hashedPassword string) error
	onUpdateEmail       func(ctx context.Context, userID int, email *string) error
}

func (s *stubUserRepo) CreateUser(ctx context.Context, user *userDB.User) error {
	if s.onCreateUser != nil {
		return s.onCreateUser(ctx, user)
	}
	return nil
}

func (s *stubUserRepo) GetUserByUsername(ctx context.Context, username string) (*userDB.User, error) {
	if s.onGetUserByUsername != nil {
		return s.onGetUserByUsername(ctx, username)
	}
	return nil, nil
}

func (s *stubUserRepo) GetUserByID(ctx context.Context, id string) (*userDB.User, error) {
	if s.onGetUserByID != nil {
		return s.onGetUserByID(ctx, id)
	}
	return nil, nil
}

func (s *stubUserRepo) GetUsersByIDs(ctx context.Context, ids []int) (map[int]*userDB.User, error) {
	return nil, nil
}

func (s *stubUserRepo) GetUserByEmail(ctx context.Context, email string) (*userDB.User, error) {
	if s.onGetUserByEmail != nil {
		return s.onGetUserByEmail(ctx, email)
	}
	return nil, nil
}

func (s *stubUserRepo) GetUserByWeChatID(ctx context.Context, wechatID string) (*userDB.User, error) {
	if s.onGetUserByWeChatID != nil {
		return s.onGetUserByWeChatID(ctx, wechatID)
	}
	return nil, nil
}

func (s *stubUserRepo) UpdateLastLoginTime(ctx context.Context, userID int, lastLoginAt int64) error {
	if s.onUpdateLastLogin != nil {
		return s.onUpdateLastLogin(ctx, userID, lastLoginAt)
	}
	return nil
}

func (s *stubUserRepo) UpdateUserWeChatID(ctx context.Context, userID int, wechatID *string) error {
	return nil
}

func (s *stubUserRepo) UpdateUserProfile(ctx context.Context, userID int, updates map[string]any) error {
	if s.onUpdateProfile != nil {
		return s.onUpdateProfile(ctx, userID, updates)
	}
	return nil
}

func (s *stubUserRepo) UpdateUserPassword(ctx context.Context, userID int, hashedPassword string) error {
	if s.onUpdatePassword != nil {
		return s.onUpdatePassword(ctx, userID, hashedPassword)
	}
	return nil
}

func (s *stubUserRepo) UpdateUserEmail(ctx context.Context, userID int, email *string) error {
	if s.onUpdateEmail != nil {
		return s.onUpdateEmail(ctx, userID, email)
	}
	return nil
}

var _ userDB.UserRepoInterface = (*stubUserRepo)(nil)

// stubSessionRepo 可编程行为的用户会话仓储替身。
type stubSessionRepo struct {
	onCreateSession    func(ctx context.Context, session *userDB.UserSession) error
	onGetSessionByHash func(ctx context.Context, hash string) (*userDB.UserSession, error)
	onRotateSession    func(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error
	onRevokeByHash     func(ctx context.Context, hash string, revokedAt time.Time) error
	onRevokeByUserID   func(ctx context.Context, userID int, revokedAt time.Time) error
	onDeleteExpired    func(ctx context.Context, before time.Time, limit int) (int64, error)
}

func (s *stubSessionRepo) CreateUserSession(ctx context.Context, session *userDB.UserSession) error {
	if s.onCreateSession != nil {
		return s.onCreateSession(ctx, session)
	}
	return nil
}

func (s *stubSessionRepo) GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*userDB.UserSession, error) {
	if s.onGetSessionByHash != nil {
		return s.onGetSessionByHash(ctx, hash)
	}
	return nil, nil
}

func (s *stubSessionRepo) RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error {
	if s.onRotateSession != nil {
		return s.onRotateSession(ctx, id, oldHash, newHash, expiresAt, usedAt)
	}
	return nil
}

func (s *stubSessionRepo) RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error {
	if s.onRevokeByHash != nil {
		return s.onRevokeByHash(ctx, hash, revokedAt)
	}
	return nil
}

func (s *stubSessionRepo) RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error {
	if s.onRevokeByUserID != nil {
		return s.onRevokeByUserID(ctx, userID, revokedAt)
	}
	return nil
}

func (s *stubSessionRepo) DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error) {
	if s.onDeleteExpired != nil {
		return s.onDeleteExpired(ctx, before, limit)
	}
	return 0, nil
}

var _ userDB.UserSessionRepoInterface = (*stubSessionRepo)(nil)

// stubExtSysUserRepo 可编程行为的外部系统绑定仓储替身。
type stubExtSysUserRepo struct {
	onGetByUserID  func(ctx context.Context, userID, sysCode string) (*credential.BindingInfo, error)
	onDelete       func(ctx context.Context, userID, sysCode string) error
	onListByUserID func(ctx context.Context, userID string) ([]credential.BindingInfo, error)
	onUpdateVpn    func(ctx context.Context, userID, sysCode string, enabled *bool) error
}

func (s *stubExtSysUserRepo) GetSysUserByUserID(ctx context.Context, userID, sysCode string) (*credential.BindingInfo, error) {
	if s.onGetByUserID != nil {
		return s.onGetByUserID(ctx, userID, sysCode)
	}
	return nil, dbutil.ErrNotFound
}

func (s *stubExtSysUserRepo) DeleteSysUser(ctx context.Context, userID, sysCode string) error {
	if s.onDelete != nil {
		return s.onDelete(ctx, userID, sysCode)
	}
	return nil
}

func (s *stubExtSysUserRepo) ListSysUsersByUserID(ctx context.Context, userID string) ([]credential.BindingInfo, error) {
	if s.onListByUserID != nil {
		return s.onListByUserID(ctx, userID)
	}
	return nil, nil
}

func (s *stubExtSysUserRepo) UpsertSysUser(context.Context, string, string, string, string) error {
	return nil
}

func (s *stubExtSysUserRepo) GetSysUserByUsername(context.Context, string, string) (*credential.BindingInfo, error) {
	return nil, nil
}

func (s *stubExtSysUserRepo) UpdateVpnEnabled(ctx context.Context, userID, sysCode string, enabled *bool) error {
	if s.onUpdateVpn != nil {
		return s.onUpdateVpn(ctx, userID, sysCode, enabled)
	}
	return nil
}

// stubMailGateway 不真正发信的邮件网关替身。
type stubMailGateway struct{}

func (g *stubMailGateway) Send(context.Context, pkgmail.Message) error { return nil }
func (g *stubMailGateway) Close(context.Context) error                 { return nil }

var _ pkgmail.Gateway = (*stubMailGateway)(nil)

// newMailService 构造基于 miniredis 的真实 *mail.Service 与共享 cacheRepo。
// 说明：mail.Service 的 codeStore 为未导出字段，只能走真实 redis 实现（设计允许 miniredis 承载）。
func newMailService(t *testing.T) (*mail.Service, mailStorage.CacheRepoInterface) {
	t.Helper()
	mr := miniredis.RunT(t)
	rawClient := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rawClient.Close() })

	cacheRepo := mailStorage.NewCacheRepo(storageRedis.NewClient(rawClient))
	cfg := &config.Config{
		EmailVerify: config.EmailVerifyConfig{CodeLength: 6, CodeTTL: 600, SendGap: 60},
	}
	mailSvc, err := mail.NewService(cfg, &stubMailGateway{}, []byte("code: {{.Code}}"), cacheRepo, userDB.UserRepo{})
	require.NoError(t, err)
	return mailSvc, cacheRepo
}

// storeEmailCode 预置邮箱验证码，使 VerifyEmailCode(email, code) 通过。
func storeEmailCode(t *testing.T, cacheRepo mailStorage.CacheRepoInterface, email, code string) {
	t.Helper()
	require.NoError(t, cacheRepo.SetVerificationCode(context.Background(), "verify:email:raw:"+email, code, 600))
}

// newTestHandler 构造被测 Handler/SysBindHandler 及可编程替身，返回替身供各用例注入行为。
func newTestHandler(t *testing.T) (*Handler, *SysBindHandler, *stubUserRepo, *stubSessionRepo, *stubExtSysUserRepo, *mail.Service, mailStorage.CacheRepoInterface) {
	t.Helper()
	mailSvc, cacheRepo := newMailService(t)
	userRepo := &stubUserRepo{}
	sessionRepo := &stubSessionRepo{}
	svc := userApp.NewService(userApp.ServiceDeps{Recorder: &stubRecorder{}, MailSvc: mailSvc, UserRepo: userRepo, UserSessionRepo: sessionRepo, JWTSecret: "test-secret"})
	handler := NewHandler(svc, mailSvc)
	sysBindH := NewSysBindHandler(svc, userApp.NewBindCoordinator(svc, nil))
	return handler, sysBindH, &stubUserRepo{}, sessionRepo, nil, mailSvc, cacheRepo
}

// newHandlerNoMail 构造 mailSvc 为 nil 的 Handler（覆盖 handler 自身空依赖守卫分支）。
func newHandlerNoMail(t *testing.T) *Handler {
	t.Helper()
	svc := userApp.NewService(userApp.ServiceDeps{Recorder: &stubRecorder{}, UserRepo: &stubUserRepo{}, UserSessionRepo: &stubSessionRepo{}, JWTSecret: "test-secret"})
	return NewHandler(svc, nil)
}

// ---------- 测试辅助 ----------

// apiResp 统一响应结构（与 pkg/response.Response 对齐）。
type apiResp struct {
	Code      int             `json:"code"`
	ErrorCode string          `json:"errorCode"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
}

// perform 执行 handler，userID 预置为 "1"（模拟 Auth 中间件放行；用户域要求数字 userID）。
func perform(h func(c *gin.Context), method, target string, body io.Reader) (*httptest.ResponseRecorder, *apiResp) {
	return doPerform(h, method, target, body, "1")
}

// performNoAuth 执行 handler 但不设置 userID（模拟未登录）。
func performNoAuth(h func(c *gin.Context), method, target string, body io.Reader) (*httptest.ResponseRecorder, *apiResp) {
	return doPerform(h, method, target, body, "")
}

func doPerform(h func(c *gin.Context), method, target string, body io.Reader, userID string) (*httptest.ResponseRecorder, *apiResp) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, target, body)
	if userID != "" {
		c.Set(middleware.ContextKeyUserID, userID)
	}
	h(c)

	var resp apiResp
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w, &resp
}

// ---------- 路由注册 ----------

// TestRegisterRoutes_UserPaths 路由注册后用户/认证/邮箱各路由可达。
func TestRegisterRoutes_UserPaths(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler, sysBindH, _, _, _, _, _ := newTestHandler(t)
	RegisterRoutes(handler, sysBindH)(r)

	want := []string{
		"/user/register", "/user/login", "/user/token/refresh", "/user/logout",
		"/user/wechat/login", "/user/email/login",
		"/user/info", "/user/profile", "/user/password", "/user/wechat/bind", "/user/email/bind",
		"/user/sys/bind", "/user/sys/list", "/user/sys/status", "/user/sys/unbind", "/user/sys/vpn",
		"/auth/password/reset/send-code", "/auth/password/reset",
		"/auth/email-verification-codes", "/user/email-verification-codes",
	}
	routes := r.Routes()
	got := make(map[string]bool, len(routes))
	for _, rt := range routes {
		got[rt.Path] = true
	}
	for _, p := range want {
		assert.True(t, got[p], "路由未注册: %s", p)
	}
}

// ---------- 邮箱验证码登录 ----------

func TestEmailLogin_Success(t *testing.T) {
	h, _, userRepoStub, _, _, _, cacheRepo := newTestHandler(t)
	storeEmailCode(t, cacheRepo, "a@b.com", "123456")
	userRepoStub.onGetUserByEmail = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice", Email: strPtr("a@b.com")}, nil
	}

	w, resp := perform(h.EmailLogin, http.MethodPost, "/user/email/login",
		strings.NewReader(`{"email":"a@b.com","verify_code":"123456"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "alice")
}

func TestEmailLogin_BadCode(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.EmailLogin, http.MethodPost, "/user/email/login",
		strings.NewReader(`{"email":"a@b.com","verify_code":"000000"}`))
	// 登录失败是请求提供的登录凭据/验证码未通过，不是服务端内部故障。
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "LOGIN_FAILED", resp.ErrorCode)
}

func TestEmailLogin_InvalidBody(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.EmailLogin, http.MethodPost, "/user/email/login",
		strings.NewReader(`{invalid`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}

// ---------- 注册 ----------

func TestRegister_Success(t *testing.T) {
	h, _, userRepoStub, _, _, _, cacheRepo := newTestHandler(t)
	storeEmailCode(t, cacheRepo, "a@b.com", "123456")
	userRepoStub.onCreateUser = func(_ context.Context, user *userDB.User) error {
		user.ID = 1
		return nil
	}

	w, resp := perform(h.Register, http.MethodPost, "/user/register",
		strings.NewReader(`{"username":"alice","password":"secret123","email":"a@b.com","verify_code":"123456"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "alice")
}

func TestRegister_BadCode(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.Register, http.MethodPost, "/user/register",
		strings.NewReader(`{"username":"alice","password":"secret123","email":"a@b.com","verify_code":"000000"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "BAD_REQUEST", resp.ErrorCode)
}

// ---------- 密码登录 ----------

func TestLogin_Success(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	hash, err := password.HashPassword("secret123")
	require.NoError(t, err)
	userRepoStub.onGetUserByUsername = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice", Password: &hash}, nil
	}

	w, resp := perform(h.Login, http.MethodPost, "/user/login",
		strings.NewReader(`{"username":"alice","password":"secret123"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "alice")
}

func TestLogin_WrongPassword(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	hash, err := password.HashPassword("secret123")
	require.NoError(t, err)
	userRepoStub.onGetUserByUsername = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice", Password: &hash}, nil
	}

	w, resp := perform(h.Login, http.MethodPost, "/user/login",
		strings.NewReader(`{"username":"alice","password":"wrong"}`))
	// 登录失败是请求提供的登录凭据/验证码未通过，不是服务端内部故障。
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "LOGIN_FAILED", resp.ErrorCode)
}

// ---------- 刷新令牌 ----------

func TestRefreshToken_Success(t *testing.T) {
	h, _, userRepoStub, sessionRepo, _, _, _ := newTestHandler(t)
	sessionRepo.onGetSessionByHash = func(context.Context, string) (*userDB.UserSession, error) {
		return &userDB.UserSession{ID: 1, UserID: 1, ExpiresAt: time.Now().Add(time.Hour)}, nil
	}
	userRepoStub.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice"}, nil
	}
	sessionRepo.onRotateSession = func(context.Context, int, string, string, time.Time, time.Time) error {
		return nil
	}

	w, resp := perform(h.RefreshToken, http.MethodPost, "/user/token/refresh",
		strings.NewReader(`{"refresh_token":"tok"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.NotEmpty(t, resp.Data)
}

func TestRefreshToken_InvalidToken(t *testing.T) {
	h, _, _, sessionRepo, _, _, _ := newTestHandler(t)
	sessionRepo.onGetSessionByHash = func(context.Context, string) (*userDB.UserSession, error) {
		return nil, dbutil.ErrNotFound
	}

	w, resp := perform(h.RefreshToken, http.MethodPost, "/user/token/refresh",
		strings.NewReader(`{"refresh_token":"bad"}`))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "TOKEN_INVALID", resp.ErrorCode)
}

// ---------- 退出登录 ----------

func TestLogout_Success(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.Logout, http.MethodPost, "/user/logout", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}

func TestLogout_RevokeError(t *testing.T) {
	h, _, _, sessionRepo, _, _, _ := newTestHandler(t)
	sessionRepo.onRevokeByHash = func(context.Context, string, time.Time) error {
		return errors.New("revoke failed")
	}

	w, resp := perform(h.Logout, http.MethodPost, "/user/logout",
		strings.NewReader(`{"refresh_token":"tok"}`))
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "DB_ERROR", resp.ErrorCode)
}

// ---------- 绑定邮箱 ----------

func TestBindEmail_Success(t *testing.T) {
	h, _, _, _, _, _, cacheRepo := newTestHandler(t)
	storeEmailCode(t, cacheRepo, "a@b.com", "123456")

	w, resp := perform(h.BindEmail, http.MethodPost, "/user/email/bind",
		strings.NewReader(`{"email":"a@b.com","verify_code":"123456"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}

func TestBindEmail_Unauthorized(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(h.BindEmail, http.MethodPost, "/user/email/bind",
		strings.NewReader(`{"email":"a@b.com","verify_code":"123456"}`))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

func TestBindEmail_BadCode(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.BindEmail, http.MethodPost, "/user/email/bind",
		strings.NewReader(`{"email":"a@b.com","verify_code":"000000"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "BAD_REQUEST", resp.ErrorCode)
}

// ---------- 发送当前用户验证码 ----------

// SendCode 成功路径依赖 *mail.Service 内部具体 UserRepo（无法注入替身），按 R3.1 降级：
// 仅测 handler 可独立守卫的分支（未登录 401 / mailSvc 未初始化 500）。

func TestSendCode_Unauthorized(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(h.SendCode, http.MethodPost, "/user/email-verification-codes", nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

func TestSendCode_MailSvcNil(t *testing.T) {
	h := newHandlerNoMail(t)

	w, resp := perform(h.SendCode, http.MethodPost, "/user/email-verification-codes", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
}

// ---------- 向指定邮箱发送验证码 ----------

func TestSendCodeToEmail_Success(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.SendCodeToEmail, http.MethodPost, "/auth/email-verification-codes",
		strings.NewReader(`{"email":"a@b.com"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}

func TestSendCodeToEmail_RateLimited(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)
	body := `{"email":"a@b.com"}`

	// 第一次发送成功，60s 内第二次触发限流 → 429 SEND_TOO_FREQUENT。
	_, _ = perform(h.SendCodeToEmail, http.MethodPost, "/auth/email-verification-codes", strings.NewReader(body))
	w, resp := perform(h.SendCodeToEmail, http.MethodPost, "/auth/email-verification-codes", strings.NewReader(body))
	require.Equal(t, http.StatusTooManyRequests, w.Code)
	require.Equal(t, "SEND_TOO_FREQUENT", resp.ErrorCode)
}

func TestSendCodeToEmail_EmptyEmail(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	// 空邮箱在 BindJSON 阶段被 binding:required,email 拦截 → 400 INVALID_PARAM。
	w, resp := perform(h.SendCodeToEmail, http.MethodPost, "/auth/email-verification-codes",
		strings.NewReader(`{"email":""}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}

func TestSendCodeToEmail_MailSvcNil(t *testing.T) {
	h := newHandlerNoMail(t)

	w, resp := perform(h.SendCodeToEmail, http.MethodPost, "/auth/email-verification-codes",
		strings.NewReader(`{"email":"a@b.com"}`))
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
}

// ---------- 忘记密码-发送验证码 ----------

func TestForgotPasswordSendCode_Success(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.ForgotPasswordSendCode, http.MethodPost, "/auth/password/reset/send-code",
		strings.NewReader(`{"email":"a@b.com"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}

func TestForgotPasswordSendCode_RateLimited(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	userRepoStub.onGetUserByEmail = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice"}, nil
	}
	body := `{"email":"a@b.com"}`

	_, _ = perform(h.ForgotPasswordSendCode, http.MethodPost, "/auth/password/reset/send-code", strings.NewReader(body))
	w, resp := perform(h.ForgotPasswordSendCode, http.MethodPost, "/auth/password/reset/send-code", strings.NewReader(body))
	require.Equal(t, http.StatusTooManyRequests, w.Code)
	require.Equal(t, "SEND_TOO_FREQUENT", resp.ErrorCode)
}

// ---------- 忘记密码-重置 ----------

func TestForgotPasswordReset_Success(t *testing.T) {
	h, _, userRepoStub, _, _, _, cacheRepo := newTestHandler(t)
	storeEmailCode(t, cacheRepo, "a@b.com", "123456")
	userRepoStub.onGetUserByEmail = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice"}, nil
	}

	w, resp := perform(h.ForgotPasswordReset, http.MethodPost, "/auth/password/reset",
		strings.NewReader(`{"email":"a@b.com","verify_code":"123456","new_password":"newpass123"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}

func TestForgotPasswordReset_BadCode(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.ForgotPasswordReset, http.MethodPost, "/auth/password/reset",
		strings.NewReader(`{"email":"a@b.com","verify_code":"000000","new_password":"newpass123"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "VERIFY_CODE_EXPIRED", resp.ErrorCode)
}

// ---------- 微信登录/绑定 ----------

// WeChatLogin/WeChatBind 成功路径依赖微信开放接口（GetWeChatOpenID 触网），
// 测试环境未初始化微信配置时同步返回错误，按 R3.1 降级：仅测错误映射。

func TestWeChatLogin_ConfigMissing(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.WeChatLogin, http.MethodPost, "/user/wechat/login",
		strings.NewReader(`{"code":"wx-code"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "BAD_REQUEST", resp.ErrorCode)
}

func TestWeChatBind_Unauthorized(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(h.WeChatBind, http.MethodPost, "/user/wechat/bind",
		strings.NewReader(`{"code":"wx-code"}`))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

func TestWeChatBind_ConfigMissing(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(h.WeChatBind, http.MethodPost, "/user/wechat/bind",
		strings.NewReader(`{"code":"wx-code"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "BAD_REQUEST", resp.ErrorCode)
}

// ---------- 用户信息 ----------

func TestGetUserInfo_Success(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	userRepoStub.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice", Email: strPtr("a@b.com")}, nil
	}

	w, resp := perform(h.GetUserInfo, http.MethodGet, "/user/info", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "alice")
}

func TestGetUserInfo_Unauthorized(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(h.GetUserInfo, http.MethodGet, "/user/info", nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

func TestGetUserInfo_DBError(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	userRepoStub.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return nil, errors.New("db down")
	}

	w, resp := perform(h.GetUserInfo, http.MethodGet, "/user/info", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "DB_ERROR", resp.ErrorCode)
}

// ---------- 更新资料 ----------

func TestUpdateProfile_Success(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	userRepoStub.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice"}, nil
	}

	w, resp := perform(h.UpdateProfile, http.MethodPut, "/user/profile",
		strings.NewReader(`{"qq_number":"12345","username":"alice"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}

func TestUpdateProfile_UsernameTaken(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	userRepoStub.onUpdateProfile = func(context.Context, int, map[string]any) error {
		return errors.New("duplicate key value violates unique constraint")
	}

	w, resp := perform(h.UpdateProfile, http.MethodPut, "/user/profile",
		strings.NewReader(`{"qq_number":"12345","username":"bob"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "BAD_REQUEST", resp.ErrorCode)
}

func TestUpdateProfile_Unauthorized(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(h.UpdateProfile, http.MethodPut, "/user/profile",
		strings.NewReader(`{"qq_number":"12345"}`))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

// ---------- 修改密码 ----------

func TestChangePassword_Success(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	// 微信用户首次设置密码：无旧密码校验。
	userRepoStub.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice", Password: nil}, nil
	}

	w, resp := perform(h.ChangePassword, http.MethodPut, "/user/password",
		strings.NewReader(`{"new_password":"newpass123"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}

func TestChangePassword_WrongOldPassword(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	hash, err := password.HashPassword("oldpass123")
	require.NoError(t, err)
	userRepoStub.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice", Password: &hash}, nil
	}

	w, resp := perform(h.ChangePassword, http.MethodPut, "/user/password",
		strings.NewReader(`{"old_password":"wrong","new_password":"newpass123"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}

func TestChangePassword_MissingOldPassword(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	hash, err := password.HashPassword("oldpass123")
	require.NoError(t, err)
	userRepoStub.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice", Password: &hash}, nil
	}

	w, resp := perform(h.ChangePassword, http.MethodPut, "/user/password",
		strings.NewReader(`{"new_password":"newpass123"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "MISSING_PARAM", resp.ErrorCode)
}

func TestChangePassword_UserNotFound(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	userRepoStub.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return nil, dbutil.ErrNotFound
	}

	w, resp := perform(h.ChangePassword, http.MethodPut, "/user/password",
		strings.NewReader(`{"new_password":"newpass123"}`))
	require.Equal(t, http.StatusNotFound, w.Code)
	require.Equal(t, "NOT_FOUND", resp.ErrorCode)
}

func TestChangePassword_DBErrorDoesNotLeakCause(t *testing.T) {
	h, _, userRepoStub, _, _, _, _ := newTestHandler(t)
	userRepoStub.onGetUserByID = func(context.Context, string) (*userDB.User, error) {
		return &userDB.User{ID: 1, Username: "alice", Password: nil}, nil
	}
	userRepoStub.onUpdatePassword = func(context.Context, int, string) error {
		return errors.New("db down: internal-dsn-detail")
	}

	w, resp := perform(h.ChangePassword, http.MethodPut, "/user/password",
		strings.NewReader(`{"new_password":"newpass123"}`))
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "DB_ERROR", resp.ErrorCode)
	require.Equal(t, "更新密码失败", resp.Message)
	require.NotContains(t, resp.Message, "internal-dsn-detail")
}

func TestChangePassword_Unauthorized(t *testing.T) {
	h, _, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(h.ChangePassword, http.MethodPut, "/user/password",
		strings.NewReader(`{"new_password":"newpass123"}`))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

// ---------- 系统绑定 ----------

// SysBind 成功路径依赖真实下游服务（dorm/jwxt/vpncas/chaoxing），interfaces 包不可构造，
// 按 R3.1 降级：仅测参数校验与错误映射分支。

func TestSysBind_InvalidJSON(t *testing.T) {
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(sysBindH.SysBind, http.MethodPost, "/user/sys/bind", strings.NewReader(`{invalid`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}

func TestSysBind_UnknownSysCode(t *testing.T) {
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(sysBindH.SysBind, http.MethodPost, "/user/sys/bind",
		strings.NewReader(`{"account":"a","password":"p","sys_code":"unknown"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}

func TestSysBind_UnregisteredSysCode(t *testing.T) {
	// sysCode 未在注册表中 → 400 INVALID_PARAM。
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(sysBindH.SysBind, http.MethodPost, "/user/sys/bind",
		strings.NewReader(`{"account":"a","password":"p","sys_code":"dorm"}`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}

// ---------- 系统列表 ----------

func TestSysList_Success(t *testing.T) {
	_, sysBindH, _, _, extRepo, _, _ := newTestHandler(t)
	extRepo.onListByUserID = func(context.Context, string) ([]credential.BindingInfo, error) {
		return []credential.BindingInfo{{UserID: "1", SysCode: "jwxt", Username: "20260001"}}, nil
	}

	w, resp := perform(sysBindH.SysList, http.MethodGet, "/user/sys/list", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "jwxt")
}

func TestSysList_Unauthorized(t *testing.T) {
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(sysBindH.SysList, http.MethodGet, "/user/sys/list", nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

func TestSysList_DBError(t *testing.T) {
	_, sysBindH, _, _, extRepo, _, _ := newTestHandler(t)
	extRepo.onListByUserID = func(context.Context, string) ([]credential.BindingInfo, error) {
		return nil, errors.New("db down")
	}

	w, resp := perform(sysBindH.SysList, http.MethodGet, "/user/sys/list", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "DB_ERROR", resp.ErrorCode)
}

// ---------- 系统状态 ----------

func TestSysStatus_Bound(t *testing.T) {
	_, sysBindH, _, _, extRepo, _, _ := newTestHandler(t)
	extRepo.onGetByUserID = func(context.Context, string, string) (*credential.BindingInfo, error) {
		return &credential.BindingInfo{UserID: "1", SysCode: "jwxt"}, nil
	}

	w, resp := perform(sysBindH.SysStatus, http.MethodGet, "/user/sys/status?sys_code=jwxt", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}

func TestSysStatus_NotBound(t *testing.T) {
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(sysBindH.SysStatus, http.MethodGet, "/user/sys/status?sys_code=jwxt", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "NOT_BOUND", resp.ErrorCode)
}

func TestSysStatus_Unauthorized(t *testing.T) {
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(sysBindH.SysStatus, http.MethodGet, "/user/sys/status?sys_code=jwxt", nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

// ---------- 系统解绑 ----------

func TestSysUnbind_Success(t *testing.T) {
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(sysBindH.SysUnbind, http.MethodPost, "/user/sys/unbind",
		strings.NewReader(`{"sys_code":"jwxt"}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}

func TestSysUnbind_DeleteError(t *testing.T) {
	_, sysBindH, _, _, extRepo, _, _ := newTestHandler(t)
	extRepo.onDelete = func(context.Context, string, string) error {
		return errors.New("delete failed")
	}

	w, resp := perform(sysBindH.SysUnbind, http.MethodPost, "/user/sys/unbind",
		strings.NewReader(`{"sys_code":"jwxt"}`))
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "DB_ERROR", resp.ErrorCode)
}

func TestSysUnbind_Unauthorized(t *testing.T) {
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(sysBindH.SysUnbind, http.MethodPost, "/user/sys/unbind",
		strings.NewReader(`{"sys_code":"jwxt"}`))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

// ---------- VPN 开关 ----------

func TestSysVpnToggle_Success(t *testing.T) {
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := perform(sysBindH.SysVpnToggle, http.MethodPut, "/user/sys/vpn",
		strings.NewReader(`{"enabled":true}`))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "true")
}

func TestSysVpnToggle_UpdateError(t *testing.T) {
	_, sysBindH, _, _, extRepo, _, _ := newTestHandler(t)
	extRepo.onUpdateVpn = func(context.Context, string, string, *bool) error {
		return errors.New("update failed")
	}

	w, resp := perform(sysBindH.SysVpnToggle, http.MethodPut, "/user/sys/vpn",
		strings.NewReader(`{"enabled":true}`))
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "DB_ERROR", resp.ErrorCode)
}

func TestSysVpnToggle_Unauthorized(t *testing.T) {
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)

	w, resp := performNoAuth(sysBindH.SysVpnToggle, http.MethodPut, "/user/sys/vpn",
		strings.NewReader(`{"enabled":true}`))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

// strPtr 返回字符串指针。
func strPtr(s string) *string { return &s }
