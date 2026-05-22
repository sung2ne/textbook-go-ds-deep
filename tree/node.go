package tree

// TreeNode는 이진 트리의 노드입니다
type TreeNode[T any] struct {
	Value T
	Left  *TreeNode[T]
	Right *TreeNode[T]
}

// NewNode는 새 노드를 생성합니다
func NewNode[T any](value T) *TreeNode[T] {
	return &TreeNode[T]{Value: value}
}