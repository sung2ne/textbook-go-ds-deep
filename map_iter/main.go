package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2, "c": 3}

	// 두 번 순회 — 순서가 다를 수 있음
	for k := range m {
		fmt.Print(k, " ")
	}
	fmt.Println()

	for k := range m {
		fmt.Print(k, " ")
	}
	fmt.Println()
}