package interfaces

import (
	"context"

	"github.com/domye/campus/internal/user/domain"
	userDB "github.com/domye/campus/storage/database/user"
)

// service 用户业务服务的消费方接口。
type service interface {
	Register(ctx context.Context, req *domain.RegisterRequest, ip, userAgent string) (*domain.UserVO, error)
	Login(ctx context.Context, req *domain.LoginRequest, ip, userAgent string) (*domain.LoginResponse, error)
	EmailLogin(ctx context.Context, req *domain.EmailLoginRequest, ip, userAgent string) (*domain.LoginResponse, error)
	WeChatLogin(ctx context.Context, code, ip, userAgent string) (*domain.WeChatLoginResponse, error)
	Logout(ctx context.Context, refreshToken string) error
	RefreshToken(ctx context.Context, req *domain.RefreshTokenRequest) (*domain.RefreshTokenResponse, error)
	GetUserByID(ctx context.Context, userID string) (*domain.UserVO, error)
	UpdateProfile(ctx context.Context, userID string, req *domain.UpdateProfileRequest) (*domain.UserVO, error)
	ChangePassword(ctx context.Context, userID string, req *domain.ChangePasswordRequest) error
	ForgotPasswordReset(ctx context.Context, req *domain.ForgotPasswordResetRequest) error
	BindWeChat(ctx context.Context, userID string, code string) error
	BindEmail(ctx context.Context, userID string, email, code string) error
	RequestPasswordReset(ctx context.Context, email string) error
	ListSysBinds(ctx context.Context, userID string) ([]userDB.SysUserVO, error)
	DeleteSysBind(ctx context.Context, userID string, sysCode string) error
	CheckBindStatus(ctx context.Context, userID, sysCode string) error
	ToggleVpnEnabled(ctx context.Context, userID string, enabled bool) error
}
