package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/apperror"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestGetUserByIDSuccess(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		require.Equal(t, "5", id)
		return &userDB.User{ID: 5, Username: "alice", Email: emailPtr("a@b.com"), StudentID: strPtr("20260001")}, nil
	}

	vo, err := svc.GetUserByID(context.Background(), "5")
	require.NoError(t, err)
	require.Equal(t, 5, vo.ID)
	require.Equal(t, "alice", vo.Username)
	require.Equal(t, "20260001", vo.StudentID)
	require.Equal(t, "a@b.com", vo.Email)
}

func TestGetUserByIDError(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return nil, errors.New("not found")
	}

	_, err := svc.GetUserByID(context.Background(), "99")
	require.EqualError(t, err, "not found")
}

func TestUpdateProfileSuccess(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	var gotUpdates map[string]any
	userRepo.onUpdateProfile = func(ctx context.Context, userID int, updates map[string]any) error {
		gotUpdates = updates
		return nil
	}
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return &userDB.User{ID: 5, Username: "newbie", QQNumber: strPtr("123456")}, nil
	}

	vo, err := svc.UpdateProfile(context.Background(), "5", &domain.UpdateProfileRequest{QQNumber: "123456", Username: "newbie"})
	require.NoError(t, err)
	require.Equal(t, "newbie", vo.Username)
	require.Equal(t, "123456", vo.QQNumber)
	require.Equal(t, "123456", *gotUpdates["qq_number"].(*string))
	require.Equal(t, "newbie", gotUpdates["username"])
}

func TestUpdateProfileEmptyUsernameKeepsOnlyQQ(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	var gotUpdates map[string]any
	userRepo.onUpdateProfile = func(ctx context.Context, userID int, updates map[string]any) error {
		gotUpdates = updates
		return nil
	}
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return &userDB.User{ID: 5, Username: "alice"}, nil
	}

	_, err := svc.UpdateProfile(context.Background(), "5", &domain.UpdateProfileRequest{QQNumber: "888", Username: "  "})
	require.NoError(t, err)
	_, hasUsername := gotUpdates["username"]
	require.False(t, hasUsername, "用户名为空不应写入 username")
}

func TestUpdateProfileInvalidUserID(t *testing.T) {
	svc, _, _, _, _, _, _ := newTestService(t)
	_, err := svc.UpdateProfile(context.Background(), "abc", &domain.UpdateProfileRequest{})
	require.ErrorContains(t, err, "用户ID无效")
}

func TestUpdateProfileDuplicateUsername(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onUpdateProfile = func(ctx context.Context, userID int, updates map[string]any) error {
		return gorm.ErrDuplicatedKey
	}

	_, err := svc.UpdateProfile(context.Background(), "5", &domain.UpdateProfileRequest{Username: "taken"})
	require.ErrorContains(t, err, "用户名已存在")
}

func TestUpdateProfileOtherError(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onUpdateProfile = func(ctx context.Context, userID int, updates map[string]any) error {
		return errors.New("db down")
	}

	_, err := svc.UpdateProfile(context.Background(), "5", &domain.UpdateProfileRequest{Username: "x"})
	require.ErrorContains(t, err, "更新资料失败")
}

func TestChangePasswordSuccess(t *testing.T) {
	svc, _, userRepo, sessionRepo, _, _, _ := newTestService(t)
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return &userDB.User{ID: 5, Password: strPtr(hashPwd(t, "oldpass"))}, nil
	}
	var updatedPassword string
	userRepo.onUpdatePassword = func(ctx context.Context, userID int, hashedPassword string) error {
		updatedPassword = hashedPassword
		return nil
	}
	revoked := false
	sessionRepo.onRevokeByUserID = func(ctx context.Context, userID int, revokedAt time.Time) error {
		revoked = true
		return nil
	}

	err := svc.ChangePassword(context.Background(), "5", &domain.ChangePasswordRequest{OldPassword: "oldpass", NewPassword: "newpass123"})
	require.NoError(t, err)
	require.True(t, revoked, "改密后应撤销旧会话")
	require.True(t, updatedPassword != "")
}

func TestChangePasswordInvalidUserID(t *testing.T) {
	svc, _, _, _, _, _, _ := newTestService(t)
	err := svc.ChangePassword(context.Background(), "abc", &domain.ChangePasswordRequest{})
	_ = assertAppError(t, err, apperror.ErrCodeInvalidUserID, "用户ID无效")
}

func TestChangePasswordUserNotFound(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return nil, dbutil.ErrNotFound
	}

	err := svc.ChangePassword(context.Background(), "9", &domain.ChangePasswordRequest{NewPassword: "newpass123"})
	_ = assertAppError(t, err, apperror.ErrCodeNotFound, "用户不存在")
}

