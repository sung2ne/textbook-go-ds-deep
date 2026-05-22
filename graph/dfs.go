package graph

// DFS는 시작 정점 start에서 DFS로 탐색합니다.
// 방문 순서를 반환합니다.
func DFS(g *SliceGraph, start int) []int {
	visited := make([]bool, g.n)
	order := []int{}

	
	var dfs func(v int)
	dfs = func(v int) {
		visited[v] = true
		order = append(order, v)
		for _, next := range g.Neighbors(v) {
			if !visited[next] {
				dfs(next)
			}
		}
	}

	dfs(start)
	

	return order
}