package application

import "github.com/domye/campus/types"

// Domain-specific type aliases for the user domain.
// These re-export the canonical types from the shared types package
// so that internal/user/ owns its type surface.

// ---------- 请求/响应 ----------

type (
	RegisterRequest         = types.RegisterRequest
	LoginRequest            = types.LoginRequest
	LoginResponse           = types.LoginResponse
	RefreshTokenRequest     = types.RefreshTokenRequest
	RefreshTokenResponse    = types.RefreshTokenResponse
	LogoutRequest           = types.LogoutRequest
	UserVO                  = types.UserVO
	BindRequest             = types.BindRequest
	UnbindRequest           = types.UnbindRequest
	CheckBindStatusRequest  = types.CheckBindStatusRequest
	WeChatLoginRequest      = types.WeChatLoginRequest
	WeChatLoginResponse     = types.WeChatLoginResponse
	UpdateProfileRequest    = types.UpdateProfileRequest
	ChangePasswordRequest   = types.ChangePasswordRequest
	BindEmailRequest        = types.BindEmailRequest
	ForgotPasswordResetRequest = types.ForgotPasswordResetRequest
)
