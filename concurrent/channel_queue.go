package concurrent

// ChannelQueue는 버퍼드 channel을 큐로 사용합니다
type ChannelQueue[T any] struct {
	ch chan T
}

func NewChannelQueue[T any](capacity int) *ChannelQueue[T] {
	return &ChannelQueue[T]{ch: make(chan T, capacity)}
}

func (q *ChannelQueue[T]) Enqueue(item T) bool {
	select {
	case q.ch <- item:
		return true
	default:
		return false // 버퍼 가득 참
	}
}

func (q *ChannelQueue[T]) Dequeue() (T, bool) {
	select {
	case item := <-q.ch:
		return item, true
	default:
		var zero T
		return zero, false // 비어있음
	}
}

func (q *ChannelQueue[T]) Len() int {
	return len(q.ch)
}