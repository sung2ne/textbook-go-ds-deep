package main

import (
	"fmt"
	"unsafe"
)

// float64의 비트를 uint64로 해석
func float64bits(f float64) uint64 {
	return *(*uint64)(unsafe.Pointer(&f))
}

func main() {
	fmt.Printf("%064b\n", float64bits(1.0))
	// IEEE 754: 0 01111111111 0000000000000000000000000000000000000000000000000000
}