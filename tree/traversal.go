package tree

// PreOrder는 전위 순회로 값을 수집합니다
func PreOrder[T any](root *TreeNode[T]) []T {
	var result []T
	var traverse func(*TreeNode[T])
	traverse = func(node *TreeNode[T]) {
		if node == nil {
			return
		}
		result = append(result, node.Value)
		traverse(node.Left)
		traverse(node.Right)
	}
	traverse(root)
	return result
}

// InOrder는 중위 순회로 값을 수집합니다
func InOrder[T any](root *TreeNode[T]) []T {
	var result []T
	var traverse func(*TreeNode[T])
	traverse = func(node *TreeNode[T]) {
		if node == nil {
			return
		}
		traverse(node.Left)
		result = append(result, node.Value)
		traverse(node.Right)
	}
	traverse(root)
	return result
}

// LevelOrder는 레벨 순회(BFS)로 값을 수집합니다
func LevelOrder[T any](root *TreeNode[T]) [][]T {
	if root == nil {
		return nil
	}
	var result [][]T
	queue := []*TreeNode[T]{root}

	for len(queue) > 0 {
		levelSize := len(queue)
		level := make([]T, 0, levelSize)

		for i := 0; i < levelSize; i++ {
			node := queue[0]
			queue = queue[1:]
			level = append(level, node.Value)
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		result = append(result, level)
	}
	return result
}