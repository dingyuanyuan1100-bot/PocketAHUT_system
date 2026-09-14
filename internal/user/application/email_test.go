package application

import (
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestBindEmailSuccess(t *testing.T) {
	svc, _, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "new@example.com", "123456")
	var updated *string
	userRepo.onUpdateEmail = func(ctx context.Context, userID int, email *string) error {
		updated = email
		return nil
	}

	err := svc.BindEmail(context.Background(), "5", "new@example.com", "123456")
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, "new@example.com", *updated)
}

func TestBindEmailVerifyCodeFailed(t *testing.T) {
	svc, _, _, _, _, _, _ := newTestService(t)
	// 未预置验证码
	err := svc.BindEmail(context.Background(), "5", "new@example.com", "000000")
	require.Error(t, err)
}

func TestBindEmailInvalidUserID(t *testing.T) {
	svc, _, _, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "new@example.com", "123456")

	err := svc.BindEmail(context.Background(), "abc", "new@example.com", "123456")
	require.ErrorContains(t, err, "用户ID无效")
}

func TestBindEmailDuplicateEmail(t *testing.T) {
	svc, _, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "new@example.com", "123456")
	userRepo.onUpdateEmail = func(ctx context.Context, userID int, email *string) error {
		return gorm.ErrDuplicatedKey
	}

	err := svc.BindEmail(context.Background(), "5", "new@example.com", "123456")
	require.ErrorContains(t, err, "该邮箱已被其他账号绑定")
}

func TestBindEmailOtherError(t *testing.T) {
	svc, _, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "new@example.com", "123456")
	userRepo.onUpdateEmail = func(ctx context.Context, userID int, email *string) error {
		return errors.New("db down")
	}

	err := svc.BindEmail(context.Background(), "5", "new@example.com", "123456")
	require.Equal(t, apperror.ErrCodeDBError, apperror.AsAppError(err).Code)
}

func TestRequestPasswordResetUserFound(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*userDB.User, error) {
		return &userDB.User{ID: 5, Email: emailPtr(email)}, nil
	}

	// 用户存在 → 向邮箱发送验证码（真实 mail.Service + miniredis + stub 网关）
	require.NoError(t, svc.RequestPasswordReset(context.Background(), "user@example.com"))
}

func TestRequestPasswordResetUserNotFound(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*userDB.User, error) {
		return nil, dbutil.ErrNotFound
	}

	// 用户不存在（ErrRecordNotFound）→ 静默返回 nil，不发送验证码（防枚举）
	require.NoError(t, svc.RequestPasswordReset(context.Background(), "ghost@example.com"))
}

func TestRequestPasswordResetUserNotFoundUnreachableNil(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*userDB.User, error) {
		return nil, nil
	}

	// 防御：err 为 nil 但 user 为 nil 时不发送验证码
	require.NoError(t, svc.RequestPasswordReset(context.Background(), "ghost@example.com"))
}

func TestRequestPasswordResetDBError(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*userDB.User, error) {
		return nil, errors.New("db down")
	}

	// 数据库故障必须向上返回，不能被伪装成成功
	err := svc.RequestPasswordReset(context.Background(), "user@example.com")
	require.Error(t, err)
	require.ErrorContains(t, err, "查询用户失败")
	require.ErrorContains(t, err, "db down")
}

func TestRequestPasswordResetMailSvcNil(t *testing.T) {
	// mailSvc 为 nil 时记录错误日志并返回 nil，不崩溃
	svc := NewService(ServiceDeps{Recorder: &stubRecorder{}, UserRepo: &stubUserRepo{}, UserSessionRepo: &stubSessionRepo{}, ExtSysUserRepo: &stubExtSysUserRepo{}, JWTSecret: "test-secret"})
	require.NoError(t, svc.RequestPasswordReset(context.Background(), "user@example.com"))
}
