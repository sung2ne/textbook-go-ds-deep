package main

import "fmt"

func main() {
	original := make([]int, 5, 10)
	for i := range original {
		original[i] = i
	}

	// 일반 슬라이싱 — 용량 공유
	sub1 := original[1:3]
	fmt.Println("sub1 cap:", cap(sub1)) // 9 (10 - 1)

	// Full slice expression — 용량 제한
	sub2 := original[1:3:3] // cap = 3-1 = 2
	fmt.Println("sub2 cap:", cap(sub2)) // 2

	// sub2에 append하면 용량 초과 → 새 배열 생성
	sub2 = append(sub2, 999)
	fmt.Println("original:", original) // [0 1 2 3 4] — 변하지 않음
}