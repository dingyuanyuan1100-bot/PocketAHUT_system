package mail

import (
	"errors"

	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/response"
)

// Handler 邮箱验证码 HTTP 处理器
type Handler struct {
	svc *Service
}

// NewHandler 创建邮箱验证码处理器
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// SendCode 向当前登录用户的绑定邮箱发送验证码
func (h *Handler) SendCode(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	if h == nil || h.svc == nil {
		response.Fail(c, 500, "邮箱验证码服务未初始化")
		return
	}

	if err := h.svc.SendVerificationCode(c.Request.Context(), userID); err != nil {
		switch {
		case errors.Is(err, ErrUserEmailNotBound):
			response.Fail(c, 400, err.Error())
		case errors.Is(err, ErrVerificationCodeRateLimit):
			response.Fail(c, 429, err.Error())
		case errors.Is(err, ErrVerificationStoreDisabled):
			response.Fail(c, 503, err.Error())
		default:
			response.Fail(c, 500, err.Error())
		}
		return
	}

	response.Success(c, "验证码发送成功")
}

// SendCodeToEmail 向指定邮箱发送验证码（注册/忘记密码等未登录场景）
func (h *Handler) SendCodeToEmail(c *gin.Context) {
	if h == nil || h.svc == nil {
		response.Fail(c, 500, "邮箱验证码服务未初始化")
		return
	}

	var req SendToEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	if err := h.svc.SendVerificationCodeToEmail(c.Request.Context(), req.Email); err != nil {
		switch {
		case errors.Is(err, ErrVerificationEmailRequired):
			response.Fail(c, 400, err.Error())
		case errors.Is(err, ErrVerificationCodeRateLimit):
			response.Fail(c, 429, err.Error())
		case errors.Is(err, ErrVerificationStoreDisabled):
			response.Fail(c, 503, err.Error())
		default:
			response.Fail(c, 500, err.Error())
		}
		return
	}

	response.Success(c, "验证码发送成功")
}
