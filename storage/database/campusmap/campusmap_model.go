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

type Campus struct {
	ID              int            `json:"id" gorm:"primaryKey;autoIncrement"`
	Code            string         `json:"code" gorm:"size:32;not null;uniqueIndex"`
	Name            string         `json:"name" gorm:"size:64;not null"`
	CenterLatitude  float64        `json:"center_latitude" gorm:"not null"`
	CenterLongitude float64        `json:"center_longitude" gorm:"not null"`
	Boundary        []GeoPoint     `json:"boundary" gorm:"serializer:json;type:jsonb"`
	OverlayURL      string         `json:"overlay_url" gorm:"size:512"`
	OverlayBounds   GeoBounds      `json:"overlay_bounds" gorm:"serializer:json;type:jsonb"`
	OverlayOpacity  float64        `json:"overlay_opacity" gorm:"not null;default:0.8"`
	SortOrder       int            `json:"sort_order" gorm:"not null;default:0"`
	Status          string         `json:"status" gorm:"size:16;not null;default:draft;index"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Campus) TableName() string { return "map_campuses" }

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
	Campus      Campus         `json:"campus,omitempty" gorm:"foreignKey:CampusID"`
	Category    Category       `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Entrances   []Entrance     `json:"entrances,omitempty" gorm:"foreignKey:PlaceID;constraint:OnDelete:CASCADE"`
	Images      []PlaceImage   `json:"images,omitempty" gorm:"foreignKey:PlaceID;constraint:OnDelete:CASCADE"`
}

func (Place) TableName() string { return "map_places" }

type Entrance struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	PlaceID     int       `json:"place_id" gorm:"not null;index"`
	Name        string    `json:"name" gorm:"size:64;not null"`
	Latitude    float64   `json:"latitude" gorm:"not null"`
	Longitude   float64   `json:"longitude" gorm:"not null"`
	IsPrimary   bool      `json:"is_primary" gorm:"not null;default:false"`
	GraphNodeID *int      `json:"graph_node_id,omitempty" gorm:"index"`
	SortOrder   int       `json:"sort_order" gorm:"not null;default:0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Entrance) TableName() string { return "map_place_entrances" }

type PlaceImage struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	PlaceID   int       `json:"place_id" gorm:"not null;index"`
	URL       string    `json:"url" gorm:"size:512;not null"`
	Caption   string    `json:"caption" gorm:"size:128"`
	SortOrder int       `json:"sort_order" gorm:"not null;default:0"`
	CreatedAt time.Time `json:"created_at"`
}

func (PlaceImage) TableName() string { return "map_place_images" }

type GraphVersion struct {
	ID          int            `json:"id" gorm:"primaryKey;autoIncrement"`
	CampusID    int            `json:"campus_id" gorm:"not null;index"`
	Name        string         `json:"name" gorm:"size:128;not null"`
	Status      string         `json:"status" gorm:"size:16;not null;default:draft;index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

func (GraphVersion) TableName() string { return "map_graph_versions" }

type RouteNode struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	GraphID   int       `json:"graph_id" gorm:"not null;index"`
	Name      string    `json:"name" gorm:"size:64"`
	Kind      string    `json:"kind" gorm:"size:24;not null;default:junction"`
	Latitude  float64   `json:"latitude" gorm:"not null"`
	Longitude float64   `json:"longitude" gorm:"not null"`
	Enabled   bool      `json:"enabled" gorm:"not null;default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (RouteNode) TableName() string { return "map_route_nodes" }

type RouteEdge struct {
	ID            int        `json:"id" gorm:"primaryKey;autoIncrement"`
	GraphID       int        `json:"graph_id" gorm:"not null;index"`
	FromNodeID    int        `json:"from_node_id" gorm:"not null;index"`
	ToNodeID      int        `json:"to_node_id" gorm:"not null;index"`
	Geometry      []GeoPoint `json:"geometry" gorm:"serializer:json;type:jsonb"`
	LengthMeters  float64    `json:"length_meters" gorm:"not null"`
	Bidirectional bool       `json:"bidirectional" gorm:"not null;default:true"`
	Enabled       bool       `json:"enabled" gorm:"not null;default:true"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (RouteEdge) TableName() string { return "map_route_edges" }

type RouteBenchmark struct {
	ID              int        `json:"id" gorm:"primaryKey;autoIncrement"`
	CampusID        int        `json:"campus_id" gorm:"not null;index"`
	Name            string     `json:"name" gorm:"size:128;not null"`
	FromPoint       GeoPoint   `json:"from_point" gorm:"serializer:json;type:jsonb"`
	ToPoint         GeoPoint   `json:"to_point" gorm:"serializer:json;type:jsonb"`
	ExpectedPath    []GeoPoint `json:"expected_path" gorm:"serializer:json;type:jsonb"`
	ResultPath      []GeoPoint `json:"result_path" gorm:"serializer:json;type:jsonb"`
	DistanceMeters  float64    `json:"distance_meters"`
	DurationSeconds int        `json:"duration_seconds"`
	Verdict         string     `json:"verdict" gorm:"size:24;not null;default:pending;index"`
	Notes           string     `json:"notes" gorm:"size:512"`
	LastRunAt       *time.Time `json:"last_run_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (RouteBenchmark) TableName() string { return "map_route_benchmarks" }
