package application

import (
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/password"
	"github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)


// hashPwd 生成 bcrypt 哈希，供构造已注册用户。
func hashPwd(t *testing.T, plain string) string {
	t.Helper()
	h, err := password.HashPassword(plain)
	require.NoError(t, err)
	return h
}

// emailPtr/strPtr 返回字符串指针（测试构造 model 用）。
func emailPtr(s string) *string { return &s }
func strPtr(s string) *string   { return &s }

func TestRegisterSuccess(t *testing.T) {
	svc, recorder, userRepo, _, _, mailSvc, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "new@example.com", "123456")

	var created *user.User
	userRepo.onCreateUser = func(ctx context.Context, u *user.User) error {
		created = u
		u.ID = 42
		return nil
	}
	_ = mailSvc

	vo, err := svc.Register(context.Background(), &domain.RegisterRequest{
		Username: "newbie", Password: "pass123", Email: "new@example.com", VerifyCode: "123456",
	}, "1.2.3.4", "ua")

	require.NoError(t, err)
	require.Equal(t, 42, vo.ID)
	require.Equal(t, "newbie", vo.Username)
	require.Equal(t, "new@example.com", vo.Email)
	require.True(t, vo.HasPassword)
	require.NotNil(t, created)
	require.True(t, created.Password != nil && *created.Password != "")

	// 注册成功应记录登录日志（LoginTypeRegister）
	lg := recorder.lastLogin()
	require.NotNil(t, lg)
	require.Equal(t, oplog.LoginTypeRegister, lg.LoginType)
	require.Equal(t, "42", lg.UserID)
	require.Equal(t, 1, lg.Success)
}

func TestRegisterVerifyCodeFailed(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	// 未预置验证码 → VerifyEmailCode 返回错误
	_, err := svc.Register(context.Background(), &domain.RegisterRequest{
		Username: "newbie", Password: "pass123", Email: "new@example.com", VerifyCode: "000000",
	}, "", "")
	require.Error(t, err)
	require.Nil(t, userRepo.onCreateUser, "验证码失败不应创建用户")
}

func TestRegisterDuplicateUsername(t *testing.T) {
	svc, _, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "dup@example.com", "123456")

	userRepo.onCreateUser = func(ctx context.Context, u *user.User) error { return gorm.ErrDuplicatedKey }
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*user.User, error) {
		return nil, dbutil.ErrNotFound // 邮箱未占用 → 判定为用户名冲突
	}

	_, err := svc.Register(context.Background(), &domain.RegisterRequest{
		Username: "dupuser", Password: "pass123", Email: "dup@example.com", VerifyCode: "123456",
	}, "", "")
	require.ErrorContains(t, err, "用户名已存在")
}

func TestRegisterDuplicateEmail(t *testing.T) {
	svc, _, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "dup@example.com", "123456")

	userRepo.onCreateUser = func(ctx context.Context, u *user.User) error { return gorm.ErrDuplicatedKey }
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*user.User, error) {
		return &user.User{ID: 7, Email: emailPtr(email)}, nil // 邮箱已被占用
	}

	_, err := svc.Register(context.Background(), &domain.RegisterRequest{
		Username: "dupuser", Password: "pass123", Email: "dup@example.com", VerifyCode: "123456",
	}, "", "")
	require.ErrorContains(t, err, "邮箱已被注册")
}

func TestRegisterCreateOtherError(t *testing.T) {
	svc, _, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "err@example.com", "123456")

	userRepo.onCreateUser = func(ctx context.Context, u *user.User) error {
		return errors.New("db down")
	}

	_, err := svc.Register(context.Background(), &domain.RegisterRequest{
		Username: "erruser", Password: "pass123", Email: "err@example.com", VerifyCode: "123456",
	}, "", "")
	require.Equal(t, apperror.ErrCodeDBError, apperror.AsAppError(err).Code)
}

func TestEmailLoginSuccess(t *testing.T) {
	svc, recorder, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "user@example.com", "123456")

	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*user.User, error) {
		require.Equal(t, "user@example.com", email)
		return &user.User{ID: 11, Username: "alice", Email: emailPtr("user@example.com"), Password: strPtr(hashPwd(t, "old"))}, nil
	}

	resp, err := svc.EmailLogin(context.Background(), &domain.EmailLoginRequest{
		Email: "  User@Example.com ", VerifyCode: "123456",
	}, "1.2.3.4", "ua")

	require.NoError(t, err)
	require.NotEmpty(t, resp.Token)
	require.NotEmpty(t, resp.RefreshToken)
	require.Equal(t, "alice", resp.UserInfo.Username)
	require.Equal(t, 11, resp.UserInfo.ID)

	// 登录成功日志
	lg := recorder.lastLogin()
	require.NotNil(t, lg)
	require.Equal(t, oplog.LoginTypeEmail, lg.LoginType)
	require.Equal(t, 1, lg.Success)
}

func TestEmailLoginVerifyCodeFailed(t *testing.T) {
	svc, recorder, _, _, _, _, _ := newTestService(t)
	// 未预置验证码
	_, err := svc.EmailLogin(context.Background(), &domain.EmailLoginRequest{
		Email: "user@example.com", VerifyCode: "000000",
	}, "1.2.3.4", "ua")
	require.Error(t, err)

	lg := recorder.lastLogin()
	require.NotNil(t, lg)
	require.Equal(t, oplog.LoginTypeEmail, lg.LoginType)
	require.Equal(t, 0, lg.Success)
	require.Equal(t, "user@example.com", lg.Username)
}

