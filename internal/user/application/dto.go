package application

import (
	"github.com/domye/campus/internal/user/domain"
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
	VpnToggleRequest        = domain.VpnToggleRequest
	CheckBindStatusRequest  = domain.CheckBindStatusRequest
	EmailLoginRequest        = domain.EmailLoginRequest
	WeChatLoginRequest       = domain.WeChatLoginRequest
	WeChatLoginResponse      = domain.WeChatLoginResponse
	UpdateProfileRequest    = domain.UpdateProfileRequest
	ChangePasswordRequest   = domain.ChangePasswordRequest
	BindEmailRequest        = domain.BindEmailRequest
	ForgotPasswordResetRequest = domain.ForgotPasswordResetRequest
)
