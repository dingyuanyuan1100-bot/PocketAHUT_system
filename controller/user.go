package controller

import (
	"net/http"

	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

// Register godoc
// @Summary 用户注册
// @Description 注册新用户账号
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body service.RegisterRequest true "注册信息"
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Failure 400 {object} map[string]interface{} "参数错误"
// @Router /user/register [post]
func Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	user, err := service.Register(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "注册成功",
		"data":    user,
	})
}

// Login godoc
// @Summary 用户登录
// @Description 用户登录获取 token
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body service.LoginRequest true "登录信息"
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Failure 400 {object} map[string]interface{} "用户名或密码错误"
// @Router /user/login [post]
func Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	resp, err := service.Login(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "登录成功",
		"data":    resp,
	})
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
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "退出成功",
	})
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
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未登录",
		})
		return
	}

	user, err := service.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取用户信息失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    user,
	})
}

// SysBind godoc
// @Summary 系统绑定
// @Description 绑定第三方系统账号
// @Tags 系统
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Router /user/sys/bind [post]
func SysBind(c *gin.Context) {
	// TODO: 实现系统绑定逻辑
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "系统绑定成功",
	})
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
	// TODO: 实现获取系统列表逻辑
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    []interface{}{},
	})
}

// SysStatus godoc
// @Summary 获取系统状态
// @Description 获取指定系统的绑定状态
// @Tags 系统
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Router /user/sys/status [get]
func SysStatus(c *gin.Context) {
	// TODO: 实现获取系统状态逻辑
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
	})
}

// SysUnbind godoc
// @Summary 系统解绑
// @Description 解绑第三方系统账号
// @Tags 系统
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "code=0 表示成功"
// @Router /user/sys/unbind [post]
func SysUnbind(c *gin.Context) {
	// TODO: 实现系统解绑逻辑
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "系统解绑成功",
	})
}