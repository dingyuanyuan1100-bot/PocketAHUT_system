package campusmap

import campusmapDB "github.com/domye/campus/storage/database/campusmap"

type BootstrapVO struct {
	Campuses        []campusmapDB.Campus   `json:"campuses"`
	Categories      []campusmapDB.Category `json:"categories"`
	DefaultCampusID int                    `json:"default_campus_id,omitempty"`
}

type PlaceSummaryVO struct {
	ID            int                    `json:"id"`
	CampusID      int                    `json:"campus_id"`
	CategoryID    int                    `json:"category_id"`
	CategoryName  string                 `json:"category_name"`
	CategoryIcon  string                 `json:"category_icon"`
	CategoryColor string                 `json:"category_color"`
	Name          string                 `json:"name"`
	Aliases       []string               `json:"aliases"`
	Description   string                 `json:"description"`
	Latitude      float64                `json:"latitude"`
	Longitude     float64                `json:"longitude"`
	CoverURL      string                 `json:"cover_url,omitempty"`
	ViewCount     int64                  `json:"view_count"`
	Entrances     []campusmapDB.Entrance `json:"entrances"`
}

type PlaceListVO struct {
	Total int64            `json:"total"`
	Rows  []PlaceSummaryVO `json:"rows"`
}
