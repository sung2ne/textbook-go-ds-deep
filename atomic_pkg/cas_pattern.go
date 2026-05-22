package atomic_pkg

import (
	"fmt"
	"sync/atomic"
)

// AtomicMax는 원자적으로 최댓값을 업데이트합니다.
// CAS 루프 패턴을 사용합니다.
func AtomicMax(addr *int64, val int64) {
	
	for {
		cur := atomic.LoadInt64(addr)
		if val <= cur {
			return // 현재 값이 더 크거나 같으면 업데이트 불필요
		}
		// CAS: cur → val로 바꾸기 시도
		if atomic.CompareAndSwapInt64(addr, cur, val) {
			return // 성공
		}
		// 실패: 다른 goroutine이 먼저 바꿨음. 재시도
	}
	
}

func CASDemo() {
	var maxVal int64

	results := []int64{3, 7, 2, 9, 1, 5}
	for _, v := range results {
		AtomicMax(&maxVal, v)
	}
	fmt.Println("최댓값:", atomic.LoadInt64(&maxVal)) // 9
}