package graph

// DFSIterative는 명시적 스택을 사용한 DFS입니다.
func DFSIterative(g *SliceGraph, start int) []int {
	visited := make([]bool, g.n)
	order := []int{}

	
	stack := []int{start}

	for len(stack) > 0 {
		// pop: 스택 뒤에서 꺼내기
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[cur] {
			continue
		}
		visited[cur] = true
		order = append(order, cur)

		// 이웃을 역순으로 push해야 재귀 DFS와 동일한 순서가 됩니다
		neighbors := g.Neighbors(cur)
		for i := len(neighbors) - 1; i >= 0; i-- {
			if !visited[neighbors[i]] {
				stack = append(stack, neighbors[i])
			}
		}
	}
	

	return order
}