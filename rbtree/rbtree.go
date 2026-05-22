package rbtree

const (
	Red   = true
	Black = false
)

type node[T any] struct {
	value  T
	color  bool
	left   *node[T]
	right  *node[T]
	parent *node[T]
}