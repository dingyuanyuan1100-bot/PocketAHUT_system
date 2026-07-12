package interfaces

import (
	"errors"

	dormApp "github.com/domye/campus/internal/dorm/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/internal/mail"
	userDomain "github.com/domye/campus/internal/user/domain"
	userApp "github.com/domye/campus/internal/user/application"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/constants"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// Handler 用户领域 HTTP 处理器，合并原 user_controller / auth_controller / email_verify_controller 的全部路由处理。
type Handler struct {
	svc       *userApp.Service
	mailSvc   *mail.Service
	dormSvc   *dormApp.Service
	jwxtSvc   *jwxtApp.Service
	vpnCasSvc *vpncasApp.Service
}

// NewHandler 创建用户领域 HTTP 处理器。
func NewHandler(svc *userApp.Service, mailSvc *mail.Service, dormSvc *dormApp.Service, jwxtSvc *jwxtApp.Service, vpnCasSvc *vpncasApp.Service) *Handler {
	return &Handler{
		svc:       svc,
		mailSvc:   mailSvc,
		dormSvc:   dormSvc,
		jwxtSvc:   jwxtSvc,
		vpnCasSvc: vpnCasSvc,
	}
}

// ========================
// 用户注册/登录
// ========================

// Register godoc
// @Summary 用户注册
// @Description 注册新用户账号
// @Tags 用户
// @Param request body userApp.RegisterRequest true "注册信息"
// @Success 200 {object} response.Response{data=UserVO}
// @Failure 400 {object} response.Response "参数错误"
// @Router /user/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req userApp.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	user, err := h.svc.Register(c.Request.Context(), &req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}

	response.Success(c, user)
}

// Login godoc
// @Summary 用户登录
// @Description 用户登录获取 token
// @Tags 用户
// @Param request body userApp.LoginRequest true "登录信息"
// @Success 200 {object} response.Response{data=LoginResponse}
// @Failure 400 {object} response.Response "参数错误或登录失败"
// @Router /user/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req userApp.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	resp, err := h.svc.Login(c.Request.Context(), &req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeLoginFailed, err.Error()))
		return
	}

	response.Success(c, resp)
}

// RefreshToken godoc
// @Summary 刷新登录 token
// @Description 使用 refresh_token 换取新的 token 和 refresh_token
// @Tags 用户
// @Param request body userApp.RefreshTokenRequest true "刷新 token 信息"
// @Success 200 {object} response.Response{data=RefreshTokenResponse}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "refresh token 无效或已过期"
// @Router /user/token/refresh [post]
func (h *Handler) RefreshToken(c *gin.Context) {
	var req userApp.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	resp, err := h.svc.RefreshToken(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeTokenInvalid, err.Error()))
		return
	}

	response.Success(c, resp)
}

// WeChatLogin godoc
// @Summary 微信登录
// @Description 通过微信小程序 code 自动登录
// @Tags 用户
// @Param request body userApp.WeChatLoginRequest true "微信登录信息"
// @Success 200 {object} response.Response{data=WeChatLoginResponse}
// @Failure 400 {object} response.Response "参数错误或登录失败"
// @Router /user/wechat/login [post]
func (h *Handler) WeChatLogin(c *gin.Context) {
	var req userApp.WeChatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	resp, err := h.svc.WeChatLogin(c.Request.Context(), req.Code, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}

	response.Success(c, resp)
}

// WeChatBind godoc
// @Summary 绑定微信
// @Description 已有用户绑定微信账号
// @Tags 用户
// @Security BearerAuth
// @Param request body userApp.WeChatLoginRequest true "微信登录信息"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误或绑定失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/wechat/bind [post]
func (h *Handler) WeChatBind(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	var req userApp.WeChatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := h.svc.BindWeChat(c.Request.Context(), userID, req.Code); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "绑定失败: "+err.Error()))
		return
	}

	response.Success(c, "绑定成功")
}

// Logout godoc
// @Summary 用户退出登录
// @Description 用户退出登录，传入 refresh_token 时服务端会撤销当前刷新凭证
// @Tags 用户
// @Param request body userApp.LogoutRequest false "退出登录信息"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误"
// @Router /user/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	var req userApp.LogoutRequest
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
			return
		}
	}
	if err := h.svc.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}
	response.Success(c, "退出成功")
}

// ========================
// 用户信息/资料
// ========================

// GetUserInfo godoc
// @Summary 获取用户信息
// @Description 获取当前登录用户的详细信息
// @Tags 用户
// @Security BearerAuth
// @Success 200 {object} response.Response{data=UserVO}
// @Failure 401 {object} response.Response "未登录"
// @Failure 500 {object} response.Response "服务器错误"
// @Router /user/info [get]
func (h *Handler) GetUserInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	user, err := h.svc.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "获取用户失败: "+err.Error(), err))
		return
	}

	response.Success(c, user)
}

