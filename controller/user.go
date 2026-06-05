package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/model"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

// Register godoc
// @Summary 用户注册
// @Description 注册新用户账号
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body model.RegisterRequest true "注册信息"
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Failure 400 {object} map[string]interface{} "参数错误"
// @Router /user/register [post]
func Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	user, err := service.Register(&req)
	if err != nil {
		common.Fail(c, 400, err.Error())
		return
	}

	common.Success(c, user)
}

// Login godoc
// @Summary 用户登录
// @Description 用户登录获取 token
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body model.LoginRequest true "登录信息"
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Failure 400 {object} map[string]interface{} "用户名或密码错误"
// @Router /user/login [post]
func Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	resp, err := service.Login(&req)
	if err != nil {
		common.Fail(c, 400, err.Error())

		return
	}

	common.Success(c, resp)
}

// Logout godoc
// @Summary 用户退出登录
// @Description 用户退出登录（客户端删除 token 即可）
// @Tags 用户
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Router /user/logout [post]
func Logout(c *gin.Context) {
	// JWT 无状态，客户端删除 token 即可
	common.Success(c, "退出成功")
}

// GetUserInfo godoc
// @Summary 获取用户信息
// @Description 获取当前登录用户的详细信息
// @Tags 用户
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Failure 401 {object} map[string]interface{} "未登录"
// @Router /user/info [get]
func GetUserInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		common.FailUnauthorized(c, "未登录")
		return
	}

	user, err := service.GetUserByID(userID)
	if err != nil {
		common.Fail(c, 500, "获取用户失败"+err.Error())
		return
	}

	common.Success(c, user)
}

// SysBind godoc
// @Summary 系统绑定
// @Description 绑定第三方系统账号
// @Tags 系统
// @Produce json
// @Security BearerAuth
// @Param request body model.BindRequest true "晚寝系统账号密码"
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Router /user/sys/bind [post]
func SysBind(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req model.BindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	sysCode := req.SysCode
	var result any
	switch sysCode {
	case common.DormSysCode:
		var err error
		result, err = service.BindDorm(userID, req.Account, req.Password)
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

// SysList godoc
// @Summary 获取系统列表
// @Description 获取用户已绑定的系统列表
// @Tags 系统
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Router /user/sys/list [get]
func SysList(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		common.FailUnauthorized(c, "未登录")
		return
	}

	data, err := service.ListSysBinds(userID)
	if err != nil {
		common.Fail(c, 500, "获取系统列表失败: "+err.Error())
		return
	}

	common.Success(c, data)
}

// SysStatus godoc
// @Summary 获取系统状态
// @Description 获取指定系统的绑定状态
// @Tags 系统
// @Produce json
// @Security BearerAuth
// @Param request body model.CheckBindStatusRequest true "晚寝系统账号密码"
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Router /user/sys/status [get]
func SysStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var CheckBindStatusRequest model.CheckBindStatusRequest
	if err := c.ShouldBindQuery(&CheckBindStatusRequest); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	err := service.CheckBindStatus(userID, CheckBindStatusRequest.SysCode)
	if err != nil {
		common.Fail(c, 400, "获取绑定状态失败: "+err.Error())
		return
	}
	common.Success(c, "绑定成功")
}

// SysUnbind godoc
// @Summary 系统解绑
// @Description 解绑第三方系统账号
// @Tags 系统
// @Produce json
// @Security BearerAuth
// @Param request body model.UnbindRequest true "晚寝系统账号密码"
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Router /user/sys/unbind [post]
func SysUnbind(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req model.UnbindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	if service.DeleteSysBind(userID, req.SysCode) != nil {
		common.Fail(c, 400, "解绑失败: ")
	}

	common.Success(c, "解绑成功")
}
