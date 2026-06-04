package router

import (
	"github.com/gin-gonic/gin"
)

func SetRouter(router *gin.Engine) {
	SetLaundryRouter(router)
	SetJwxtRouter(router)
	SetFeeRouter(router)
	SetUserRouter(router)
}
