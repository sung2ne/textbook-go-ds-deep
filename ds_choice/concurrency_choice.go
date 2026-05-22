package ds_choice

import "sync"

// 단일 goroutine: 그냥 map
func singleGoroutine() {
	m := make(map[string]int)
	m["key"] = 1
}

// 다중 goroutine, 쓰기 드묾: sync.Map
func multiReadSingleWrite() {
	var m sync.Map
	m.Store("config", "value")
	m.Load("config")
}

// 다중 goroutine, 쓰기 빈번: map + RWMutex
func multiReadMultiWrite() {
	var mu sync.RWMutex
	m := make(map[string]int)

	read := func(key string) int {
		mu.RLock()
		defer mu.RUnlock()
		return m[key]
	}

	write := func(key string, val int) {
		mu.Lock()
		defer mu.Unlock()
		m[key] = val
	}

	_ = read
	_ = write
}

// 고성능 동시성: sharded map (여러 map + RWMutex로 분산)
type ShardedMap struct {
	shards [256]struct {
		mu sync.RWMutex
		m  map[string]int
	}
}

func (sm *ShardedMap) getShard(key string) int {
	// 첫 바이트로 샤드 선택 (간단한 예)
	if len(key) == 0 {
		return 0
	}
	return int(key[0]) % 256
}