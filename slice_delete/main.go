package main

import "fmt"

func deleteAt(s []int, i int) []int {
	// 뒤 원소를 앞으로 당기고 길이를 줄임
	return append(s[:i], s[i+1:]...)
}

func main() {
	s := []int{1, 2, 3, 4, 5}
	s = deleteAt(s, 2) // 인덱스 2(값 3) 삭제

	fmt.Println(s)     // [1 2 4 5]
	fmt.Println(cap(s)) // 5 — 용량은 줄지 않음

	// 함정: 원본 배열의 마지막 원소가 여전히 남아있음
	underlying := s[:cap(s)]
	fmt.Println(underlying) // [1 2 4 5 5] — 마지막 5가 두 개!
}