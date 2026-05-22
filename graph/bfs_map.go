package graph

// BFSMap은 맵 기반 방문 표시를 사용합니다.
// 정점이 임의의 정수일 때 유용합니다.
func BFSMap(g *Graph, start int) []int {
	visited := make(map[int]bool)
	order := []int{}

	
	queue := []int{start}
	visited[start] = true

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)

		for _, next := range g.Neighbors(cur) {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	

	return order
}