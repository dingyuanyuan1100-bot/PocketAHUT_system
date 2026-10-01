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

// GetQueryInt 从查询参数中提取整数值，解析失败返回 0。
func GetQueryInt(c *gin.Context, name string) int {
	return ParseIntQuery(c.Query(name))
}

// ParseIntQuery 将查询参数转为 int，空字符串或非法值返回 0。
func ParseIntQuery(v string) int {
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
// page 无上界（GetPage 只钳下界），必须先按 page > total 短路：
// 否则 (page-1)*size 整数溢出为负数，all[负数:负数] 直接 panic。
func PaginateSlice[T any](all []T, page, size int) (total int, rows []T) {
	total = len(all)
	if page < 1 || total == 0 || page > total {
		return total, []T{}
	}
	start := (page - 1) * size
	end := min(start+size, total)
	return total, all[start:end]
}
