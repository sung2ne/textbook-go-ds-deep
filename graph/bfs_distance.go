package graph

// BFSDistance는 start에서 각 정점까지의 최단 거리를 반환합니다.
// 도달 불가능한 정점의 거리는 -1입니다.
func BFSDistance(g *SliceGraph, start int) []int {
	dist := make([]int, g.n)
	for i := range dist {
		dist[i] = -1
	}

	
	dist[start] = 0
	queue := []int{start}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, next := range g.Neighbors(cur) {
			if dist[next] == -1 {
				dist[next] = dist[cur] + 1
				queue = append(queue, next)
			}
		}
	}
	

	return dist
}