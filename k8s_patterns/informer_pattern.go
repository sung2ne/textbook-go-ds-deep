package k8s_patterns

import (
	"sync"
)

// ThreadSafeStore는 Kubernetes informer 캐시의 단순화 버전입니다.
// 실제 구현: k8s.io/client-go/tools/cache
type ThreadSafeStore struct {
	mu    sync.RWMutex
	items map[string]interface{}          // key → object
	index map[string]map[string]struct{}  // indexName → set of keys
}


// Add는 객체를 캐시에 추가하고 인덱스를 업데이트합니다.
func (s *ThreadSafeStore) Add(key string, obj interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[key] = obj
}

// Get은 키로 객체를 조회합니다.
func (s *ThreadSafeStore) Get(key string) (interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	obj, ok := s.items[key]
	return obj, ok
}

// List는 모든 객체를 반환합니다.
func (s *ThreadSafeStore) List() []interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]interface{}, 0, len(s.items))
	for _, v := range s.items {
		result = append(result, v)
	}
	return result
}