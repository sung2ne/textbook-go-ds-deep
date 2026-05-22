package tree

// Height는 트리의 높이를 반환합니다
func Height[T any](root *TreeNode[T]) int {
	if root == nil {
		return 0
	}
	left := Height(root.Left)
	right := Height(root.Right)
	if left > right {
		return left + 1
	}
	return right + 1
}

// IsBalanced는 트리가 높이 균형인지 확인합니다
func IsBalanced[T any](root *TreeNode[T]) bool {
	var check func(*TreeNode[T]) int
	check = func(node *TreeNode[T]) int {
		if node == nil {
			return 0
		}
		left := check(node.Left)
		if left == -1 {
			return -1
		}
		right := check(node.Right)
		if right == -1 {
			return -1
		}
		diff := left - right
		if diff < -1 || diff > 1 {
			return -1 // 불균형
		}
		if left > right {
			return left + 1
		}
		return right + 1
	}
	return check(root) != -1
}