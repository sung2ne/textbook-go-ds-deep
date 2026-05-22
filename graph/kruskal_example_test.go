package graph

import (
	"fmt"
	"testing"
)

func TestKruskalExample(t *testing.T) {
	// 5개 도시(0~4), 간선 목록
	edges := []KruskalEdge{
		{0, 1, 2}, {0, 3, 6},
		{1, 2, 3}, {1, 3, 8}, {1, 4, 5},
		{2, 4, 7},
		{3, 4, 9},
	}

	mst, total := Kruskal(5, edges)
	fmt.Printf("MST 간선 수: %d, 총 가중치: %d\n", len(mst), total)
	for _, e := range mst {
		fmt.Printf("  %d -- %d (가중치: %d)\n", e.U, e.V, e.Weight)
	}
	// 출력:
	// MST 간선 수: 4, 총 가중치: 16
	//   0 -- 1 (가중치: 2)
	//   1 -- 2 (가중치: 3)
	//   1 -- 4 (가중치: 5)
	//   0 -- 3 (가중치: 6)
}