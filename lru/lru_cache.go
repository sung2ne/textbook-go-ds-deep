package lru

import (
	"container/list"
	"sync"
)

// entry는 LRU 캐시의 항목입니다.
type entry struct {
	key   string
	value int
}

// LRUCache는 O(1) Get/Put을 지원하는 LRU 캐시입니다.
type LRUCache struct {
	cap  int
	mu   sync.Mutex
	list *list.List               // 사용 순서 (앞=최근, 뒤=오래됨)
	m    map[string]*list.Element // key → list 노드
}


// NewLRUCache는 용량 cap의 LRU 캐시를 생성합니다.
func NewLRUCache(cap int) *LRUCache {
	return &LRUCache{
		cap:  cap,
		list: list.New(),
		m:    make(map[string]*list.Element, cap),
	}
}

// Get은 키의 값을 반환합니다. 없으면 -1, false를 반환합니다.
// 접근한 항목을 "가장 최근 사용"으로 갱신합니다.
func (c *LRUCache) Get(key string) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.m[key]; ok {
		c.list.MoveToFront(el) // 앞으로 이동 = 최근 사용
		return el.Value.(*entry).value, true
	}
	return -1, false
}

// Put은 키-값 쌍을 저장합니다.
// 용량 초과 시 가장 오래된 항목(리스트 뒤)을 제거합니다.
func (c *LRUCache) Put(key string, value int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.m[key]; ok {
		// 이미 있으면 값 갱신하고 앞으로 이동
		el.Value.(*entry).value = value
		c.list.MoveToFront(el)
		return
	}

	// 용량 초과 시 가장 오래된 항목 제거
	if c.list.Len() == c.cap {
		oldest := c.list.Back()
		if oldest != nil {
			c.list.Remove(oldest)
			delete(c.m, oldest.Value.(*entry).key)
		}
	}

	// 새 항목을 앞에 추가
	el := c.list.PushFront(&entry{key: key, value: value})
	c.m[key] = el
}

// Len은 현재 캐시에 있는 항목 수를 반환합니다.
func (c *LRUCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.list.Len()
}