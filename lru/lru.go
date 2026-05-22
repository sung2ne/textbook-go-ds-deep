package lru

import "doubly"

type entry struct {
	key   string
	value any
}

// LRUCache는 Least Recently Used 캐시입니다
type LRUCache struct {
	cap   int
	list  *doubly.List[entry]
	index map[string]*doubly.Element[entry]
}

func New(cap int) *LRUCache {
	return &LRUCache{
		cap:   cap,
		list:  doubly.New[entry](),
		index: make(map[string]*doubly.Element[entry], cap),
	}
}

func (c *LRUCache) Get(key string) (any, bool) {
	if e, ok := c.index[key]; ok {
		c.list.MoveToFront(e) // 최근 접근으로 이동
		return e.Value.value, true
	}
	return nil, false
}

func (c *LRUCache) Put(key string, value any) {
	if e, ok := c.index[key]; ok {
		c.list.MoveToFront(e)
		e.Value.value = value
		return
	}

	// 용량 초과 시 가장 오래된 원소 제거
	if c.list.Len() >= c.cap {
		oldest := c.list.Back()
		if oldest != nil {
			c.list.Remove(oldest)
			delete(c.index, oldest.Value.key)
		}
	}

	e := c.list.PushFront(entry{key: key, value: value})
	c.index[key] = e
}