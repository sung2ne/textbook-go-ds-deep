package graph

// BFS는 시작 정점 start에서 BFS로 탐색합니다.
// 방문 순서를 반환합니다.
func BFS(g *SliceGraph, start int) []int {
	visited := make([]bool, g.n)
	order := []int{}

	
	queue := []int{start}
	visited[start] = true

	for len(queue) > 0 {
		// dequeue: 슬라이스 앞에서 꺼내기
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)

		// 이웃을 큐에 추가
		for _, next := range g.Neighbors(cur) {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	

	return order
}