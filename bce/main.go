package main

func sumAll(data []int) int {
	total := 0
	for i := range data {
		total += data[i] // 범위 내임을 컴파일러가 알아서 체크 제거
	}
	return total
}

// 반복문 없이 명시적 접근 — 런타임 체크 발생
func getFirst(data []int) int {
	return data[0] // 빈 슬라이스면 패닉, 런타임에 확인
}