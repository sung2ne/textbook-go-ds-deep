package graph

import (
	"container/heap"
	"math"
)

// Heuristic은 v에서 목표까지의 추정 거리를 반환하는 함수 타입입니다.
type Heuristic func(v, goal int) int

// AStarItem은 A* 우선순위 큐 항목입니다.
type AStarItem struct {
	vertex int
	f      int // f = g + h (실제 거리 + 추정 거리)
	g      int // 시작점에서 현재까지 실제 거리
}

type AStarPQ []AStarItem

func (pq AStarPQ) Len() int            { return len(pq) }
func (pq AStarPQ) Less(i, j int) bool  { return pq[i].f < pq[j].f }
func (pq AStarPQ) Swap(i, j int)       { pq[i], pq[j] = pq[j], pq[i] }
func (pq *AStarPQ) Push(x interface{}) { *pq = append(*pq, x.(AStarItem)) }
func (pq *AStarPQ) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}


// AStar는 start에서 goal까지의 최단 거리를 반환합니다.
// h는 admissible heuristic (실제 거리를 과대평가하지 않아야 함)이어야 합니다.
func AStar(g *WeightedGraph, start, goal int, h Heuristic) int {
	dist := make([]int, g.n)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[start] = 0

	pq := &AStarPQ{{vertex: start, f: h(start, goal), g: 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(AStarItem)

		if cur.vertex == goal {
			return cur.g
		}

		if cur.g > dist[cur.vertex] {
			continue
		}

		for _, edge := range g.Neighbors(cur.vertex) {
			newG := dist[cur.vertex] + edge.Weight
			if newG < dist[edge.To] {
				dist[edge.To] = newG
				newF := newG + h(edge.To, goal)
				heap.Push(pq, AStarItem{vertex: edge.To, f: newF, g: newG})
			}
		}
	}

	return -1 // 도달 불가능
}