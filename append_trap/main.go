package main

import "fmt"

func main() {
	original := make([]int, 3, 5) // len=3, cap=5
	original[0], original[1], original[2] = 1, 2, 3

	sub := original[:2] // [1, 2] — cap=5 (원본 용량 공유!)
	fmt.Println("sub cap:", cap(sub)) // 5

	// 아직 여유가 있어서 새 배열을 만들지 않음
	sub = append(sub, 999)
	fmt.Println("original[2]:", original[2]) // 999! original이 수정됨

	// 용량 초과 시에는 새 배열이 만들어짐
	sub2 := original[:2]
	for i := 0; i < 10; i++ {
		sub2 = append(sub2, i) // 어느 순간 cap 초과 → 새 배열
	}
	sub2[0] = 777
	fmt.Println("original[0]:", original[0]) // 1 — 이제 분리됨
}