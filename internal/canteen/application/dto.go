package application

// DishVO 返回给前端的菜品视图
type DishVO struct {
	ID           int     `json:"id"`
	WindowID     int     `json:"window_id"`
	CategoryID   int     `json:"category_id"`
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	OriginPrice  float64 `json:"origin_price"`
	Status       int     `json:"status"`
	Tags         string  `json:"tags"`
	CanteenName  string  `json:"canteen_name"`
	WindowName   string  `json:"window_name"`
	CategoryName string  `json:"category_name"`
	IsLowest     bool    `json:"is_lowest"`
}

// CompareResponse 比价结果
type CompareResponse struct {
	Items []DishVO   `json:"items"`
	Total int64      `json:"total"`
	Stats CompareStats `json:"stats"`
}

// CompareStats 比价统计
type CompareStats struct {
	Count    int     `json:"count"`
	MinPrice float64 `json:"min_price"`
	MaxPrice float64 `json:"max_price"`
}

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
