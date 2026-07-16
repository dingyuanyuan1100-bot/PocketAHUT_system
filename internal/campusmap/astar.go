package campusmap

import (
	"container/heap"
	"fmt"
	"math"

	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

const maxRouteSnapMeters = 50.0

type graphArc struct {
	to       int
	cost     float64
	geometry []campusmapDB.GeoPoint
}
type routeGraph struct {
	nodes     map[int]campusmapDB.RouteNode
	adjacency map[int][]graphArc
	edges     []campusmapDB.RouteEdge
}

type snapCandidate struct {
	nodeID         int
	cost           float64
	projection     campusmapDB.GeoPoint
	distanceToPath float64
}

type AStarPlanner struct{}

func (AStarPlanner) Plan(nodes []campusmapDB.RouteNode, edges []campusmapDB.RouteEdge, from, to campusmapDB.GeoPoint) (*RoutePlanVO, error) {
	g := buildRouteGraph(nodes, edges)
	if len(g.nodes) == 0 || len(g.edges) == 0 {
		return nil, fmt.Errorf("已发布路网为空")
	}
	starts, err := g.snapCandidates(from, true)
	if err != nil {
		return nil, err
	}
	ends, err := g.snapCandidates(to, false)
	if err != nil {
		return nil, err
	}
	bestCost := math.Inf(1)
	var bestNodes []int
	var bestStart, bestEnd snapCandidate
	for _, s := range starts {
		for _, e := range ends {
			nodePath, cost, ok := g.shortestPath(s.nodeID, e.nodeID)
			if ok && s.cost+cost+e.cost < bestCost {
				bestCost = s.cost + cost + e.cost
				bestNodes = nodePath
				bestStart = s
				bestEnd = e
			}
		}
	}
	if math.IsInf(bestCost, 1) {
		return nil, fmt.Errorf("起终点之间没有可达路线")
	}
	polyline := []campusmapDB.GeoPoint{from, bestStart.projection}
	for _, id := range bestNodes {
		n := g.nodes[id]
		polyline = appendPoint(polyline, campusmapDB.GeoPoint{Latitude: n.Latitude, Longitude: n.Longitude})
	}
	polyline = appendPoint(polyline, bestEnd.projection)
	polyline = appendPoint(polyline, to)
	distance := bestCost + bestStart.distanceToPath + bestEnd.distanceToPath
	return &RoutePlanVO{Engine: "astar", DistanceMeters: distance, DurationSeconds: int(math.Ceil(distance / 1.2)), Polyline: polyline, Bounds: routeBounds(polyline)}, nil
}

func buildRouteGraph(nodes []campusmapDB.RouteNode, edges []campusmapDB.RouteEdge) *routeGraph {
	g := &routeGraph{nodes: map[int]campusmapDB.RouteNode{}, adjacency: map[int][]graphArc{}, edges: make([]campusmapDB.RouteEdge, 0, len(edges))}
	for _, n := range nodes {
		if n.Enabled {
			g.nodes[n.ID] = n
		}
	}
	for _, e := range edges {
		if !e.Enabled {
			continue
		}
		from, ok1 := g.nodes[e.FromNodeID]
		to, ok2 := g.nodes[e.ToNodeID]
		if !ok1 || !ok2 {
			continue
		}
		geometry := e.Geometry
		if len(geometry) < 2 {
			geometry = []campusmapDB.GeoPoint{{Latitude: from.Latitude, Longitude: from.Longitude}, {Latitude: to.Latitude, Longitude: to.Longitude}}
		}
		length := e.LengthMeters
		if length <= 0 {
			length = polylineLength(geometry)
		}
		e.Geometry = geometry
		e.LengthMeters = length
		g.edges = append(g.edges, e)
		g.adjacency[e.FromNodeID] = append(g.adjacency[e.FromNodeID], graphArc{to: e.ToNodeID, cost: length, geometry: geometry})
		if e.Bidirectional {
			g.adjacency[e.ToNodeID] = append(g.adjacency[e.ToNodeID], graphArc{to: e.FromNodeID, cost: length, geometry: reversePoints(geometry)})
		}
	}
	return g
}

func (g *routeGraph) snapCandidates(p campusmapDB.GeoPoint, fromEndpoint bool) ([]snapCandidate, error) {
	bestDistance := math.Inf(1)
	var best campusmapDB.RouteEdge
	var projection campusmapDB.GeoPoint
	var along float64
	for _, e := range g.edges {
		proj, distance, fromStart := projectOnPolyline(p, e.Geometry)
		if distance < bestDistance {
			bestDistance = distance
			best = e
			projection = proj
			along = fromStart
		}
	}
	if math.IsInf(bestDistance, 1) || bestDistance > maxRouteSnapMeters {
		return nil, fmt.Errorf("距离可通行路网超过 %.0f 米", maxRouteSnapMeters)
	}
	total := best.LengthMeters
	if total <= 0 {
		total = polylineLength(best.Geometry)
	}
	if along > total {
		along = total
	}
	result := make([]snapCandidate, 0, 2)
	if fromEndpoint {
		if best.Bidirectional {
			result = append(result, snapCandidate{nodeID: best.FromNodeID, cost: along, projection: projection, distanceToPath: bestDistance})
		}
		result = append(result, snapCandidate{nodeID: best.ToNodeID, cost: total - along, projection: projection, distanceToPath: bestDistance})
	} else {
		result = append(result, snapCandidate{nodeID: best.FromNodeID, cost: along, projection: projection, distanceToPath: bestDistance})
		if best.Bidirectional {
			result = append(result, snapCandidate{nodeID: best.ToNodeID, cost: total - along, projection: projection, distanceToPath: bestDistance})
		}
	}
	return result, nil
}

func projectOnPolyline(p campusmapDB.GeoPoint, line []campusmapDB.GeoPoint) (campusmapDB.GeoPoint, float64, float64) {
	bestDistance := math.Inf(1)
	bestPoint := line[0]
	var bestAlong, walked float64
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		proj := projectPoint(p, a, b)
		distance := haversine(p, proj)
		segment := haversine(a, b)
		if distance < bestDistance {
			bestDistance = distance
			bestPoint = proj
			bestAlong = walked + haversine(a, proj)
		}
		walked += segment
	}
	return bestPoint, bestDistance, bestAlong
}

