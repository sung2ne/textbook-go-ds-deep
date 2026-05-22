package gc_deep

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

// GCTuningDemo는 GOGC 조정 효과를 보여줍니다.
func GCTuningDemo() {
	
	// GOGC=200: 힙이 200% 성장해야 GC 실행 (GC 빈도 감소, 메모리 사용 증가)
	old := debug.SetGCPercent(200)
	defer debug.SetGCPercent(old)

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("NextGC: %dMB (GOGC=200)\n", m.NextGC/1024/1024)

	// GOGC=off: GC 완전 비활성화 (배치 처리에서 유용)
	// debug.SetGCPercent(-1)
	// defer debug.SetGCPercent(100)

	// 수동 GC
	// runtime.GC()

	// Go 1.19+: 메모리 목표 설정
	// debug.SetMemoryLimit(512 * 1024 * 1024) // 512MB 제한
	
}