// UpdateProfile godoc
// @Summary 更新用户资料
// @Description 更新当前登录用户的个人资料（如QQ号）
// @Tags 用户
// @Security BearerAuth
// @Param request body userApp.UpdateProfileRequest true "用户资料"
// @Success 200 {object} response.Response{data=UserVO}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/profile [put]
func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	var req userApp.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	user, err := h.svc.UpdateProfile(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}

	response.Success(c, user)
}

// ChangePassword godoc
// @Summary 修改密码
// @Description 修改登录密码，微信用户首次设置密码可不传 old_password
// @Tags 用户
// @Security BearerAuth
// @Param request body userApp.ChangePasswordRequest true "密码信息"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误或修改失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/password [put]
func (h *Handler) ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	var req userApp.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := h.svc.ChangePassword(c.Request.Context(), userID, &req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}

	response.Success(c, "密码修改成功")
}

// ========================
// 邮箱绑定与验证
// ========================

// BindEmail godoc
// @Summary 绑定邮箱
// @Description 验证邮箱验证码后绑定邮箱到当前账号
// @Tags 用户
// @Security BearerAuth
// @Param request body userApp.BindEmailRequest true "绑定信息"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误或绑定失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/email/bind [post]
func (h *Handler) BindEmail(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	var req userApp.BindEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := h.svc.BindEmail(c.Request.Context(), userID, req.Email, req.VerifyCode); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}

	response.Success(c, "邮箱绑定成功")
}

// SendCode godoc
// @Summary 发送当前用户邮箱验证码
// @Description 向当前登录用户已绑定邮箱发送验证码
// @Tags 邮箱验证
// @Security BearerAuth
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "邮箱未绑定"
// @Failure 401 {object} response.Response "未登录"
// @Failure 429 {object} response.Response "请求过于频繁"
// @Failure 500 {object} response.Response "服务器错误"
// @Failure 503 {object} response.Response "服务不可用"
// @Router /user/email-verification-codes [post]
func (h *Handler) SendCode(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	if h.mailSvc == nil {
		response.Fail(c, 500, "邮箱验证码服务未初始化")
		return
	}

	if err := h.mailSvc.SendVerificationCode(c.Request.Context(), userID); err != nil {
		switch {
		case errors.Is(err, mail.ErrUserEmailNotBound):
			response.Fail(c, 400, err.Error())
		case errors.Is(err, mail.ErrVerificationCodeRateLimit):
			response.Fail(c, 429, err.Error())
		case errors.Is(err, mail.ErrVerificationStoreDisabled):
			response.Fail(c, 503, err.Error())
		default:
			response.Fail(c, 500, err.Error())
		}
		return
	}

	response.Success(c, "验证码发送成功")
}

// SendCodeToEmail godoc
// @Summary 向指定邮箱发送验证码
// @Description 向未注册或待注册的邮箱地址直接发送验证码，供注册流程内部校验使用
// @Tags 邮箱验证
// @Param request body userDomain.EmailVerifySendToEmailRequest true "目标邮箱"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 429 {object} response.Response "请求过于频繁"
// @Failure 500 {object} response.Response "服务器错误"
// @Failure 503 {object} response.Response "服务不可用"
// @Router /auth/email-verification-codes [post]
func (h *Handler) SendCodeToEmail(c *gin.Context) {
	if h.mailSvc == nil {
		response.Fail(c, 500, "邮箱验证码服务未初始化")
		return
	}

	var req userDomain.EmailVerifySendToEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	if err := h.mailSvc.SendVerificationCodeToEmail(c.Request.Context(), req.Email); err != nil {
		switch {
		case errors.Is(err, mail.ErrVerificationEmailRequired):
			response.Fail(c, 400, err.Error())
		case errors.Is(err, mail.ErrVerificationCodeRateLimit):
			response.Fail(c, 429, err.Error())
		case errors.Is(err, mail.ErrVerificationStoreDisabled):
			response.Fail(c, 503, err.Error())
		default:
			response.Fail(c, 500, err.Error())
		}
		return
	}

	response.Success(c, "验证码发送成功")
}

// ========================
// 系统绑定（宿舍/教务/VPN）
// ========================

