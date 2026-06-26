package controller

import (
	"errors"

	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type EmailVerifyHandler struct {
	svc *service.VerificationMailService
}

func NewEmailVerifyHandler(svc *service.VerificationMailService) *EmailVerifyHandler {
	return &EmailVerifyHandler{svc: svc}
}

// SendCode godoc
// @Summary 发送当前用户邮箱验证码
// @Description 向当前登录用户已绑定邮箱发送验证码
// @Tags 邮箱验证
// @Security BearerAuth
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "邮箱未绑定"
// @Failure 401 {object} common.Response "未登录"
// @Failure 429 {object} common.Response "请求过于频繁"
// @Failure 500 {object} common.Response "服务器错误"
// @Failure 503 {object} common.Response "服务不可用"
// @Router /user/email-verification-codes [post]
func (h *EmailVerifyHandler) SendCode(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	if h == nil || h.svc == nil {
		common.Fail(c, 500, "邮箱验证码服务未初始化")
		return
	}

	if err := h.svc.SendVerificationCode(c.Request.Context(), userID); err != nil {
		switch {
		case errors.Is(err, service.ErrUserEmailNotBound):
			common.Fail(c, 400, err.Error())
		case errors.Is(err, service.ErrVerificationCodeRateLimit):
			common.Fail(c, 429, err.Error())
		case errors.Is(err, service.ErrVerificationStoreDisabled):
			common.Fail(c, 503, err.Error())
		default:
			common.Fail(c, 500, err.Error())
		}
		return
	}

	common.Success(c, "验证码发送成功")
}

// SendCodeToEmail godoc
// @Summary 向指定邮箱发送验证码
// @Description 向未注册或待注册的邮箱地址直接发送验证码，供注册流程内部校验使用
// @Tags 邮箱验证
// @Param request body types.EmailVerifySendToEmailRequest true "目标邮箱"
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 429 {object} common.Response "请求过于频繁"
// @Failure 500 {object} common.Response "服务器错误"
// @Failure 503 {object} common.Response "服务不可用"
// @Router /auth/email-verification-codes [post]
func (h *EmailVerifyHandler) SendCodeToEmail(c *gin.Context) {
	if h == nil || h.svc == nil {
		common.Fail(c, 500, "邮箱验证码服务未初始化")
		return
	}

	var req types.EmailVerifySendToEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	if err := h.svc.SendVerificationCodeToEmail(c.Request.Context(), req.Email); err != nil {
		switch {
		case errors.Is(err, service.ErrVerificationEmailRequired):
			common.Fail(c, 400, err.Error())
		case errors.Is(err, service.ErrVerificationCodeRateLimit):
			common.Fail(c, 429, err.Error())
		case errors.Is(err, service.ErrVerificationStoreDisabled):
			common.Fail(c, 503, err.Error())
		default:
			common.Fail(c, 500, err.Error())
		}
		return
	}

	common.Success(c, "验证码发送成功")
}
