package concurrent

import "sync"

// MutexQueue는 mutex로 보호되는 무제한 큐입니다
type MutexQueue[T any] struct {
	mu    sync.Mutex
	items []T
}

func (q *MutexQueue[T]) Enqueue(item T) {
	q.mu.Lock()
	q.items = append(q.items, item)
	q.mu.Unlock()
}

func (q *MutexQueue[T]) Dequeue() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}