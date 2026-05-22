package graph

// BFSIndexed는 인덱스 기반 큐를 사용해 메모리 효율을 높인 BFS입니다.
func BFSIndexed(g *SliceGraph, start int) []int {
	visited := make([]bool, g.n)
	order := []int{}

	
	queue := make([]int, 0, g.n)
	queue = append(queue, start)
	visited[start] = true
	head := 0 // 큐의 앞 인덱스

	for head < len(queue) {
		cur := queue[head]
		head++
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