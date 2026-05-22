package lru

import (
	lru "github.com/hashicorp/golang-lru/v2"
)

// HashicorpLRUDemo는 hashicorp/golang-lru를 사용합니다.
func HashicorpLRUDemo() {
	// 타입 파라미터로 키/값 타입 지정 (Go 1.18+)
	cache, _ := lru.New[string, int](128)

	cache.Add("key1", 100)
	cache.Add("key2", 200)

	if v, ok := cache.Get("key1"); ok {
		_ = v
	}

	// LRU 정보
	_ = cache.Len()
	keys := cache.Keys()
	_ = keys
}