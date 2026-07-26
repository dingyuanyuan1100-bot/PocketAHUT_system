package canteen

import "time"

// DishCategory 菜品分类
type DishCategory struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"size:32;not null;unique"`
	SortOrder int       `json:"sort_order" gorm:"not null;default:0"`
	CreatedAt time.Time `json:"created_at" gorm:"not null;autoCreateTime"`
}

// Window 窗口（食堂下的具体档口）
type Window struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	CanteenID int       `json:"canteen_id" gorm:"column:canteen_id;index;not null"`
	CampusID  int       `json:"campus_id" gorm:"index;not null"`
	Name      string    `json:"name" gorm:"size:64;not null"`
	Desc      *string   `json:"desc" gorm:"size:256"`
	Status    int       `json:"status" gorm:"not null;default:1"`
	CreatedAt time.Time `json:"created_at" gorm:"not null;autoCreateTime"`
}

// Dish 菜品
type Dish struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	WindowID    int       `json:"window_id" gorm:"index;not null;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	CategoryID  int       `json:"category_id" gorm:"index;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Price       float64   `json:"price" gorm:"type:decimal(10,2);not null"`
	OriginPrice float64   `json:"origin_price" gorm:"type:decimal(10,2);not null;default:0"`
	Status      int       `json:"status" gorm:"not null;default:1"`
	Tags        *string   `json:"tags" gorm:"size:128"`
	CreatedAt   time.Time `json:"created_at" gorm:"not null;autoCreateTime"`
}

// DishFilter 菜品列表筛选参数
type DishFilter struct {
	CampusID   int
	CanteenID  int
	WindowID   int
	CategoryID int
	Keyword    string
	PriceMin   float64
	PriceMax   float64
	Status     int
	Page       int
	Size       int
}

// CompareDishRow 比价查询结果行（嵌入 DishRow 并增加窗口函数聚合值）
type CompareDishRow struct {
	DishRow
	TotalCount int64   `gorm:"column:total_count"`
	MinPrice   float64 `gorm:"column:min_price"`
	MaxPrice   float64 `gorm:"column:max_price"`
}
