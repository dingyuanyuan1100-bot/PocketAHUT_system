package interfaces

import (
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	userApp "github.com/domye/campus/internal/user/application"
	"github.com/gin-gonic/gin"
)

// ---------- 用户注册/登录 ----------

// EmailLogin godoc
// @Summary 邮箱验证码登录
// @Description 通过邮箱验证码登录，无需密码
// @Tags 用户
// @Param request body userApp.EmailLoginRequest true "登录信息"
// @Success 200 {object} response.Response{data=userApp.LoginResponse}
// @Failure 400 {object} response.Response "参数错误或登录失败"
// @Router /user/email/login [post]
func (h *Handler) EmailLogin(c *gin.Context) {
	var req userApp.EmailLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	resp, err := h.svc.EmailLogin(c.Request.Context(), &req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeLoginFailed, err.Error()))
		return
	}

	response.Success(c, resp)
}

// Register godoc
// @Summary 用户注册
// @Description 注册新用户账号
// @Tags 用户
// @Param request body userApp.RegisterRequest true "注册信息"
// @Success 200 {object} response.Response{data=userApp.UserVO}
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
// @Success 200 {object} response.Response{data=userApp.LoginResponse}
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
// @Success 200 {object} response.Response{data=userApp.RefreshTokenResponse}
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
