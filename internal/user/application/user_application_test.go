package application

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
	storageRedis "github.com/domye/campus/storage/redis"
	kvCache "github.com/domye/campus/storage/redis/kv"
)

// ---------- 测试替身 ----------

// stubRecorder 记录登录/操作日志调用的 Recorder 替身。仅串行使用（无锁，勿在并发用例中调用）。
type stubRecorder struct {
	loginCalls []shared.LoginParams
	opCalls    []shared.OpParams
}

func (r *stubRecorder) RecordLogin(p *shared.LoginParams) { r.loginCalls = append(r.loginCalls, *p) }
func (r *stubRecorder) RecordOp(p *shared.OpParams)       { r.opCalls = append(r.opCalls, *p) }

// lastLogin 返回最近一次登录日志，无则返回 nil。
func (r *stubRecorder) lastLogin() *shared.LoginParams {
	if len(r.loginCalls) == 0 {
		return nil
	}
	return &r.loginCalls[len(r.loginCalls)-1]
}

// ---------- 用户仓储替身 ----------

// stubUserRepo 可编程行为的用户仓储替身；未设置的钩子返回零值，不触碰真实 DB。
type stubUserRepo struct {
	onCreateUser         func(ctx context.Context, user *userDB.User) error
	onGetUserByUsername  func(ctx context.Context, username string) (*userDB.User, error)
	onGetUserByID        func(ctx context.Context, id string) (*userDB.User, error)
	onGetUserByEmail     func(ctx context.Context, email string) (*userDB.User, error)
	onGetUserByWeChatID  func(ctx context.Context, wechatID string) (*userDB.User, error)
	onUpdateLastLogin    func(ctx context.Context, userID int, lastLoginAt int64) error
	onUpdateWeChatID     func(ctx context.Context, userID int, wechatID *string) error
	onUpdateProfile      func(ctx context.Context, userID int, updates map[string]any) error
	onUpdatePassword     func(ctx context.Context, userID int, hashedPassword string) error
	onUpdateEmail        func(ctx context.Context, userID int, email *string) error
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
	if s.onUpdateWeChatID != nil {
		return s.onUpdateWeChatID(ctx, userID, wechatID)
	}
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

// ---------- 会话仓储替身 ----------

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

// ---------- 外部系统用户仓储替身 ----------

// stubExtSysUserRepo 可编程行为的外部系统绑定仓储替身。
type stubExtSysUserRepo struct {
	onGetByUserID   func(ctx context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error)
	onDelete        func(ctx context.Context, userID, sysCode string) error
	onListByUserID  func(ctx context.Context, userID string) ([]extSysUserDB.SysUser, error)
	onUpdateVpn     func(ctx context.Context, userID, sysCode string, enabled *bool) error
}

func (s *stubExtSysUserRepo) GetSysUserByUserID(ctx context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
	if s.onGetByUserID != nil {
		return s.onGetByUserID(ctx, userID, sysCode)
	}
	return nil, nil
}

func (s *stubExtSysUserRepo) DeleteSysUser(ctx context.Context, userID, sysCode string) error {
	if s.onDelete != nil {
		return s.onDelete(ctx, userID, sysCode)
	}
	return nil
}

func (s *stubExtSysUserRepo) ListSysUsersByUserID(ctx context.Context, userID string) ([]extSysUserDB.SysUser, error) {
	if s.onListByUserID != nil {
		return s.onListByUserID(ctx, userID)
	}
	return nil, nil
}

func (s *stubExtSysUserRepo) UpsertSysUser(ctx context.Context, userID, sysCode, username, password string) error {
	return nil
}

func (s *stubExtSysUserRepo) GetSysUserByUsername(ctx context.Context, username, sysCode string) (*extSysUserDB.SysUser, error) {
	return nil, nil
}

func (s *stubExtSysUserRepo) UpdateVpnEnabled(ctx context.Context, userID, sysCode string, enabled *bool) error {
	if s.onUpdateVpn != nil {
		return s.onUpdateVpn(ctx, userID, sysCode, enabled)
	}
	return nil
}

var _ extSysUserDB.ExtUserRepoInterface = (*stubExtSysUserRepo)(nil)

// ---------- 邮件网关替身 ----------

// stubMailGateway 不真正发信的邮件网关替身。
type stubMailGateway struct {
	enqueueCalls int
}

func (g *stubMailGateway) Enqueue(ctx context.Context, message client.MailMessage) (string, error) {
	g.enqueueCalls++
	return "msg-1", nil
}

func (g *stubMailGateway) Send(ctx context.Context, message client.MailMessage) error { return nil }
func (g *stubMailGateway) Close(ctx context.Context) error                            { return nil }

var _ client.MailGateway = (*stubMailGateway)(nil)

// ---------- 邮件服务构造（miniredis 提供真实验证码存储） ----------

// newMailService 构造基于 miniredis 的真实 *mail.Service 与共享 kvRepo。
// 说明：mail.Service 的 codeStore 为未导出字段且由 NewService 内部固定为 redis 实现，
// 无法从本包注入替身，故走真实实现（设计文档允许 miniredis 承载 redis 相关测试）。
func newMailService(t *testing.T) (*mail.Service, *kvCache.KvRepo) {
	t.Helper()
	mr := miniredis.RunT(t)
	rawClient := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rawClient.Close() })

	kvRepo := kvCache.NewKvRepo(storageRedis.NewClient(rawClient))
	cfg := &config.Config{
		EmailVerify: config.EmailVerifyConfig{CodeLength: 6, CodeTTL: 600, SendGap: 60},
	}
	// userRepo 传入零值 UserRepo：用户 Service 仅用到 VerifyEmailCode/SendVerificationCodeToEmail，
	// 均不经过 mail 的 userRepo，零值安全。
	mailSvc, err := mail.NewService(cfg, &stubMailGateway{}, []byte("code: {{.Code}}"), kvRepo, userDB.UserRepo{})
	require.NoError(t, err)
	return mailSvc, kvRepo
}

// storeEmailCode 预置邮箱验证码，使后续 VerifyEmailCode(email, code) 通过。
func storeEmailCode(t *testing.T, kvRepo *kvCache.KvRepo, email, code string) {
	t.Helper()
	require.NoError(t, kvRepo.Set(context.Background(), "verify:email:raw:"+email, code, 10*time.Minute))
}

// ---------- Service 构造 ----------

// newTestService 构造被测用户 Service 及可编程替身，返回替身供各用例注入行为。
func newTestService(t *testing.T) (*Service, *stubRecorder, *stubUserRepo, *stubSessionRepo, *stubExtSysUserRepo, *mail.Service, *kvCache.KvRepo) {
	t.Helper()
	mailSvc, kvRepo := newMailService(t)
	recorder := &stubRecorder{}
	userRepo := &stubUserRepo{}
	sessionRepo := &stubSessionRepo{}
	extRepo := &stubExtSysUserRepo{}

	svc := NewService(ServiceDeps{Recorder: recorder, MailSvc: mailSvc, UserRepo: userRepo, UserSessionRepo: sessionRepo, ExtSysUserRepo: extRepo, JWTSecret: "test-secret"})
	return svc, recorder, userRepo, sessionRepo, extRepo, mailSvc, kvRepo
}
