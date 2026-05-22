package singly

// Node는 단방향 연결 리스트의 노드입니다
type Node[T any] struct {
	Value T
	Next  *Node[T]
}

// SinglyLinkedList는 제네릭 단방향 연결 리스트입니다
type SinglyLinkedList[T any] struct {
	head *Node[T]
	size int
}

// Len은 리스트의 원소 수를 반환합니다
func (l *SinglyLinkedList[T]) Len() int {
	return l.size
}

// IsEmpty는 리스트가 비었는지 반환합니다
func (l *SinglyLinkedList[T]) IsEmpty() bool {
	return l.size == 0
}