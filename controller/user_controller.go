package controller

import (
	"strconv"

	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	dormService   *service.DormService
	jwxtService   *service.JwxtService
	vpnCasService *service.VpnCasService
}

func NewUserHandler(dormService *service.DormService, jwxtService *service.JwxtService, vpnCasService *service.VpnCasService) *UserHandler {
	return &UserHandler{
		dormService:   dormService,
		jwxtService:   jwxtService,
		vpnCasService: vpnCasService,
	}
}

// Register godoc
// @Summary 用户注册
// @Description 注册新用户账号
// @Tags 用户
// @Param request body types.RegisterRequest true "注册信息"
// @Success 200 {object} common.Response{data=types.UserVO}
// @Failure 400 {object} common.Response "参数错误"
// @Router /user/register [post]
func Register(c *gin.Context) {
	var req types.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	user, err := service.Register(c.Request.Context(), &req)
	if err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}

	service.Rec.RecordLogin(&service.LoginParams{
		UserID:    strconv.Itoa(user.ID),
		Username:  user.Username,
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		LoginType: service.LoginTypeRegister,
		Success:   1,
	})

	common.Success(c, user)
}

// Login godoc
// @Summary 用户登录
// @Description 用户登录获取 token
// @Tags 用户
// @Param request body types.LoginRequest true "登录信息"
// @Success 200 {object} common.Response{data=types.LoginResponse}
// @Failure 400 {object} common.Response "参数错误或登录失败"
// @Router /user/login [post]
func Login(c *gin.Context) {
	var req types.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	resp, err := service.Login(c.Request.Context(), &req)
	if err != nil {
		service.Rec.RecordLogin(&service.LoginParams{
			Username:   req.Username,
			IP:         c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			LoginType:  service.LoginTypePassword,
			Success:    0,
			FailReason: err.Error(),
		})
		common.FailWithError(c, types.NewAppError(types.ErrCodeLoginFailed, err.Error()))
		return
	}

	service.Rec.RecordLogin(&service.LoginParams{
		UserID:    strconv.Itoa(resp.UserInfo.ID),
		Username:  resp.UserInfo.Username,
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		LoginType: service.LoginTypePassword,
		Success:   1,
	})

	common.Success(c, resp)
}

// RefreshToken godoc
// @Summary 刷新登录 token
// @Description 使用 refresh_token 换取新的 token 和 refresh_token
// @Tags 用户
// @Param request body types.RefreshTokenRequest true "刷新 token 信息"
// @Success 200 {object} common.Response{data=types.RefreshTokenResponse}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 401 {object} common.Response "refresh token 无效或已过期"
// @Router /user/token/refresh [post]
func RefreshToken(c *gin.Context) {
	var req types.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	resp, err := service.RefreshToken(c.Request.Context(), &req)
	if err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeTokenInvalid, err.Error()))
		return
	}

	common.Success(c, resp)
}

// WeChatLogin godoc
// @Summary 微信登录
// @Description 通过微信小程序 code 自动登录
// @Tags 用户
// @Param request body types.WeChatLoginRequest true "微信登录信息"
// @Success 200 {object} common.Response{data=types.WeChatLoginResponse}
// @Failure 400 {object} common.Response "参数错误或登录失败"
// @Router /user/wechat/login [post]
func WeChatLogin(c *gin.Context) {
	var req types.WeChatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	resp, err := service.WeChatLogin(c.Request.Context(), req.Code)
	if err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}

	loginType := service.LoginTypePassword
	if resp.IsNew {
		loginType = service.LoginTypeRegister
	}
	service.Rec.RecordLogin(&service.LoginParams{
		UserID:    strconv.Itoa(resp.UserInfo.ID),
		Username:  resp.UserInfo.Username,
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		LoginType: loginType,
		Success:   1,
	})

	common.Success(c, resp)
}

// WeChatBind godoc
// @Summary 绑定微信
// @Description 已有用户绑定微信账号
// @Tags 用户
// @Security BearerAuth
// @Param request body types.WeChatLoginRequest true "微信登录信息"
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "参数错误或绑定失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /user/wechat/bind [post]
func WeChatBind(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.WeChatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := service.BindWeChat(c.Request.Context(), userID, req.Code); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, "绑定失败: "+err.Error()))
		return
	}

	common.Success(c, "绑定成功")
}

// Logout godoc
// @Summary 用户退出登录
// @Description 用户退出登录，传入 refresh_token 时服务端会撤销当前刷新凭证
// @Tags 用户
// @Param request body types.LogoutRequest false "退出登录信息"
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "参数错误"
// @Router /user/logout [post]
func Logout(c *gin.Context) {
	var req types.LogoutRequest
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
			return
		}
	}
	if err := service.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}
	common.Success(c, "退出成功")
}

