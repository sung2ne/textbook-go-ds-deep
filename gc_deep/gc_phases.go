package gc_deep

import (
	"fmt"
	"runtime"
)

// GCPhasesDemo는 GC 단계를 관찰합니다.
func GCPhasesDemo() {
	var m runtime.MemStats

	
	// GC 이전
	runtime.ReadMemStats(&m)
	fmt.Printf("GC 전: HeapAlloc=%dMB, NumGC=%d\n",
		m.HeapAlloc/1024/1024, m.NumGC)

	// 많은 쓰레기 생성
	for i := 0; i < 1000; i++ {
		_ = make([]byte, 1024*1024) // 1MB씩 할당 후 버림
	}

	// 수동 GC 실행
	runtime.GC()

	runtime.ReadMemStats(&m)
	fmt.Printf("GC 후: HeapAlloc=%dMB, NumGC=%d\n",
		m.HeapAlloc/1024/1024, m.NumGC)
	fmt.Printf("최대 STW 시간: %dns\n", m.PauseNs[(m.NumGC+255)%256])
	
}