// SysBind godoc
// @Summary 绑定系统
// @Description 绑定第三方系统账号
// @Tags 用户
// @Security BearerAuth
// @Param request body userApp.BindRequest true "绑定信息"
// @Success 200 {object} response.Response{data=dormDomain.DormBindResponse}
// @Failure 400 {object} response.Response "参数错误或绑定失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/sys/bind [post]
func (h *Handler) SysBind(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req userApp.BindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	switch req.SysCode {
	case constants.DormSysCode:
		if h.dormSvc == nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "宿舍服务未初始化"))
			return
		}
		appResult, appErr := h.dormSvc.BindDorm(c.Request.Context(), userID, req.Account, req.Password)
		if appErr != nil {
			response.FailWithError(c, appErr)
			return
		}
		response.Success(c, appResult)

	case constants.JwxtSysCode:
		if h.jwxtSvc == nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "教务服务未初始化"))
			return
		}
		result, err := h.jwxtSvc.BindJwxt(c.Request.Context(), userID, req.Account, req.Password)
		if err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBindFailed, "绑定失败: "+err.Error()))
			return
		}
		response.Success(c, result)

	case constants.VpnCasSysCode:
		if h.vpnCasSvc == nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "VPN服务未初始化"))
			return
		}
		appResult, appErr := h.vpnCasSvc.Bind(c.Request.Context(), userID, req.Account, req.Password)
		if appErr != nil {
			response.FailWithError(c, appErr)
			return
		}
		response.Success(c, appResult)

	default:
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "不支持的系统类型"))
	}
}

// SysList godoc
// @Summary 获取系统列表
// @Description 获取用户已绑定的系统列表
// @Tags 用户
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=object}
// @Failure 401 {object} response.Response "未登录"
// @Failure 500 {object} response.Response "服务器错误"
// @Router /user/sys/list [get]
func (h *Handler) SysList(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	data, err := h.svc.ListSysBinds(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "获取系统列表失败: "+err.Error(), err))
		return
	}

	response.Success(c, data)
}

// SysStatus godoc
// @Summary 获取系统状态
// @Description 获取指定系统的绑定状态
// @Tags 用户
// @Security BearerAuth
// @Param sys_code query string true "系统代码"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/sys/status [get]
func (h *Handler) SysStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	var req userApp.CheckBindStatusRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	err := h.svc.CheckBindStatus(c.Request.Context(), userID, req.SysCode)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotBound, "获取绑定状态失败: "+err.Error()))
		return
	}
	response.Success(c, "绑定成功")
}

// SysUnbind godoc
// @Summary 系统解绑
// @Description 解绑第三方系统账号
// @Tags 用户
// @Security BearerAuth
// @Param request body userApp.UnbindRequest true "解绑信息"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误或解绑失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/sys/unbind [post]
func (h *Handler) SysUnbind(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	var req userApp.UnbindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := h.svc.DeleteSysBind(c.Request.Context(), userID, req.SysCode); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "解绑失败: "+err.Error()))
		return
	}

	response.Success(c, "解绑成功")
}

// ========================
// 身份认证（忘记密码）
// ========================

// ForgotPasswordSendCode godoc
// @Summary 忘记密码 - 发送验证码到邮箱
// @Description 根据邮箱查找用户并发送验证码（不论邮箱是否存在均返回成功，防止邮箱枚举）
// @Tags 认证
// @Param request body userDomain.ForgotPasswordSendCodeRequest true "邮箱"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 429 {object} response.Response "请求过于频繁"
// @Failure 500 {object} response.Response "服务器错误"
// @Router /auth/password/reset/send-code [post]
func (h *Handler) ForgotPasswordSendCode(c *gin.Context) {
	var req userDomain.ForgotPasswordSendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	// 委托给 Service，Service 内部处理邮箱枚举防护
	if err := h.svc.RequestPasswordReset(c.Request.Context(), req.Email); err != nil {
		// RequestPasswordReset 仅在 mailSvc 返回非限流、非配置类错误时返回 error
		if errors.Is(err, mail.ErrVerificationCodeRateLimit) {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeSendTooFrequent, err.Error()))
			return
		}
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "验证码发送失败", err))
		return
	}

	response.Success(c, "验证码已发送，请检查邮箱")
}

// ForgotPasswordReset godoc
// @Summary 忘记密码 - 重置密码
// @Description 通过邮箱验证码重置密码
// @Tags 认证
// @Param request body userApp.ForgotPasswordResetRequest true "重置信息"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误或验证失败"
// @Failure 500 {object} response.Response "服务器错误"
// @Router /auth/password/reset [post]
func (h *Handler) ForgotPasswordReset(c *gin.Context) {
	var req userApp.ForgotPasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := h.svc.ForgotPasswordReset(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}

	response.Success(c, "密码重置成功")
}
