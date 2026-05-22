package main

import (
	"fmt"
	"unsafe"
)

type Example struct {
	A int8   // 1바이트
	B int64  // 8바이트
	C int8   // 1바이트
}

func main() {
	var e Example
	fmt.Println("Sizeof(Example):", unsafe.Sizeof(e))         // 24 (패딩 포함)
	fmt.Println("Offsetof(A):", unsafe.Offsetof(e.A))         // 0
	fmt.Println("Offsetof(B):", unsafe.Offsetof(e.B))         // 8 (정렬 때문에)
	fmt.Println("Offsetof(C):", unsafe.Offsetof(e.C))         // 16

	// 필드 순서를 바꾸면 패딩이 줄어듦
	type Optimized struct {
		B int64
		A int8
		C int8
	}
	var o Optimized
	fmt.Println("Sizeof(Optimized):", unsafe.Sizeof(o)) // 16
}