package campusmap

import (
	"time"

	"gorm.io/gorm"
)

// 地点状态常量
const (
	StatusDraft     = "draft"     // 草稿 — 前台不可见
	StatusPublished = "published" // 已发布 — 前台可见
)

// GeoPoint 地理坐标点
type GeoPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// GeoBounds 地理范围矩形
type GeoBounds struct {
	Southwest GeoPoint `json:"southwest"` // 西南角（左下）
	Northeast GeoPoint `json:"northeast"` // 东北角（右上）
}

// Category 地点分类
type Category struct {
	ID        int            `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string         `json:"name" gorm:"size:64;not null;uniqueIndex"`   // 分类名称（唯一）
	Icon      string         `json:"icon" gorm:"size:64"`                         // 图标标识
	Color     string         `json:"color" gorm:"size:16"`                        // 主题色 hex
	SortOrder int            `json:"sort_order" gorm:"not null;default:0"`        // 排序权重（升序）
	Status    string         `json:"status" gorm:"size:16;not null;default:draft;index"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Category) TableName() string { return "map_categories" }

// Place 地图地点
type Place struct {
	ID          int            `json:"id" gorm:"primaryKey;autoIncrement"`
	CampusID    int            `json:"campus_id" gorm:"not null;index"`     // 所属校区（1=秀山 2=佳山）
	CategoryID  int            `json:"category_id" gorm:"not null;index"`   // 所属分类
	Name        string         `json:"name" gorm:"size:128;not null;index"`
	Aliases     []string       `json:"aliases" gorm:"serializer:json;type:jsonb"`       // 别名列表（如缩写）
	Description string         `json:"description" gorm:"type:text"`
	Latitude    float64        `json:"latitude" gorm:"not null"`
	Longitude   float64        `json:"longitude" gorm:"not null"`
	ViewCount   int64          `json:"view_count" gorm:"not null;default:0;index"`       // 浏览次数
	SortOrder   int            `json:"sort_order" gorm:"not null;default:0"`              // 排序权重
	Status      string         `json:"status" gorm:"size:16;not null;default:draft;index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Category    Category       `json:"category,omitempty" gorm:"foreignKey:CategoryID"`   // 预加载的分类信息
	ImageURL    string         `json:"image_url,omitempty" gorm:"size:512"`               // 地点封面图 URL
}

func (Place) TableName() string { return "map_places" }










