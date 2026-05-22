package graph

import "fmt"

// Edge는 가중치 있는 간선을 나타냅니다.
type Edge struct {
	To     int
	Weight int
}

// WeightedGraph는 가중치 있는 방향 그래프입니다.
type WeightedGraph struct {
	adj [][]Edge
	n   int
}


// NewWeightedGraph는 n개의 정점을 가진 가중치 그래프를 생성합니다.
func NewWeightedGraph(n int) *WeightedGraph {
	adj := make([][]Edge, n)
	for i := range adj {
		adj[i] = []Edge{}
	}
	return &WeightedGraph{adj: adj, n: n}
}

// AddEdge는 u에서 v로 가중치 w인 간선을 추가합니다.
func (g *WeightedGraph) AddEdge(u, v, w int) {
	g.adj[u] = append(g.adj[u], Edge{To: v, Weight: w})
}

// Neighbors는 u에서 나가는 간선 목록을 반환합니다.
func (g *WeightedGraph) Neighbors(u int) []Edge {
	return g.adj[u]
}

// Print는 그래프 구조를 출력합니다.
func (g *WeightedGraph) Print() {
	for u := 0; u < g.n; u++ {
		fmt.Printf("%d -> ", u)
		for i, e := range g.adj[u] {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("%d(w=%d)", e.To, e.Weight)
		}
		fmt.Println()
	}
}