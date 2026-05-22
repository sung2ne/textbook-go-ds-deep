package main

import "fmt"

func main() {
	s := "Hello, 세계"

	// 바이트 인덱싱 — O(1)
	fmt.Println(s[0]) // 72 (H의 ASCII 코드)
	fmt.Println(len(s)) // 13 (바이트 수, 문자 수가 아님!)

	// "세계"는 각 3바이트 — 한국어 한 글자 = 3바이트 (UTF-8)
	// H,e,l,l,o,,, = 7바이트 + 세(3) + 계(3) = 13바이트

	// 문자(rune) 수를 세려면
	runes := []rune(s)
	fmt.Println(len(runes)) // 9 (문자 수)
}