func TestChangePasswordOldPasswordRequired(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return &userDB.User{ID: 5, Password: strPtr(hashPwd(t, "oldpass"))}, nil
	}

	err := svc.ChangePassword(context.Background(), "5", &domain.ChangePasswordRequest{NewPassword: "newpass123"})
	_ = assertAppError(t, err, apperror.ErrCodeMissingParam, "请输入旧密码")
}

func TestChangePasswordWrongOldPassword(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return &userDB.User{ID: 5, Password: strPtr(hashPwd(t, "oldpass"))}, nil
	}

	err := svc.ChangePassword(context.Background(), "5", &domain.ChangePasswordRequest{OldPassword: "wrong", NewPassword: "newpass123"})
	_ = assertAppError(t, err, apperror.ErrCodeInvalidParam, "旧密码错误")
}

func TestChangePasswordUserLookupDBErrorPreservesCause(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	cause := errors.New("db down")
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return nil, cause
	}

	err := svc.ChangePassword(context.Background(), "5", &domain.ChangePasswordRequest{NewPassword: "newpass123"})
	appErr := assertAppError(t, err, apperror.ErrCodeDBError, "读取用户失败")
	require.ErrorIs(t, appErr, cause)
}

func TestChangePasswordUpdateDBErrorPreservesCause(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return &userDB.User{ID: 5, Password: nil}, nil
	}
	cause := errors.New("db down")
	userRepo.onUpdatePassword = func(ctx context.Context, userID int, hashedPassword string) error {
		return cause
	}

	err := svc.ChangePassword(context.Background(), "5", &domain.ChangePasswordRequest{NewPassword: "newpass123"})
	appErr := assertAppError(t, err, apperror.ErrCodeDBError, "更新密码失败")
	require.ErrorIs(t, appErr, cause)
}

func TestChangePasswordFirstTimeWeChatUserNoOldPassword(t *testing.T) {
	svc, _, userRepo, _, _, _, _ := newTestService(t)
	// 微信自动注册用户 Password 为 nil，首次设置密码无需旧密码
	userRepo.onGetUserByID = func(ctx context.Context, id string) (*userDB.User, error) {
		return &userDB.User{ID: 5, Password: nil}, nil
	}
	userRepo.onUpdatePassword = func(ctx context.Context, userID int, hashedPassword string) error {
		return nil
	}

	err := svc.ChangePassword(context.Background(), "5", &domain.ChangePasswordRequest{NewPassword: "newpass123"})
	require.NoError(t, err)
}

func TestForgotPasswordResetSuccess(t *testing.T) {
	svc, _, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "user@example.com", "123456")
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*userDB.User, error) {
		return &userDB.User{ID: 5}, nil
	}
	userRepo.onUpdatePassword = func(ctx context.Context, userID int, hashedPassword string) error {
		return nil
	}

	err := svc.ForgotPasswordReset(context.Background(), &domain.ForgotPasswordResetRequest{
		Email: "user@example.com", VerifyCode: "123456", NewPassword: "newpass123",
	})
	require.NoError(t, err)
}

func TestForgotPasswordResetVerifyCodeFailed(t *testing.T) {
	svc, _, _, _, _, _, _ := newTestService(t)
	// 未预置验证码 → 已过期/不存在，而不是内部故障。
	err := svc.ForgotPasswordReset(context.Background(), &domain.ForgotPasswordResetRequest{
		Email: "user@example.com", VerifyCode: "000000", NewPassword: "newpass123",
	})
	_ = assertAppError(t, err, apperror.ErrCodeVerifyCodeExpired, "验证码已过期")
}

func TestForgotPasswordResetUnregistered(t *testing.T) {
	svc, _, userRepo, _, _, _, kvRepo := newTestService(t)
	storeEmailCode(t, kvRepo, "ghost@example.com", "123456")
	userRepo.onGetUserByEmail = func(ctx context.Context, email string) (*userDB.User, error) {
		return nil, dbutil.ErrNotFound
	}

	err := svc.ForgotPasswordReset(context.Background(), &domain.ForgotPasswordResetRequest{
		Email: "ghost@example.com", VerifyCode: "123456", NewPassword: "newpass123",
	})
	_ = assertAppError(t, err, apperror.ErrCodeNotFound, "该邮箱未注册")
}

func assertAppError(t *testing.T, err error, code apperror.ErrorCode, message string) *apperror.AppError {
	t.Helper()
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, code, appErr.Code)
	require.Equal(t, message, appErr.Message)
	return appErr
}
