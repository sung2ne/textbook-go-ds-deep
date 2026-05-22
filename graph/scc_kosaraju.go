package graph

// Kosaraju는 Kosaraju 알고리즘으로 강한 연결 요소를 찾습니다.
// 각 SCC에 속하는 정점 목록의 슬라이스를 반환합니다.
func Kosaraju(g *SliceGraph) [][]int {
	// 역방향 그래프 생성
	rev := NewSliceGraph(g.n)
	for u := 0; u < g.n; u++ {
		for _, v := range g.Neighbors(u) {
			rev.AddEdge(v, u)
		}
	}

	
	// 1단계: 원본 그래프에서 DFS, 종료 순서 기록
	visited := make([]bool, g.n)
	finishOrder := make([]int, 0, g.n)

	var dfs1 func(v int)
	dfs1 = func(v int) {
		visited[v] = true
		for _, next := range g.Neighbors(v) {
			if !visited[next] {
				dfs1(next)
			}
		}
		finishOrder = append(finishOrder, v) // 종료 시 추가
	}

	for v := 0; v < g.n; v++ {
		if !visited[v] {
			dfs1(v)
		}
	}

	// 2단계: 역방향 그래프에서 종료 순서 역순으로 DFS
	visited2 := make([]bool, g.n)
	sccs := [][]int{}

	var dfs2 func(v int, scc *[]int)
	dfs2 = func(v int, scc *[]int) {
		visited2[v] = true
		*scc = append(*scc, v)
		for _, next := range rev.Neighbors(v) {
			if !visited2[next] {
				dfs2(next, scc)
			}
		}
	}

	// 종료 순서의 역순(=가장 늦게 종료된 정점부터)
	for i := len(finishOrder) - 1; i >= 0; i-- {
		v := finishOrder[i]
		if !visited2[v] {
			scc := []int{}
			dfs2(v, &scc)
			sccs = append(sccs, scc)
		}
	}
	

	return sccs
}