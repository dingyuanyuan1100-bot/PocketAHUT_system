package interfaces

import (
	"errors"

	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	userApp "github.com/domye/campus/internal/user/application"
	userDomain "github.com/domye/campus/internal/user/domain"
	"github.com/gin-gonic/gin"
)

// ---------- 邮箱绑定 ----------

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
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "邮箱验证码服务未初始化"))
		return
	}

	if err := h.mailSvc.SendVerificationCode(c.Request.Context(), userID); err != nil {
		switch {
		case errors.Is(err, mail.ErrUserEmailNotBound):
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotBound, err.Error()))
		case errors.Is(err, mail.ErrVerificationCodeRateLimit):
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeSendTooFrequent, err.Error()))
		case errors.Is(err, mail.ErrVerificationStoreDisabled):
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, err.Error()))
		default:
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, err.Error()))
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
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "邮箱验证码服务未初始化"))
		return
	}

	var req userDomain.EmailVerifySendToEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := h.mailSvc.SendVerificationCodeToEmail(c.Request.Context(), req.Email); err != nil {
		switch {
		case errors.Is(err, mail.ErrVerificationEmailRequired):
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, err.Error()))
		case errors.Is(err, mail.ErrVerificationCodeRateLimit):
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeSendTooFrequent, err.Error()))
		case errors.Is(err, mail.ErrVerificationStoreDisabled):
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, err.Error()))
		default:
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, err.Error()))
		}
		return
	}

	response.Success(c, "验证码发送成功")
}

// ---------- 身份认证（忘记密码） ----------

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
