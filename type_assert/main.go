package main

import "fmt"

func process(v interface{}) {
	// 단일 type assertion
	if s, ok := v.(string); ok {
		fmt.Println("string:", s)
		return
	}

	// type switch — 여러 타입 처리
	switch t := v.(type) {
	case int:
		fmt.Println("int:", t)
	case string:
		fmt.Println("string:", t)
	case []int:
		fmt.Println("[]int, len:", len(t))
	default:
		fmt.Printf("unknown: %T\n", t)
	}
}

func main() {
	process(42)
	process("hello")
	process([]int{1, 2, 3})
	process(3.14)
}