func projectPoint(p, a, b campusmapDB.GeoPoint) campusmapDB.GeoPoint {
	lat0 := (a.Latitude + b.Latitude + p.Latitude) / 3 * math.Pi / 180
	ax, ay := a.Longitude*math.Cos(lat0), a.Latitude
	bx, by := b.Longitude*math.Cos(lat0), b.Latitude
	px, py := p.Longitude*math.Cos(lat0), p.Latitude
	dx, dy := bx-ax, by-ay
	den := dx*dx + dy*dy
	if den == 0 {
		return a
	}
	t := ((px-ax)*dx + (py-ay)*dy) / den
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return campusmapDB.GeoPoint{Latitude: ay + t*dy, Longitude: (ax + t*dx) / math.Cos(lat0)}
}

type priorityItem struct {
	node     int
	priority float64
	index    int
}
type priorityQueue []*priorityItem

func (p priorityQueue) Len() int           { return len(p) }
func (p priorityQueue) Less(i, j int) bool { return p[i].priority < p[j].priority }
func (p priorityQueue) Swap(i, j int)      { p[i], p[j] = p[j], p[i]; p[i].index = i; p[j].index = j }
func (p *priorityQueue) Push(x any) {
	item := x.(*priorityItem)
	item.index = len(*p)
	*p = append(*p, item)
}
func (p *priorityQueue) Pop() any {
	old := *p
	n := len(old)
	item := old[n-1]
	*p = old[:n-1]
	return item
}

func (g *routeGraph) shortestPath(start, goal int) ([]int, float64, bool) {
	if start == goal {
		return []int{start}, 0, true
	}
	dist := map[int]float64{start: 0}
	came := map[int]int{}
	pq := priorityQueue{}
	heap.Init(&pq)
	heap.Push(&pq, &priorityItem{node: start})
	goalNode := g.nodes[goal]
	for pq.Len() > 0 {
		current := heap.Pop(&pq).(*priorityItem).node
		if current == goal {
			path := []int{goal}
			for path[len(path)-1] != start {
				path = append(path, came[path[len(path)-1]])
			}
			for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
				path[i], path[j] = path[j], path[i]
			}
			return path, dist[goal], true
		}
		for _, arc := range g.adjacency[current] {
			candidate := dist[current] + arc.cost
			if known, ok := dist[arc.to]; !ok || candidate < known {
				dist[arc.to] = candidate
				came[arc.to] = current
				n := g.nodes[arc.to]
				heuristic := haversine(campusmapDB.GeoPoint{Latitude: n.Latitude, Longitude: n.Longitude}, campusmapDB.GeoPoint{Latitude: goalNode.Latitude, Longitude: goalNode.Longitude})
				heap.Push(&pq, &priorityItem{node: arc.to, priority: candidate + heuristic})
			}
		}
	}
	return nil, 0, false
}

func reversePoints(points []campusmapDB.GeoPoint) []campusmapDB.GeoPoint {
	out := append([]campusmapDB.GeoPoint(nil), points...)
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}
func appendPoint(points []campusmapDB.GeoPoint, p campusmapDB.GeoPoint) []campusmapDB.GeoPoint {
	if len(points) == 0 || haversine(points[len(points)-1], p) > 0.05 {
		return append(points, p)
	}
	return points
}
