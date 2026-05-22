package queue

// 나쁜 큐 구현 — Dequeue가 O(n)
type BadQueue[T any] struct {
	items []T
}

func (q *BadQueue[T]) Enqueue(item T) {
	q.items = append(q.items, item)
}

func (q *BadQueue[T]) Dequeue() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	item := q.items[0]
	q.items = q.items[1:] // 모든 원소를 앞으로 당김 — O(n)!
	return item, true
}