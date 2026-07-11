package campusmap

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	"github.com/stretchr/testify/require"
)

func TestPointInPolygon(t *testing.T) {
	polygon := []campusmapDB.GeoPoint{{Latitude: 31, Longitude: 118}, {Latitude: 31, Longitude: 119}, {Latitude: 32, Longitude: 119}, {Latitude: 32, Longitude: 118}}
	require.True(t, pointInPolygon(campusmapDB.GeoPoint{Latitude: 31.5, Longitude: 118.5}, polygon))
	require.True(t, pointInPolygon(campusmapDB.GeoPoint{Latitude: 31, Longitude: 118.5}, polygon), "边界点应视为校内")
	require.False(t, pointInPolygon(campusmapDB.GeoPoint{Latitude: 30.9, Longitude: 118.5}, polygon))
	require.True(t, pointInPolygonWithTolerance(campusmapDB.GeoPoint{Latitude: 30.9995, Longitude: 118.5}, polygon, 80), "边界外轻微定位漂移应视为校内")
	require.False(t, pointInPolygonWithTolerance(campusmapDB.GeoPoint{Latitude: 30.998, Longitude: 118.5}, polygon, 80), "明显位于校外仍应拒绝")
}

func TestDecodeTencentPolyline(t *testing.T) {
	points, err := decodeTencentPolyline([]float64{31, 118, 1000, 2000, -500, 1000})
	require.NoError(t, err)
	require.Len(t, points, 3)
	require.InDelta(t, 31.001, points[1].Latitude, 1e-9)
	require.InDelta(t, 118.003, points[2].Longitude, 1e-9)
}

func TestAStarPlanner(t *testing.T) {
	nodes := []campusmapDB.RouteNode{
		{ID: 1, Latitude: 31, Longitude: 118, Enabled: true},
		{ID: 2, Latitude: 31, Longitude: 118.001, Enabled: true},
		{ID: 3, Latitude: 31.001, Longitude: 118.001, Enabled: true},
	}
	edges := []campusmapDB.RouteEdge{
		{ID: 1, FromNodeID: 1, ToNodeID: 2, Geometry: []campusmapDB.GeoPoint{{Latitude: 31, Longitude: 118}, {Latitude: 31, Longitude: 118.001}}, Bidirectional: true, Enabled: true},
		{ID: 2, FromNodeID: 2, ToNodeID: 3, Geometry: []campusmapDB.GeoPoint{{Latitude: 31, Longitude: 118.001}, {Latitude: 31.001, Longitude: 118.001}}, Bidirectional: true, Enabled: true},
	}
	plan, err := (AStarPlanner{}).Plan(nodes, edges, campusmapDB.GeoPoint{Latitude: 31, Longitude: 118.0001}, campusmapDB.GeoPoint{Latitude: 31.0009, Longitude: 118.001})
	require.NoError(t, err)
	require.Equal(t, "astar", plan.Engine)
	require.Greater(t, plan.DistanceMeters, 100.0)
	require.GreaterOrEqual(t, len(plan.Polyline), 4)
}

func TestTencentWalkingCachesNormalizedRoute(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		_, _ = fmt.Fprint(w, `{"status":0,"message":"ok","result":{"routes":[{"distance":120,"duration":100,"polyline":[31,118,1000,1000]}]}}`)
	}))
	defer server.Close()
	client := NewTencentClient("test-key", "")
	client.baseURL = server.URL
	from := campusmapDB.GeoPoint{Latitude: 31, Longitude: 118}
	to := campusmapDB.GeoPoint{Latitude: 31.001, Longitude: 118.001}
	first, err := client.Walking(t.Context(), from, to)
	require.NoError(t, err)
	second, err := client.Walking(t.Context(), from, to)
	require.NoError(t, err)
	require.Equal(t, 1, requests)
	require.Equal(t, first.Polyline, second.Polyline)
}
