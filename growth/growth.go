package growth

import "fmt"

// 슬라이스가 어떻게 성장하는지 추적
func TrackGrowth(n int) {
	s := make([]int, 0)
	prevCap := 0

	for i := 0; i < n; i++ {
		s = append(s, i)
		if cap(s) != prevCap {
			fmt.Printf("len=%4d  cap=%4d  (새 배열 할당)\n", len(s), cap(s))
			prevCap = cap(s)
		}
	}
}