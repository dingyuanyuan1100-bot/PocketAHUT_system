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

// pointInPolygonWithTolerance accepts points just outside a provisional campus
// boundary. Real-device positioning can drift by dozens of metres, while map
// boundaries are often drawn less precisely than the underlying road network.
func pointInPolygonWithTolerance(point campusmapDB.GeoPoint, polygon []campusmapDB.GeoPoint, toleranceMeters float64) bool {
	if pointInPolygon(point, polygon) {
		return true
	}
	if toleranceMeters <= 0 || len(polygon) < 2 {
		return false
	}
	for i := range polygon {
		if distanceToSegment(point, polygon[i], polygon[(i+1)%len(polygon)]) <= toleranceMeters {
			return true
		}
	}
	return false
}

func distanceToSegment(point, from, to campusmapDB.GeoPoint) float64 {
	latitude := (point.Latitude + from.Latitude + to.Latitude) / 3 * math.Pi / 180
	toXY := func(value campusmapDB.GeoPoint) (float64, float64) {
		return value.Longitude * math.Pi / 180 * earthRadiusMeters * math.Cos(latitude), value.Latitude * math.Pi / 180 * earthRadiusMeters
	}
	px, py := toXY(point)
	ax, ay := toXY(from)
	bx, by := toXY(to)
	dx, dy := bx-ax, by-ay
	lengthSquared := dx*dx + dy*dy
	if lengthSquared == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*dx + (py-ay)*dy) / lengthSquared
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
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
