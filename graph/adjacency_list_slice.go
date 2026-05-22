package graph

// SliceGraph는 슬라이스 기반 인접 리스트 그래프입니다.
// 정점은 0부터 n-1까지의 정수입니다.
type SliceGraph struct {
	adj [][]int
	n   int
}


// NewSliceGraph는 n개의 정점을 가진 빈 그래프를 생성합니다.
func NewSliceGraph(n int) *SliceGraph {
	adj := make([][]int, n)
	for i := range adj {
		adj[i] = []int{}
	}
	return &SliceGraph{adj: adj, n: n}
}

// AddEdge는 u에서 v로 가는 간선을 추가합니다.
func (g *SliceGraph) AddEdge(u, v int) {
	g.adj[u] = append(g.adj[u], v)
}

// Neighbors는 u와 연결된 정점 목록을 반환합니다.
func (g *SliceGraph) Neighbors(u int) []int {
	return g.adj[u]
}