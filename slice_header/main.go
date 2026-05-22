package main

import (
	"fmt"
	"unsafe"
)

func main() {
	s := []int{1, 2, 3, 4, 5}

	// 슬라이스 헤더 크기 확인
	fmt.Println("슬라이스 헤더 크기:", unsafe.Sizeof(s)) // 24 (64비트 시스템)
	fmt.Println("len:", len(s), "cap:", cap(s))

	// 배열 리터럴로 슬라이스 생성
	fixed := [...]int{10, 20, 30, 40, 50}
	slice := fixed[1:4] // [20, 30, 40]

	fmt.Println("slice:", slice)
	fmt.Println("len:", len(slice), "cap:", cap(slice)) // len=3, cap=4
}