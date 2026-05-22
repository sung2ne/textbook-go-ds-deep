package amortized

// 이 패턴은 매번 재할당을 유발합니다
func badPattern() {
	var s []int
	for i := 0; i < 1000; i++ {
		// append 후 길이를 1로 자름 — 용량이 1이 됨!
		s = append(s, i)[:1] // 이 슬라이싱이 문제
	}
}

// 올바른 패턴
func goodPattern() {
	s := make([]int, 0, 1000)
	for i := 0; i < 1000; i++ {
		s = append(s[:0], i) // 길이만 0으로, 용량 유지
	}
}