package graph

import "sort"

// KruskalEdge는 크루스칼 알고리즘에서 사용하는 간선입니다.
type KruskalEdge struct {
	U, V, Weight int
}


// Kruskal은 크루스칼 알고리즘으로 MST를 구합니다.
// 반환값은 MST에 포함된 간선 목록과 총 가중치입니다.
func Kruskal(n int, edges []KruskalEdge) ([]KruskalEdge, int) {
	// 간선을 가중치 오름차순으로 정렬
	sort.Slice(edges, func(i, j int) bool {
		return edges[i].Weight < edges[j].Weight
	})

	uf := NewUnionFind(n)
	mst := []KruskalEdge{}
	totalWeight := 0

	for _, e := range edges {
		// 사이클을 만들지 않는 간선만 MST에 추가
		if uf.Union(e.U, e.V) {
			mst = append(mst, e)
			totalWeight += e.Weight
			if len(mst) == n-1 {
				break // n-1개 간선이면 MST 완성
			}
		}
	}

	return mst, totalWeight
}