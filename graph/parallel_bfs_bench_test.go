package graph

import (
	"runtime"
	"testing"
)

// 테스트용 대형 그래프 생성
func buildLargeGraph(n int) *SliceGraph {
	g := NewSliceGraph(n)
	// BFS 트리처럼 각 노드에 3개의 자식 연결
	for i := 0; i < n/3; i++ {
		if 3*i+1 < n {
			g.AddEdge(i, 3*i+1)
		}
		if 3*i+2 < n {
			g.AddEdge(i, 3*i+2)
		}
		if 3*i+3 < n {
			g.AddEdge(i, 3*i+3)
		}
	}
	return g
}

func BenchmarkSequentialBFS(b *testing.B) {
	g := buildLargeGraph(100_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BFSIndexed(g, 0)
	}
}

func BenchmarkParallelBFS4(b *testing.B) {
	g := buildLargeGraph(100_000)
	workers := runtime.GOMAXPROCS(0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ParallelBFS(g, 0, workers)
	}
}