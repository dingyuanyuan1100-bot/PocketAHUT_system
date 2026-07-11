package types

import "github.com/domye/campus/internal/user/domain"

// ========== 请求/响应结构体（别名 → internal/user/domain） ==========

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
)
