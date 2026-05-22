package graph

// Graph는 방향 그래프를 인접 리스트로 표현합니다.
type Graph struct {
	adj map[int][]int
}


// NewGraph는 빈 그래프를 생성합니다.
func NewGraph() *Graph {
	return &Graph{adj: make(map[int][]int)}
}

// AddEdge는 u에서 v로 가는 간선을 추가합니다.
func (g *Graph) AddEdge(u, v int) {
	g.adj[u] = append(g.adj[u], v)
}

// Neighbors는 u와 연결된 정점 목록을 반환합니다.
func (g *Graph) Neighbors(u int) []int {
	return g.adj[u]
}

// Vertices는 모든 정점의 목록을 반환합니다.
func (g *Graph) Vertices() []int {
	vertices := make([]int, 0, len(g.adj))
	for v := range g.adj {
		vertices = append(vertices, v)
	}
	return vertices
}