package main

import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println(unsafe.Sizeof(struct{}{})) // 0

	// map[T]bool vs map[T]struct{}
	// bool은 1바이트, struct{}는 0바이트
	// 원소가 많을수록 차이가 누적됨

	set := map[string]struct{}{
		"alice": {},
		"bob":   {},
	}

	// 존재 확인
	if _, ok := set["alice"]; ok {
		fmt.Println("alice exists")
	}

	// 추가
	set["carol"] = struct{}{}

	// 삭제
	delete(set, "bob")
}