package httputil

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetPage 从查询参数中提取页码，默认 1，最小 1
func GetPage(c *gin.Context) int {
	v, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if v < 1 {
		return 1
	}
	return v
}

// GetSize 从查询参数中提取每页条数，默认 20，范围 [1, 100]
func GetSize(c *gin.Context) int {
	v, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if v < 1 || v > 100 {
		return 20
	}
	return v
}

// GetPathPositiveInt 从路径参数中提取正整数，解析失败或非正数返回 0。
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

// PaginatedRows 统一分页响应
type PaginatedRows struct {
	Total int64 `json:"total"`
	Rows  any   `json:"rows"`
}

// PaginateSlice 对内存切片分页，返回总数与当前页切片。
// 页号越界时返回空切片（非 nil），确保 JSON 序列化为 [] 而非 null。
func PaginateSlice[T any](all []T, page, size int) (total int, rows []T) {
	total = len(all)
	start := (page - 1) * size
	if start >= total {
		return total, []T{}
	}
	end := min(start+size, total)
	return total, all[start:end]
}
