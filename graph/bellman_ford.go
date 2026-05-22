package graph

import "math"

// EdgeList는 Bellman-Ford에서 사용할 간선 목록입니다.
type EdgeList struct {
	edges []struct{ u, v, w int }
	n     int
}

// NewEdgeList는 n개의 정점을 가진 간선 목록 그래프를 생성합니다.
func NewEdgeList(n int) *EdgeList {
	return &EdgeList{n: n}
}

// AddEdge는 간선을 추가합니다.
func (g *EdgeList) AddEdge(u, v, w int) {
	g.edges = append(g.edges, struct{ u, v, w int }{u, v, w})
}


// BellmanFord는 start에서 각 정점까지의 최단 거리를 반환합니다.
// 음수 사이클이 있으면 (nil, true)를 반환합니다.
func BellmanFord(g *EdgeList, start int) ([]int, bool) {
	dist := make([]int, g.n)
	for i := range dist {
		dist[i] = math.MaxInt / 2 // 오버플로 방지
	}
	dist[start] = 0

	// V-1번 완화 (relaxation)
	for i := 0; i < g.n-1; i++ {
		updated := false
		for _, e := range g.edges {
			if dist[e.u] != math.MaxInt/2 && dist[e.u]+e.w < dist[e.v] {
				dist[e.v] = dist[e.u] + e.w
				updated = true
			}
		}
		if !updated {
			break // 더 이상 갱신이 없으면 일찍 종료
		}
	}

	// V번째 완화에서도 갱신이 일어나면 음수 사이클 존재
	for _, e := range g.edges {
		if dist[e.u] != math.MaxInt/2 && dist[e.u]+e.w < dist[e.v] {
			return nil, true // 음수 사이클 감지
		}
	}

	return dist, false
}