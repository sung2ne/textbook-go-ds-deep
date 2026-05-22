package main

import "fmt"

func modifyArray(arr [5]int) {
	arr[0] = 999 // 복사본을 수정, 원본에 영향 없음
}

func modifySlice(s []int) {
	s[0] = 999 // 원본 배열을 수정
}

func main() {
	arr := [5]int{1, 2, 3, 4, 5}
	modifyArray(arr)
	fmt.Println(arr[0]) // 1 — 변하지 않음

	s := []int{1, 2, 3, 4, 5}
	modifySlice(s)
	fmt.Println(s[0]) // 999 — 변함
}