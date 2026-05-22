package graph

import (
	"container/heap"
	"math"
)

// DijkstraPath는 start에서 end까지의 최단 경로를 반환합니다.
// 도달 불가능하면 nil을 반환합니다.
func DijkstraPath(g *WeightedGraph, start, end int) []int {
	dist := make([]int, g.n)
	prev := make([]int, g.n)
	for i := range dist {
		dist[i] = math.MaxInt
		prev[i] = -1
	}
	dist[start] = 0

	
	pq := &PriorityQueue{{vertex: start, dist: 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(Item)
		if cur.dist > dist[cur.vertex] {
			continue
		}
		for _, edge := range g.Neighbors(cur.vertex) {
			newDist := dist[cur.vertex] + edge.Weight
			if newDist < dist[edge.To] {
				dist[edge.To] = newDist
				prev[edge.To] = cur.vertex // 직전 정점 기록
				heap.Push(pq, Item{vertex: edge.To, dist: newDist})
			}
		}
	}

	if dist[end] == math.MaxInt {
		return nil // 도달 불가능
	}

	// end에서 start까지 역추적
	path := []int{}
	for v := end; v != -1; v = prev[v] {
		path = append(path, v)
	}
	// 뒤집기
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	

	return path
}