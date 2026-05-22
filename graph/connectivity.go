package graph

// IsConnected는 무방향 그래프가 연결 그래프인지 확인합니다.
func IsConnected(g *SliceGraph) bool {
	if g.n == 0 {
		return true
	}
	visited := BFSIndexed(g, 0)
	return len(visited) == g.n
}

// ConnectedComponents는 각 연결 요소에 속하는 정점 목록을 반환합니다.
func ConnectedComponents(g *SliceGraph) [][]int {
	visited := make([]bool, g.n)
	components := [][]int{}

	
	for start := 0; start < g.n; start++ {
		if !visited[start] {
			// 이 시작점에서 도달 가능한 모든 정점 = 하나의 연결 요소
			component := []int{}
			queue := []int{start}
			visited[start] = true

			for len(queue) > 0 {
				cur := queue[0]
				queue = queue[1:]
				component = append(component, cur)

				for _, next := range g.Neighbors(cur) {
					if !visited[next] {
						visited[next] = true
						queue = append(queue, next)
					}
				}
			}

			components = append(components, component)
		}
	}
	

	return components
}