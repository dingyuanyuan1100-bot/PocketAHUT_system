package common

import (
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Response — re-exported from pkg/response
type Response = response.Response

func Success(c *gin.Context, data any) {
	response.Success(c, data)
}

func Fail(c *gin.Context, code int, message string) {
	response.Fail(c, code, message)
}

func FailWithError(c *gin.Context, appErr *AppError) {
	response.FailWithError(c, appErr)
}

func FailUnauthorized(c *gin.Context, message string) {
	response.FailUnauthorized(c, message)
}
