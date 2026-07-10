package controller

import (
	"errors"

	"github.com/domye/campus/common"
	"github.com/domye/campus/service"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	verifySvc *service.VerificationMailService
}

func NewAuthHandler(verifySvc *service.VerificationMailService) *AuthHandler {
	return &AuthHandler{verifySvc: verifySvc}
}

// ForgotPasswordSendCode godoc
// @Summary 忘记密码 - 发送验证码到邮箱
// @Description 根据邮箱查找用户并发送验证码（不论邮箱是否存在均返回成功，防止邮箱枚举）
// @Tags 认证
// @Param request body types.ForgotPasswordSendCodeRequest true "邮箱"
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 429 {object} common.Response "请求过于频繁"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /auth/password/reset/send-code [post]
func (h *AuthHandler) ForgotPasswordSendCode(c *gin.Context) {
	var req types.ForgotPasswordSendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	// 不论邮箱是否注册，均返回成功，防止枚举用户邮箱
	user, err := userDB.GetUserByEmail(c.Request.Context(), req.Email)
	if err == nil && user != nil {
		// 用户存在，发送验证码
		if sendErr := h.verifySvc.SendVerificationCodeToEmail(c.Request.Context(), req.Email); sendErr != nil {
			switch {
			case errors.Is(sendErr, service.ErrVerificationCodeRateLimit):
				common.FailWithError(c, types.NewAppError(types.ErrCodeSendTooFrequent, sendErr.Error()))
				return
			case errors.Is(sendErr, service.ErrVerificationStoreDisabled):
				common.FailWithError(c, types.NewAppError(types.ErrCodeInternal, sendErr.Error()))
				return
			default:
				common.FailWithError(c, types.WrapAppError(types.ErrCodeInternal, "验证码发送失败", sendErr))
				return
			}
		}
	}

	common.Success(c, "验证码已发送，请检查邮箱")
}

// ForgotPasswordReset godoc
// @Summary 忘记密码 - 重置密码
// @Description 通过邮箱验证码重置密码
// @Tags 认证
// @Param request body types.ForgotPasswordResetRequest true "重置信息"
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "参数错误或验证失败"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /auth/password/reset [post]
func (h *AuthHandler) ForgotPasswordReset(c *gin.Context) {
	var req types.ForgotPasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := service.ForgotPasswordReset(c.Request.Context(), req.Email, req.VerifyCode, req.NewPassword); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}

	common.Success(c, "密码重置成功")
}
