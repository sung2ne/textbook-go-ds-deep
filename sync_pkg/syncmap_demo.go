package sync_pkg

import (
	"fmt"
	"sync"
)

func SyncMapDemo() {
	var m sync.Map

	
	// Store: dirty 맵에 씁니다 (mutex 획득)
	m.Store("key1", "value1")
	m.Store("key2", "value2")

	// Load: read 맵에서 먼저 찾습니다 (락 없음)
	// read 맵에 없으면 dirty 맵에서 찾습니다 (mutex 획득)
	if v, ok := m.Load("key1"); ok {
		fmt.Println("key1:", v)
	}

	// LoadOrStore: 없으면 저장, 있으면 기존 값 반환
	actual, loaded := m.LoadOrStore("key3", "value3")
	fmt.Printf("key3: %v, 기존값 있었나: %v\n", actual, loaded)

	// Delete
	m.Delete("key2")

	// Range: 모든 키-값 순회
	m.Range(func(key, value any) bool {
		fmt.Printf("  %v: %v\n", key, value)
		return true // false를 반환하면 중단
	})
	
}