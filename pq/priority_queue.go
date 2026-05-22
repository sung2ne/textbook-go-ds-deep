package pq

import "container/heap"

type Item[T any] struct {
	Value    T
	Priority int
}

type pqHeap[T any] []*Item[T]

func (h pqHeap[T]) Len() int            { return len(h) }
func (h pqHeap[T]) Less(i, j int) bool  { return h[i].Priority > h[j].Priority } // max-heap
func (h pqHeap[T]) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }

func (h *pqHeap[T]) Push(x any) {
	*h = append(*h, x.(*Item[T]))
}

func (h *pqHeap[T]) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil // GC
	*h = old[:n-1]
	return item
}

// PriorityQueue는 타입 안전한 우선순위 큐입니다
type PriorityQueue[T any] struct {
	h pqHeap[T]
}

func (pq *PriorityQueue[T]) Push(value T, priority int) {
	heap.Push(&pq.h, &Item[T]{Value: value, Priority: priority})
}

func (pq *PriorityQueue[T]) Pop() (*Item[T], bool) {
	if len(pq.h) == 0 {
		return nil, false
	}
	return heap.Pop(&pq.h).(*Item[T]), true
}

func (pq *PriorityQueue[T]) Len() int { return len(pq.h) }