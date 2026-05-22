package bst

import "cmp"

type node[T cmp.Ordered] struct {
	value T
	left  *node[T]
	right *node[T]
}

// BST는 제네릭 이진 탐색 트리입니다
type BST[T cmp.Ordered] struct {
	root *node[T]
	size int
}

// Insert는 값을 삽입합니다 — O(h), h는 트리 높이
func (t *BST[T]) Insert(value T) {
	t.root = insert(t.root, value)
	t.size++
}

func insert[T cmp.Ordered](n *node[T], value T) *node[T] {
	if n == nil {
		return &node[T]{value: value}
	}
	switch cmp.Compare(value, n.value) {
	case -1:
		n.left = insert(n.left, value)
	case 1:
		n.right = insert(n.right, value)
	// 0: 중복 값은 무시
	}
	return n
}

// Search는 값을 탐색합니다 — O(h)
func (t *BST[T]) Search(value T) bool {
	curr := t.root
	for curr != nil {
		switch cmp.Compare(value, curr.value) {
		case -1:
			curr = curr.left
		case 1:
			curr = curr.right
		default:
			return true
		}
	}
	return false
}