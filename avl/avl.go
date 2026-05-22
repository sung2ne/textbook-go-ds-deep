package avl

import "cmp"

type node[T cmp.Ordered] struct {
	value  T
	left   *node[T]
	right  *node[T]
	height int
}

func height[T cmp.Ordered](n *node[T]) int {
	if n == nil {
		return 0
	}
	return n.height
}

func updateHeight[T cmp.Ordered](n *node[T]) {
	lh := height(n.left)
	rh := height(n.right)
	if lh > rh {
		n.height = lh + 1
	} else {
		n.height = rh + 1
	}
}

func balanceFactor[T cmp.Ordered](n *node[T]) int {
	return height(n.left) - height(n.right)
}