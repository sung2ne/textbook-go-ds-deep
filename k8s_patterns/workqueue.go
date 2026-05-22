package k8s_patterns

import "sync"

// SimpleWorkqueue는 중복 제거 작업 큐입니다.
// 실제: k8s.io/client-go/util/workqueue
type SimpleWorkqueue struct {
	mu      sync.Mutex
	queue   []string          // 처리 순서
	dirty   map[string]struct{} // 큐에 있는 항목 (중복 방지)
	processing map[string]struct{} // 처리 중인 항목
}


func NewSimpleWorkqueue() *SimpleWorkqueue {
	return &SimpleWorkqueue{
		dirty:      make(map[string]struct{}),
		processing: make(map[string]struct{}),
	}
}

// Add는 큐에 키를 추가합니다. 이미 있으면 무시합니다.
func (q *SimpleWorkqueue) Add(key string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, exists := q.dirty[key]; exists {
		return // 이미 큐에 있음
	}
	q.dirty[key] = struct{}{}
	q.queue = append(q.queue, key)
}

// Get은 다음 처리할 항목을 반환합니다.
func (q *SimpleWorkqueue) Get() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.queue) == 0 {
		return "", false
	}
	key := q.queue[0]
	q.queue = q.queue[1:]
	delete(q.dirty, key)
	q.processing[key] = struct{}{}
	return key, true
}

// Done은 항목 처리 완료를 알립니다.
func (q *SimpleWorkqueue) Done(key string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.processing, key)
}