package application

import (
	"testing"

	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	"github.com/stretchr/testify/require"
)

func TestValidCoordinate(t *testing.T) {
	require.True(t, validCoordinate(campusmapDB.GeoPoint{Latitude: 31.5, Longitude: 118.5}))
	require.False(t, validCoordinate(campusmapDB.GeoPoint{Latitude: 0, Longitude: 0}))
	require.False(t, validCoordinate(campusmapDB.GeoPoint{Latitude: 91, Longitude: 0}))
	require.False(t, validCoordinate(campusmapDB.GeoPoint{Latitude: 0, Longitude: 181}))
}
