package atomic_pkg

import (
	"sync/atomic"
)

var (
	data   int
	hasData int32
)

// produce는 데이터를 준비하고 플래그를 세웁니다.
func produce() {
	
	data = 42
	// Store는 이전의 모든 쓰기가 보이도록 보장합니다 (happens-before)
	atomic.StoreInt32(&hasData, 1)
	
}

// consume은 플래그를 확인하고 데이터를 읽습니다.
func consume() int {
	
	// Load가 1을 보면, StoreInt32 이전의 data=42도 반드시 보입니다
	for atomic.LoadInt32(&hasData) == 0 {
		// 대기 (실제 코드에서는 runtime.Gosched() 추가 권장)
	}
	return data // 안전하게 42를 읽음
	
}