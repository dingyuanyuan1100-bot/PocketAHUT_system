package campusmap

import campusmapDB "github.com/domye/campus/storage/database/campusmap"

// BootstrapVO 前端地图初始化数据（当前仅返回分类列表，校区已硬编码在前端）
type BootstrapVO struct {
	Categories []campusmapDB.Category `json:"categories"`
}

// PlaceSummaryVO 地点列表 / 热门返回的摘要 VO，包含预加载的分类信息
type PlaceSummaryVO struct {
	ID            int      `json:"id"`
	CampusID      int      `json:"campus_id"`
	CategoryID    int      `json:"category_id"`
	CategoryName  string   `json:"category_name"`  // 冗余字段，避免前端二次请求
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
