package campusmap

import campusmapDB "github.com/domye/campus/storage/database/campusmap"

type BootstrapVO struct {
	Campuses        []campusmapDB.Campus   `json:"campuses"`
	Categories      []campusmapDB.Category `json:"categories"`
	DefaultCampusID int                    `json:"default_campus_id,omitempty"`
	RouteEngine     string                 `json:"route_engine"`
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

type RouteEndpoint struct {
	Type       string  `json:"type" binding:"required,oneof=current point place gate"`
	PlaceID    int     `json:"place_id,omitempty"`
	EntranceID int     `json:"entrance_id,omitempty"`
	Latitude   float64 `json:"latitude,omitempty"`
	Longitude  float64 `json:"longitude,omitempty"`
}

type RoutePlanRequest struct {
	CampusID int           `json:"campus_id" binding:"required"`
	From     RouteEndpoint `json:"from" binding:"required"`
	To       RouteEndpoint `json:"to" binding:"required"`
}

type RoutePlanVO struct {
	Engine          string                 `json:"engine"`
	DistanceMeters  float64                `json:"distance_meters"`
	DurationSeconds int                    `json:"duration_seconds"`
	Polyline        []campusmapDB.GeoPoint `json:"polyline"`
	FromEntrance    *campusmapDB.Entrance  `json:"from_entrance,omitempty"`
	ToEntrance      *campusmapDB.Entrance  `json:"to_entrance,omitempty"`
	Bounds          campusmapDB.GeoBounds  `json:"bounds"`
}

type GateOption struct {
	PlaceID    int     `json:"place_id"`
	EntranceID int     `json:"entrance_id"`
	Name       string  `json:"name"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
}

type OutsideCampusData struct {
	Gates []GateOption `json:"gates"`
}

type GraphValidationVO struct {
	Valid  bool     `json:"valid"`
	Issues []string `json:"issues"`
}

type BenchmarkReportVO struct {
	Total       int  `json:"total"`
	Passed      int  `json:"passed"`
	Detours     int  `json:"detours"`
	Impassable  int  `json:"impassable"`
	Pending     int  `json:"pending"`
	PassTarget  int  `json:"pass_target"`
	DetourLimit int  `json:"detour_limit"`
	Accepted    bool `json:"accepted"`
}
