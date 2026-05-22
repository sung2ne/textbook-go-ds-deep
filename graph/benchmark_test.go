package graph

import (
	"testing"
)

func BenchmarkListHasEdge(b *testing.B) {
	g := NewSliceGraph(1000)
	// 희소 그래프: 각 정점에 평균 5개의 간선
	for i := 0; i < 1000; i++ {
		for j := 0; j < 5; j++ {
			g.AddEdge(i, (i*7+j*13)%1000)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 이웃 리스트를 순회해서 500이 있는지 확인
		for _, v := range g.Neighbors(100) {
			if v == 500 {
				break
			}
		}
	}
}

func BenchmarkMatrixHasEdge(b *testing.B) {
	g := NewMatrixGraph(1000)
	for i := 0; i < 1000; i++ {
		for j := 0; j < 5; j++ {
			g.AddEdge(i, (i*7+j*13)%1000, 1)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = g.HasEdge(100, 500)
	}
}