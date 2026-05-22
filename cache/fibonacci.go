package cache

// 피보나치 — 단순 재귀 (지수적 시간)
func FibSlow(n int) int {
	if n <= 1 {
		return n
	}
	return FibSlow(n-1) + FibSlow(n-2)
}

// 메모이제이션 — map으로 결과 캐시
func FibMemo(n int, memo map[int]int) int {
	if n <= 1 {
		return n
	}
	if v, ok := memo[n]; ok {
		return v
	}
	result := FibMemo(n-1, memo) + FibMemo(n-2, memo)
	memo[n] = result
	return result
}