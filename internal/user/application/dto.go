package application

import (
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/types"
)

// ---------- 领域类型别名 ----------

type (
	RegisterRequest         = domain.RegisterRequest
	LoginRequest            = domain.LoginRequest
	LoginResponse           = domain.LoginResponse
	RefreshTokenRequest     = domain.RefreshTokenRequest
	RefreshTokenResponse    = domain.RefreshTokenResponse
	LogoutRequest           = domain.LogoutRequest
	UserVO                  = domain.UserVO
	BindRequest             = domain.BindRequest
	UnbindRequest           = domain.UnbindRequest
	CheckBindStatusRequest  = domain.CheckBindStatusRequest
	WeChatLoginRequest      = domain.WeChatLoginRequest
	WeChatLoginResponse     = domain.WeChatLoginResponse
	UpdateProfileRequest    = domain.UpdateProfileRequest
	ChangePasswordRequest   = domain.ChangePasswordRequest
	BindEmailRequest        = types.BindEmailRequest
	ForgotPasswordResetRequest = types.ForgotPasswordResetRequest
)
