package main

//go:noinline — 이 지시어로 인라이닝을 강제로 막을 수 있음
func addNoInline(a, b int) int {
	return a + b
}

// 인라이닝 가능한 짧은 함수
func add(a, b int) int {
	return a + b
}

func main() {
	result1 := addNoInline(3, 4)
	result2 := add(3, 4) // 컴파일 후 result2 := 3 + 4 와 동일
	_, _ = result1, result2
}