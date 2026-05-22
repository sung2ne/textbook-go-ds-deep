package atomic_pkg

import (
	"fmt"
	"sync/atomic"
)

func AtomicPointerDemo() {
	
	var ap atomic.Pointer[Config]

	// Store: 포인터 원자적 저장
	ap.Store(&Config{MaxRetries: 3, Timeout: 30})

	// Load: 포인터 원자적 로드 (타입 캐스팅 불필요)
	cfg := ap.Load()
	fmt.Printf("Timeout: %d\n", cfg.Timeout)

	// Swap: 교환하고 이전 값 반환
	old := ap.Swap(&Config{MaxRetries: 5, Timeout: 60})
	fmt.Printf("이전 Timeout: %d\n", old.Timeout)

	// CompareAndSwap: 조건부 교환
	current := ap.Load()
	new := &Config{MaxRetries: 10, Timeout: 120}
	if ap.CompareAndSwap(current, new) {
		fmt.Println("CAS 성공")
	}
	
}