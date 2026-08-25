package application

import "github.com/domye/campus/internal/canteen/domain"

// ---------- Query / Command ----------

// WindowQuery 窗口查询参数
type WindowQuery struct {
	Page      int
	Size      int
	CampusID  int
	CanteenID int
	Keyword   string
}

// DishQuery 菜品查询参数
type DishQuery struct {
	Page       int
	Size       int
	CampusID   int
	CanteenID  int
	WindowID   int
	CategoryID int
	Keyword    string
	PriceMin   float64
	PriceMax   float64
	Status     int
}

// CompareQuery 比价查询参数
type CompareQuery struct {
	Page       int
	Size       int
	CampusID   int
	CanteenID  int
	CategoryID int
	Keyword    string
	Sort       string
}

// BatchDishItem 批量导入单条菜品
type BatchDishItem struct {
	CategoryID  int     `json:"category_id"`
	Name        string  `json:"name" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	OriginPrice float64 `json:"origin_price"`
	Tags        string  `json:"tags"`
}

// BatchCreateDishRequest 批量导入请求
type BatchCreateDishRequest struct {
	WindowID int             `json:"window_id" binding:"required"`
	Dishes   []BatchDishItem `json:"dishes" binding:"required,min=1"`
}

// ---------- 领域类型别名 ----------
// handler 层直接 import domain 包引用这些类型，此处别名仅供本包 service 代码使用。
type (
	DishVO          = domain.DishVO
	CompareResponse = domain.CompareResponse
	CompareStats    = domain.CompareStats
)

// ---------- Admin 请求 DTO ----------

// CreateDishRequest 创建菜品请求
type CreateDishRequest struct {
	WindowID    int     `json:"window_id" binding:"required"`
	CategoryID  int     `json:"category_id"`
	Name        string  `json:"name" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	OriginPrice float64 `json:"origin_price"`
	Status      int     `json:"status"`
	Tags        string  `json:"tags"`
}

// CreateCategoryRequest 创建分类请求
type CreateCategoryRequest struct {
	Name      string `json:"name" binding:"required"`
	SortOrder int    `json:"sort_order"`
}

// CreateWindowRequest 创建窗口请求
type CreateWindowRequest struct {
	CanteenID int    `json:"canteen_id" binding:"required"`
	CampusID  int    `json:"campus_id"`
	Name      string `json:"name" binding:"required"`
	Desc      string `json:"desc"`
	Status    int    `json:"status"`
}
