package main

import "fmt"

func main() {
	s := "AB세계"

	// byte 인덱스로 순회
	fmt.Println("byte 순회:")
	for i := 0; i < len(s); i++ {
		fmt.Printf("  s[%d] = %d\n", i, s[i])
	}

	// rune으로 순회 (range가 자동으로 UTF-8 디코딩)
	fmt.Println("\nrune 순회:")
	for i, r := range s {
		fmt.Printf("  s[%d] = %c (U+%04X)\n", i, r, r)
	}
}