package httputil

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetPage 从查询参数中提取页码，默认 1
func GetPage(c *gin.Context) int {
	return NormalizePage(ParseIntQuery(c.DefaultQuery("page", "1")))
}

// GetSize 从查询参数中提取每页条数，默认 20，最大 100
func GetSize(c *gin.Context) int {
	return NormalizeSize(ParseIntQuery(c.DefaultQuery("size", "20")))
}

// NormalizePage 将页码规范化为 ≥1 的值
func NormalizePage(page int) int {
	if page < 1 {
		return 1
	}
	return page
}

// NormalizeSize 将每页条数规范化为 [1, 100]，超限返回 20
func NormalizeSize(size int) int {
	if size < 1 || size > 100 {
		return 20
	}
	return size
}

// GetPathPositiveInt 从路径参数中提取正整数，解析失败或非正数返回 0。
// 供 Handler 解析资源 ID 时复用，避免重复的 Atoi + 合法性判断。
func GetPathPositiveInt(c *gin.Context, name string) int {
	v, _ := strconv.Atoi(c.Param(name))
	if v <= 0 {
		return 0
	}
	return v
}

// GetQueryInt 从查询参数中提取整数值，解析失败返回 0
func GetQueryInt(c *gin.Context, name string) int {
	v, _ := strconv.Atoi(c.Query(name))
	return v
}

// ParseIntQuery 将查询参数转为 int，空字符串返回 0
func ParseIntQuery(v string) int {
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return n
}

// GetQueryFloat 从查询参数中提取浮点数，解析失败返回 0
func GetQueryFloat(c *gin.Context, name string) float64 {
	v, _ := strconv.ParseFloat(c.Query(name), 64)
	return v
}

// PaginatedRows 统一分页响应，供各模块 Service 层返回分页查询结果。
type PaginatedRows struct {
	Total int64 `json:"total"`
	Rows  any   `json:"rows"`
}
