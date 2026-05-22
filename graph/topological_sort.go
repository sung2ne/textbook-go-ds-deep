package graph

import "fmt"

// TopoGraph는 방향 그래프(위상 정렬용)입니다.
type TopoGraph struct {
	adj    [][]int
	inDeg  []int
	n      int
}

// NewTopoGraph는 n개의 정점을 가진 방향 그래프를 생성합니다.
func NewTopoGraph(n int) *TopoGraph {
	adj := make([][]int, n)
	for i := range adj {
		adj[i] = []int{}
	}
	return &TopoGraph{adj: adj, inDeg: make([]int, n), n: n}
}

// AddEdge는 u에서 v로 가는 간선을 추가합니다 (u가 v보다 먼저).
func (g *TopoGraph) AddEdge(u, v int) {
	g.adj[u] = append(g.adj[u], v)
	g.inDeg[v]++
}


// KahnSort는 Kahn 알고리즘으로 위상 정렬을 수행합니다.
// 사이클이 있으면 (nil, error)를 반환합니다.
func KahnSort(g *TopoGraph) ([]int, error) {
	inDeg := make([]int, g.n)
	copy(inDeg, g.inDeg) // 원본 수정 방지

	// 초기 큐: 진입 차수 0인 정점들
	queue := []int{}
	for v := 0; v < g.n; v++ {
		if inDeg[v] == 0 {
			queue = append(queue, v)
		}
	}

	order := []int{}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		order = append(order, v)

		// v를 그래프에서 "제거": 이웃의 진입 차수 감소
		for _, next := range g.adj[v] {
			inDeg[next]--
			if inDeg[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(order) != g.n {
		return nil, fmt.Errorf("그래프에 사이클이 있습니다: %d개의 정점이 위상 정렬에 포함되지 않았습니다", g.n-len(order))
	}

	return order, nil
}