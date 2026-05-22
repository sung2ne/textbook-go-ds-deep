package graph

import "fmt"

const Inf = 1<<31 - 1

// MatrixGraph는 인접 행렬 그래프입니다.
type MatrixGraph struct {
	matrix [][]int
	n      int
}


// NewMatrixGraph는 n개의 정점을 가진 인접 행렬 그래프를 생성합니다.
// 모든 간선은 초기에 존재하지 않음(0)으로 설정됩니다.
func NewMatrixGraph(n int) *MatrixGraph {
	matrix := make([][]int, n)
	for i := range matrix {
		matrix[i] = make([]int, n)
	}
	return &MatrixGraph{matrix: matrix, n: n}
}

// AddEdge는 u에서 v로 가중치 w인 간선을 추가합니다.
func (g *MatrixGraph) AddEdge(u, v, w int) {
	g.matrix[u][v] = w
}

// HasEdge는 u에서 v로의 간선이 있는지 확인합니다. O(1).
func (g *MatrixGraph) HasEdge(u, v int) bool {
	return g.matrix[u][v] != 0
}

// Weight는 u에서 v로의 간선 가중치를 반환합니다. O(1).
func (g *MatrixGraph) Weight(u, v int) int {
	return g.matrix[u][v]
}

// Neighbors는 u와 연결된 모든 정점을 찾습니다. O(n).
func (g *MatrixGraph) Neighbors(u int) []int {
	neighbors := []int{}
	for v := 0; v < g.n; v++ {
		if g.matrix[u][v] != 0 {
			neighbors = append(neighbors, v)
		}
	}
	return neighbors
}

// Print는 행렬을 출력합니다.
func (g *MatrixGraph) Print() {
	for i := 0; i < g.n; i++ {
		for j := 0; j < g.n; j++ {
			fmt.Printf("%4d", g.matrix[i][j])
		}
		fmt.Println()
	}
}