// UpdateProfile godoc
// @Summary 更新用户资料
// @Description 更新当前登录用户的个人资料（如QQ号）
// @Tags 用户
// @Security BearerAuth
// @Param request body types.UpdateProfileRequest true "用户资料"
// @Success 200 {object} common.Response{data=types.UserVO}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 401 {object} common.Response "未登录"
// @Router /user/profile [put]
func UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	user, err := service.UpdateProfile(c.Request.Context(), userID, &req)
	if err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}

	common.Success(c, user)
}

// ChangePassword godoc
// @Summary 修改密码
// @Description 修改登录密码，微信用户首次设置密码可不传 old_password
// @Tags 用户
// @Security BearerAuth
// @Param request body types.ChangePasswordRequest true "密码信息"
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "参数错误或修改失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /user/password [put]
func ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := service.ChangePassword(c.Request.Context(), userID, &req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}

	common.Success(c, "密码修改成功")
}

// GetUserInfo godoc
// @Summary 获取用户信息
// @Description 获取当前登录用户的详细信息
// @Tags 用户
// @Security BearerAuth
// @Success 200 {object} common.Response{data=types.UserVO}
// @Failure 401 {object} common.Response "未登录"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /user/info [get]
func GetUserInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	user, err := service.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		common.FailWithError(c, types.WrapAppError(types.ErrCodeDBError, "获取用户失败: "+err.Error(), err))
		return
	}

	common.Success(c, user)
}

// SysBind godoc
// @Summary 绑定系统
// @Description 绑定第三方系统账号
// @Tags 用户
// @Security BearerAuth
// @Param request body types.BindRequest true "绑定信息"
// @Success 200 {object} common.Response{data=types.DormBindResponse}
// @Failure 400 {object} common.Response "参数错误或绑定失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /user/sys/bind [post]
func (h *UserHandler) SysBind(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req types.BindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	sysCode := req.SysCode

	switch sysCode {
	case common.DormSysCode:
		appResult, appErr := h.dormService.BindDorm(c.Request.Context(), userID, req.Account, req.Password)
		if appErr != nil {
			common.FailWithError(c, appErr)
			return
		}
		common.Success(c, appResult)

	case common.JwxtSysCode:
		result, err := h.jwxtService.BindJwxt(c.Request.Context(), userID, req.Account, req.Password)
		if err != nil {
			common.FailWithError(c, types.NewAppError(types.ErrCodeBindFailed, "绑定失败: "+err.Error()))
			return
		}
		common.Success(c, result)

	case common.VpnCasSysCode:
		appResult, appErr := h.vpnCasService.BindVpnCas(c.Request.Context(), userID, req.Account, req.Password)
		if appErr != nil {
			common.FailWithError(c, appErr)
			return
		}
		common.Success(c, appResult)

	default:
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "不支持的系统类型"))
	}
}

// SysList godoc
// @Summary 获取系统列表
// @Description 获取用户已绑定的系统列表
// @Tags 用户
// @Produce json
// @Security BearerAuth
// @Success 200 {object} common.Response{data=object}
// @Failure 401 {object} common.Response "未登录"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /user/sys/list [get]
func SysList(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	data, err := service.ListSysBinds(c.Request.Context(), userID)
	if err != nil {
		common.FailWithError(c, types.WrapAppError(types.ErrCodeDBError, "获取系统列表失败: "+err.Error(), err))
		return
	}

	common.Success(c, data)
}

// SysStatus godoc
// @Summary 获取系统状态
// @Description 获取指定系统的绑定状态
// @Tags 用户
// @Security BearerAuth
// @Param sys_code query string true "系统代码"
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 401 {object} common.Response "未登录"
// @Router /user/sys/status [get]
func SysStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.CheckBindStatusRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	err := service.CheckBindStatus(c.Request.Context(), userID, req.SysCode)
	if err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeNotBound, "获取绑定状态失败: "+err.Error()))
		return
	}
	common.Success(c, "绑定成功")
}

// BindEmail godoc
// @Summary 绑定邮箱
// @Description 验证邮箱验证码后绑定邮箱到当前账号
// @Tags 用户
// @Security BearerAuth
// @Param request body types.BindEmailRequest true "绑定信息"
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "参数错误或绑定失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /user/email/bind [post]
func BindEmail(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.BindEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := service.BindEmail(c.Request.Context(), userID, req.Email, req.VerifyCode); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}

	common.Success(c, "邮箱绑定成功")
}

// SysUnbind godoc
// @Summary 系统解绑
// @Description 解绑第三方系统账号
// @Tags 用户
// @Security BearerAuth
// @Param request body types.UnbindRequest true "解绑信息"
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "参数错误或解绑失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /user/sys/unbind [post]
func SysUnbind(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.UnbindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := service.DeleteSysBind(c.Request.Context(), userID, req.SysCode); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, "解绑失败: "+err.Error()))
		return
	}

	common.Success(c, "解绑成功")
}
