package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	userApp "github.com/domye/campus/internal/user/application"
	"github.com/gin-gonic/gin"
)

// ---------- 微信登录/绑定 ----------

// WeChatLogin godoc
// @Summary 微信登录
// @Description 通过微信小程序 code 自动登录
// @Tags 用户
// @Param request body userApp.WeChatLoginRequest true "微信登录信息"
// @Success 200 {object} response.Response{data=userApp.WeChatLoginResponse}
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

// ---------- 用户信息/资料 ----------

// GetUserInfo godoc
// @Summary 获取用户信息
// @Description 获取当前登录用户的详细信息
// @Tags 用户
// @Security BearerAuth
// @Success 200 {object} response.Response{data=userApp.UserVO}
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
// @Success 200 {object} response.Response{data=userApp.UserVO}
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
