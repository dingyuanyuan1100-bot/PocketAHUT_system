package router

import "github.com/gin-gonic/gin"

// Registrant 路由注册者，每个领域模块通过 RegisterRoutes 返回一个闭包注册路由。
type Registrant func(gin.IRouter)
