package main

import "fmt"

func main() {
	// Go map의 내부 동작을 간접적으로 확인
	m := make(map[int]int)

	// 원소를 추가하면서 런타임 동작 관찰
	for i := 0; i < 100; i++ {
		m[i] = i * 2
	}

	// map의 실제 메모리 사용량은 runtime.MemStats로 확인 가능
	fmt.Println("len:", len(m))
}