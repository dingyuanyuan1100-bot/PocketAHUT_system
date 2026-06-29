package types

// ---------- 请求 ----------

// WindowQuery 窗口查询参数
type WindowQuery struct {
	Page        int    `form:"page"`
	Size        int    `form:"size"`
	CampusID    int    `form:"campus_id"`
	CafeteriaID int    `form:"cafeteria_id"`
	Keyword     string `form:"keyword"`
}

// DishQuery 菜品查询参数
type DishQuery struct {
	Page        int     `form:"page"`
	Size        int     `form:"size"`
	CampusID    int     `form:"campus_id"`
	CafeteriaID int     `form:"cafeteria_id"`
	WindowID    int     `form:"window_id"`
	CategoryID  int     `form:"category_id"`
	Keyword     string  `form:"keyword"`
	PriceMin    float64 `form:"price_min"`
	PriceMax    float64 `form:"price_max"`
	Status      int     `form:"status"`
}

// CompareQuery 比价参数
type CompareQuery struct {
	Page        int    `form:"page"`
	Size        int    `form:"size"`
	CampusID    int    `form:"campus_id"`
	CafeteriaID int    `form:"cafeteria_id"`
	CategoryID  int    `form:"category_id"`
	Keyword     string `form:"keyword"`
	Sort        string `form:"sort"`
}

// ---------- 响应 ----------

// DishVO 菜品视图（含食堂名、窗口名、分类名）
type DishVO struct {
	ID            int     `json:"id"`
	WindowID      int     `json:"window_id"`
	CategoryID    int     `json:"category_id"`
	Name          string  `json:"name"`
	Price         float64 `json:"price"`
	OriginPrice   float64 `json:"origin_price"`
	Status        int     `json:"status"`
	Tags          string  `json:"tags"`
	CafeteriaName string  `json:"cafeteria_name"`
	WindowName    string  `json:"window_name"`
	CategoryName  string  `json:"category_name"`
	IsLowest      bool    `json:"is_lowest,omitempty"`
}

// CompareResponse 比价响应
type CompareResponse struct {
	Items []DishVO     `json:"items"`
	Total int64        `json:"total"`
	Stats CompareStats `json:"stats"`
}

// CompareStats 比价聚合统计
type CompareStats struct {
	MinPrice float64 `json:"min_price"`
	MaxPrice float64 `json:"max_price"`
	Count    int     `json:"count"`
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

// PaginatedRows 统一分页响应
type PaginatedRows struct {
	Total int64 `json:"total"`
	Rows  any   `json:"rows"`
}
