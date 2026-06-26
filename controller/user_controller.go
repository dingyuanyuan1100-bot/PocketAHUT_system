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
	dormService  *service.DormService
	jwxtService  *service.JwxtService
	vpnCasService *service.VpnCasService
}

func NewUserHandler(dormService *service.DormService, jwxtService *service.JwxtService, vpnCasService *service.VpnCasService) *UserHandler {
	return &UserHandler{
		dormService:  dormService,
		jwxtService:  jwxtService,
		vpnCasService: vpnCasService,
	}
}

// @Summary 用户注册
// @Description 注册新用户账号
// @Tags 用户
// @Param request body types.RegisterRequest true "注册信息"
// @Success 200 {object} common.Response{data=types.UserVO}
// @Router /user/register [post]
func Register(c *gin.Context) {
	var req types.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	user, err := service.Register(c.Request.Context(), &req)
	if err != nil {
		common.Fail(c, 400, err.Error())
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

// @Summary 用户登录
// @Description 用户登录获取 token
// @Tags 用户
// @Param request body types.LoginRequest true "登录信息"
// @Success 200 {object} common.Response{data=types.LoginResponse}
// @Router /user/login [post]
func Login(c *gin.Context) {
	var req types.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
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
		common.Fail(c, 400, err.Error())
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

// @Summary 微信登录
// @Description 通过微信小程序 code 自动登录
// @Tags 用户
// @Param request body types.WeChatLoginRequest true "微信登录信息"
// @Success 200 {object} common.Response{data=types.WeChatLoginResponse}
// @Router /user/wechat/login [post]
func WeChatLogin(c *gin.Context) {
	var req types.WeChatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	resp, err := service.WeChatLogin(c.Request.Context(), req.Code)
	if err != nil {
		common.Fail(c, 400, err.Error())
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

// @Summary 绑定微信
// @Description 已有用户绑定微信账号
// @Tags 用户
// @Security BearerAuth
// @Param request body types.WeChatLoginRequest true "微信登录信息"
// @Success 200 {object} common.Response{data=string}
// @Router /user/wechat/bind [post]
func WeChatBind(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.WeChatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	if err := service.BindWeChat(c.Request.Context(), userID, req.Code); err != nil {
		common.Fail(c, 400, "绑定失败: "+err.Error())
		return
	}

	common.Success(c, "绑定成功")
}

// @Summary 用户退出登录
// @Description 用户退出登录（客户端删除 token 即可）
// @Tags 用户
// @Security BearerAuth
// @Success 200 {object} common.Response{data=string}
// @Router /user/logout [post]
func Logout(c *gin.Context) {
	common.Success(c, "退出成功")
}

// @Summary 更新用户资料
// @Description 更新当前登录用户的个人资料（如QQ号）
// @Tags 用户
// @Security BearerAuth
// @Param request body types.UpdateProfileRequest true "用户资料"
// @Success 200 {object} common.Response{data=types.UserVO}
// @Router /user/profile [put]
func UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	user, err := service.UpdateProfile(c.Request.Context(), userID, &req)
	if err != nil {
		common.Fail(c, 400, err.Error())
		return
	}

	common.Success(c, user)
}

// @Summary 修改密码
// @Description 修改登录密码，微信用户首次设置密码可不传 old_password
// @Tags 用户
// @Security BearerAuth
// @Param request body types.ChangePasswordRequest true "密码信息"
// @Success 200 {object} common.Response{data=string}
// @Router /user/password [put]
func ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	if err := service.ChangePassword(c.Request.Context(), userID, &req); err != nil {
		common.Fail(c, 400, err.Error())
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
// @Router /user/info [get]
func GetUserInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	user, err := service.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		common.Fail(c, 500, "获取用户失败"+err.Error())
		return
	}

	common.Success(c, user)
}

// @Summary 绑定系统
// @Description 绑定第三方系统账号
// @Tags 用户
// @Security BearerAuth
// @Param request body types.BindRequest true "晚寝系统账号密码"
// @Success 200 {object} common.Response{data=types.DormBindResponse}
// @Router /user/sys/bind [post]
func (h *UserHandler) SysBind(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req types.BindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	sysCode := req.SysCode
	var (
		result any
		err    error
	)
	switch sysCode {
	case common.DormSysCode:
		result, err = h.dormService.BindDorm(c.Request.Context(), userID, req.Account, req.Password)
		if err != nil {
			common.Fail(c, 400, "绑定失败: "+err.Error())
			return
		}
	case common.JwxtSysCode:
		result, err = h.jwxtService.BindJwxt(c.Request.Context(), userID, req.Account, req.Password)
		if err != nil {
			common.Fail(c, 400, "绑定失败: "+err.Error())
			return
		}
	case common.VpnCasSysCode:
		result, err = h.vpnCasService.BindVpnCas(c.Request.Context(), userID, req.Account, req.Password)
		if err != nil {
			common.Fail(c, 400, "绑定失败: "+err.Error())
			return
		}
	default:
		common.Fail(c, 400, "不支持的系统类型")
		return
	}

	common.Success(c, result)
}

// @Summary 获取系统列表
// @Description 获取用户已绑定的系统列表
// @Tags 用户
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]any "code=0 表示成功"
// @Router /user/sys/list [get]
func SysList(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	data, err := service.ListSysBinds(c.Request.Context(), userID)
	if err != nil {
		common.Fail(c, 500, "获取系统列表失败: "+err.Error())
		return
	}

	common.Success(c, data)
}

// @Summary 获取系统状态
// @Description 获取指定系统的绑定状态
// @Tags 用户
// @Security BearerAuth
// @Param request body types.CheckBindStatusRequest true "晚寝系统账号密码"
// @Success 200 {object} common.Response{data=string}
// @Router /user/sys/status [get]
func SysStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.CheckBindStatusRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	err := service.CheckBindStatus(c.Request.Context(), userID, req.SysCode)
	if err != nil {
		common.Fail(c, 400, "获取绑定状态失败: "+err.Error())
		return
	}
	common.Success(c, "绑定成功")
}

// @Summary 系统解绑
// @Description 解绑第三方系统账号
// @Tags 用户
// @Security BearerAuth
// @Param request body types.UnbindRequest true "晚寝系统账号密码"
// @Success 200 {object} common.Response{data=string}
// @Router /user/sys/unbind [post]
func SysUnbind(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.UnbindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	if err := service.DeleteSysBind(c.Request.Context(), userID, req.SysCode); err != nil {
		common.Fail(c, 400, "解绑失败: "+err.Error())
		return
	}

	common.Success(c, "解绑成功")
}