func TestEmailLoginUnregistered(t *testing.T) {
	svc, recorder, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "ghost@example.com", "123456")
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*user.User, error) {
		return nil, dbutil.ErrNotFound
	}

	_, err := svc.EmailLogin(context.Background(), &domain.EmailLoginRequest{
		Email: "ghost@example.com", VerifyCode: "123456",
	}, "", "")
	require.ErrorContains(t, err, "该邮箱未注册")

	lg := recorder.lastLogin()
	require.NotNil(t, lg)
	require.Equal(t, 0, lg.Success)
	require.Equal(t, "邮箱未注册", lg.FailReason)
}

func TestLoginSuccess(t *testing.T) {
	svc, recorder, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByUsername = func(ctx context.Context, username string) (*user.User, error) {
		require.Equal(t, "alice", username)
		return &user.User{ID: 5, Username: "alice", Password: strPtr(hashPwd(t, "secret123"))}, nil
	}

	resp, err := svc.Login(context.Background(), &domain.LoginRequest{Username: "alice", Password: "secret123"}, "1.2.3.4", "ua")
	require.NoError(t, err)
	require.NotEmpty(t, resp.Token)
	require.NotEmpty(t, resp.RefreshToken)
	require.Equal(t, "alice", resp.UserInfo.Username)

	lg := recorder.lastLogin()
	require.NotNil(t, lg)
	require.Equal(t, oplog.LoginTypePassword, lg.LoginType)
	require.Equal(t, 1, lg.Success)
}

func TestLoginUserNotFound(t *testing.T) {
	svc, recorder, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByUsername = func(ctx context.Context, username string) (*user.User, error) {
		return nil, dbutil.ErrNotFound
	}

	_, err := svc.Login(context.Background(), &domain.LoginRequest{Username: "ghost", Password: "x"}, "", "")
	require.ErrorContains(t, err, "用户名或密码错误")

	lg := recorder.lastLogin()
	require.NotNil(t, lg)
	require.Equal(t, 0, lg.Success)
	require.Equal(t, "用户名或密码错误", lg.FailReason)
}

func TestLoginWrongPassword(t *testing.T) {
	svc, recorder, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByUsername = func(ctx context.Context, username string) (*user.User, error) {
		return &user.User{ID: 5, Username: "alice", Password: strPtr(hashPwd(t, "right"))}, nil
	}

	_, err := svc.Login(context.Background(), &domain.LoginRequest{Username: "alice", Password: "wrong"}, "", "")
	require.ErrorContains(t, err, "用户名或密码错误")

	lg := recorder.lastLogin()
	require.NotNil(t, lg)
	require.Equal(t, 0, lg.Success)
}

func TestLoginEmptyPasswordAccount(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	// 微信自动注册用户无密码
	userRepo.onGetUserByUsername = func(ctx context.Context, username string) (*user.User, error) {
		return &user.User{ID: 5, Username: "wx_user", Password: nil}, nil
	}

	_, err := svc.Login(context.Background(), &domain.LoginRequest{Username: "wx_user", Password: "x"}, "", "")
	require.ErrorContains(t, err, "不可登录空密码账号")
}

// TestLoginByEmail 验证 Login 方法通过 @ 检测自动走邮箱查询。
func TestLoginByEmail(t *testing.T) {
	svc, recorder, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*user.User, error) {
		require.Equal(t, "alice@example.com", email)
		return &user.User{ID: 9, Username: "alice", Email: emailPtr(email), Password: strPtr(hashPwd(t, "pass123"))}, nil
	}

	resp, err := svc.Login(context.Background(), &domain.LoginRequest{Username: "alice@example.com", Password: "pass123"}, "1.2.3.4", "ua")
	require.NoError(t, err)
	require.NotEmpty(t, resp.Token)
	require.Equal(t, "alice", resp.UserInfo.Username)

	lg := recorder.lastLogin()
	require.NotNil(t, lg)
	require.Equal(t, oplog.LoginTypePassword, lg.LoginType)
	require.Equal(t, 1, lg.Success)
}

// TestLoginByEmailCaseInsensitive 验证邮箱登录大小写不敏感。
func TestLoginByEmailCaseInsensitive(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*user.User, error) {
		require.Equal(t, "alice@example.com", email, "应被转为小写")
		return &user.User{ID: 9, Username: "alice", Email: emailPtr(email), Password: strPtr(hashPwd(t, "pass"))}, nil
	}

	_, err := svc.Login(context.Background(), &domain.LoginRequest{Username: "  Alice@Example.com  ", Password: "pass"}, "", "")
	require.NoError(t, err)
}

func TestLoginByEmailNotFound(t *testing.T) {
	svc, recorder, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*user.User, error) {
		return nil, dbutil.ErrNotFound
	}

	_, err := svc.Login(context.Background(), &domain.LoginRequest{Username: "ghost@example.com", Password: "x"}, "", "")
	require.ErrorContains(t, err, "用户名或密码错误")

	lg := recorder.lastLogin()
	require.NotNil(t, lg)
	require.Equal(t, 0, lg.Success)
}

// TestLoginIssuesValidJWT 验证登录签发的 access token 可用相同 jwtSecret 解析。
func TestLoginIssuesValidJWT(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByUsername = func(ctx context.Context, username string) (*user.User, error) {
		return &user.User{ID: 5, Username: "alice", Password: strPtr(hashPwd(t, "secret123"))}, nil
	}

	resp, err := svc.Login(context.Background(), &domain.LoginRequest{Username: "alice", Password: "secret123"}, "", "")
	require.NoError(t, err)

	claims, err := jwt.ParseToken(resp.Token, "test-secret")
	require.NoError(t, err)
	require.Equal(t, "5", claims.UserID)
	require.Equal(t, "alice", claims.Username)
}
