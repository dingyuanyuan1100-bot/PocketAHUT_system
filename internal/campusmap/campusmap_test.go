package campusmap

import (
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

