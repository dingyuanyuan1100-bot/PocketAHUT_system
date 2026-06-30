package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func getPage(c *gin.Context) int {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	return page
}

func getSize(c *gin.Context) int {
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if size < 1 || size > 100 {
		size = 20
	}
	return size
}

func getPathInt(c *gin.Context, name string) int {
	v, _ := strconv.Atoi(c.Param(name))
	return v
}
