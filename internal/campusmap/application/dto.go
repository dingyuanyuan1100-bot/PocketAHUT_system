package application

// ---------- 请求 DTO ----------

// SaveCategoryRequest 创建/更新分类请求
type SaveCategoryRequest struct {
	ID        int    `json:"id"`
	Name      string `json:"name" binding:"required"`
	Icon      string `json:"icon"`
	Color     string `json:"color"`
	SortOrder int    `json:"sort_order"`
	Status    string `json:"status"`
}

// SavePlaceRequest 创建/更新地点请求
type SavePlaceRequest struct {
	ID          int      `json:"id"`
	CampusID    int      `json:"campus_id" binding:"required"`
	CategoryID  int      `json:"category_id" binding:"required"`
	Name        string   `json:"name" binding:"required"`
	Aliases     []string `json:"aliases"`
	Description string   `json:"description"`
	Latitude    float64  `json:"latitude"`
	Longitude   float64  `json:"longitude"`
	ImageURL    string   `json:"image_url"`
	Status      string   `json:"status"`
}

// PlaceFilter 地点筛选参数
type PlaceFilter struct {
	CampusID   int
	CategoryID int
	Keyword    string
	Status     string
	Page       int
	Size       int
	MinLat     float64
	MaxLat     float64
	MinLng     float64
	MaxLng     float64
}

// ---------- 响应 DTO ----------

// CategoryVO 分类视图
type CategoryVO struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	Color     string `json:"color"`
	SortOrder int    `json:"sort_order"`
	Status    string `json:"status"`
}

// BootstrapVO 前端地图初始化数据（当前仅返回分类列表，校区已硬编码在前端）
type BootstrapVO struct {
	Categories []CategoryVO `json:"categories"`
}

// PlaceSummaryVO 地点列表 / 热门返回的摘要 VO，包含预加载的分类信息
type PlaceSummaryVO struct {
	ID            int      `json:"id"`
	CampusID      int      `json:"campus_id"`
	CategoryID    int      `json:"category_id"`
	CategoryName  string   `json:"category_name"`
	CategoryIcon  string   `json:"category_icon"`
	CategoryColor string   `json:"category_color"`
	Name          string   `json:"name"`
	Aliases       []string `json:"aliases"`
	Description   string   `json:"description"`
	Latitude      float64  `json:"latitude"`
	Longitude     float64  `json:"longitude"`
	CoverURL      string   `json:"cover_url,omitempty"`
	ViewCount     int64    `json:"view_count"`
}

// PlaceListVO 分页地点列表 VO
type PlaceListVO struct {
	Total int64            `json:"total"`
	Rows  []PlaceSummaryVO `json:"rows"`
}
