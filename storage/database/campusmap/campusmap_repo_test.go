package campusmap

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateGraph(t *testing.T) {
	nodes := []RouteNode{{ID: 1, Enabled: true}, {ID: 2, Enabled: true}, {ID: 3, Enabled: true}}
	edges := []RouteEdge{{ID: 1, FromNodeID: 1, ToNodeID: 2, Geometry: []GeoPoint{{Latitude: 31, Longitude: 118}, {Latitude: 31, Longitude: 118.001}}, Enabled: true, Bidirectional: true}}
	issues := ValidateGraph(nodes, edges)
	require.Contains(t, issues, "节点 3 为孤立节点")

	edges = append(edges, RouteEdge{ID: 2, FromNodeID: 2, ToNodeID: 3, Geometry: []GeoPoint{{Latitude: 31, Longitude: 118.001}, {Latitude: 31.001, Longitude: 118.001}}, Enabled: true, Bidirectional: true})
	require.Empty(t, ValidateGraph(nodes, edges))
}

func TestValidateGraphRejectsDisconnectedComponents(t *testing.T) {
	nodes := []RouteNode{{ID: 1, Enabled: true}, {ID: 2, Enabled: true}, {ID: 3, Enabled: true}, {ID: 4, Enabled: true}}
	edges := []RouteEdge{
		{ID: 1, FromNodeID: 1, ToNodeID: 2, Geometry: []GeoPoint{{Latitude: 31, Longitude: 118}, {Latitude: 31, Longitude: 118.001}}, Enabled: true, Bidirectional: true},
		{ID: 2, FromNodeID: 3, ToNodeID: 4, Geometry: []GeoPoint{{Latitude: 31.001, Longitude: 118}, {Latitude: 31.001, Longitude: 118.001}}, Enabled: true, Bidirectional: true},
	}
	require.Contains(t, ValidateGraph(nodes, edges), "路网存在断开的连通分量：2 个节点不可从主路网到达")
}
