package campusmap

import (
	"time"

	"gorm.io/gorm"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
)

type GeoPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type GeoBounds struct {
	Southwest GeoPoint `json:"southwest"`
	Northeast GeoPoint `json:"northeast"`
}

type Category struct {
	ID        int            `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string         `json:"name" gorm:"size:64;not null;uniqueIndex"`
	Icon      string         `json:"icon" gorm:"size:64"`
	Color     string         `json:"color" gorm:"size:16"`
	SortOrder int            `json:"sort_order" gorm:"not null;default:0"`
	Status    string         `json:"status" gorm:"size:16;not null;default:draft;index"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Category) TableName() string { return "map_categories" }

type Place struct {
	ID          int            `json:"id" gorm:"primaryKey;autoIncrement"`
	CampusID    int            `json:"campus_id" gorm:"not null;index"`
	CategoryID  int            `json:"category_id" gorm:"not null;index"`
	Name        string         `json:"name" gorm:"size:128;not null;index"`
	Aliases     []string       `json:"aliases" gorm:"serializer:json;type:jsonb"`
	Description string         `json:"description" gorm:"type:text"`
	Latitude    float64        `json:"latitude" gorm:"not null"`
	Longitude   float64        `json:"longitude" gorm:"not null"`
	ViewCount   int64          `json:"view_count" gorm:"not null;default:0;index"`
	SortOrder   int            `json:"sort_order" gorm:"not null;default:0"`
	Status      string         `json:"status" gorm:"size:16;not null;default:draft;index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Category    Category       `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	ImageURL    string         `json:"image_url,omitempty" gorm:"size:512"`
}

func (Place) TableName() string { return "map_places" }










