package tree

// InOrderIterative는 명시적 스택을 사용한 중위 순회입니다
func InOrderIterative[T any](root *TreeNode[T]) []T {
	var result []T
	var stack []*TreeNode[T]
	curr := root

	for curr != nil || len(stack) > 0 {
		// 가장 왼쪽까지 이동
		for curr != nil {
			stack = append(stack, curr)
			curr = curr.Left
		}
		// 스택에서 꺼내서 처리
		curr = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		result = append(result, curr.Value)
		// 오른쪽 서브트리로 이동
		curr = curr.Right
	}
	return result
}