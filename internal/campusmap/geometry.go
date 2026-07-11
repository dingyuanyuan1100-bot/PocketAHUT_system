package campusmap

import (
	"math"

	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

const earthRadiusMeters = 6371000.0

func haversine(a, b campusmapDB.GeoPoint) float64 {
	lat1, lat2 := a.Latitude*math.Pi/180, b.Latitude*math.Pi/180
	dLat := (b.Latitude - a.Latitude) * math.Pi / 180
	dLng := (b.Longitude - a.Longitude) * math.Pi / 180
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(h))
}

func pointInPolygon(point campusmapDB.GeoPoint, polygon []campusmapDB.GeoPoint) bool {
	if len(polygon) < 3 {
		return false
	}
	inside := false
	j := len(polygon) - 1
	for i := 0; i < len(polygon); i++ {
		xi, yi := polygon[i].Longitude, polygon[i].Latitude
		xj, yj := polygon[j].Longitude, polygon[j].Latitude
		if pointOnSegment(point, polygon[j], polygon[i]) {
			return true
		}
		intersect := (yi > point.Latitude) != (yj > point.Latitude) &&
			point.Longitude < (xj-xi)*(point.Latitude-yi)/(yj-yi)+xi
		if intersect {
			inside = !inside
		}
		j = i
	}
	return inside
}

func pointOnSegment(p, a, b campusmapDB.GeoPoint) bool {
	cross := (p.Latitude-a.Latitude)*(b.Longitude-a.Longitude) - (p.Longitude-a.Longitude)*(b.Latitude-a.Latitude)
	if math.Abs(cross) > 1e-10 {
		return false
	}
	dot := (p.Latitude-a.Latitude)*(b.Latitude-a.Latitude) + (p.Longitude-a.Longitude)*(b.Longitude-a.Longitude)
	if dot < 0 {
		return false
	}
	sq := math.Pow(b.Latitude-a.Latitude, 2) + math.Pow(b.Longitude-a.Longitude, 2)
	return dot <= sq
}

func routeBounds(points []campusmapDB.GeoPoint) campusmapDB.GeoBounds {
	if len(points) == 0 {
		return campusmapDB.GeoBounds{}
	}
	minLat, maxLat, minLng, maxLng := points[0].Latitude, points[0].Latitude, points[0].Longitude, points[0].Longitude
	for _, p := range points[1:] {
		if p.Latitude < minLat {
			minLat = p.Latitude
		}
		if p.Latitude > maxLat {
			maxLat = p.Latitude
		}
		if p.Longitude < minLng {
			minLng = p.Longitude
		}
		if p.Longitude > maxLng {
			maxLng = p.Longitude
		}
	}
	return campusmapDB.GeoBounds{Southwest: campusmapDB.GeoPoint{Latitude: minLat, Longitude: minLng}, Northeast: campusmapDB.GeoPoint{Latitude: maxLat, Longitude: maxLng}}
}

func polylineLength(points []campusmapDB.GeoPoint) float64 {
	var total float64
	for i := 1; i < len(points); i++ {
		total += haversine(points[i-1], points[i])
	}
	return total
}

func validCoordinate(p campusmapDB.GeoPoint) bool {
	return p.Latitude >= -90 && p.Latitude <= 90 && p.Longitude >= -180 && p.Longitude <= 180 && (p.Latitude != 0 || p.Longitude != 0)
}
