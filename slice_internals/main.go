package main

import "fmt"

func main() {
	// 다양한 슬라이스 생성
	var s1 []int                     // nil 슬라이스
	s2 := make([]int, 5)            // len=5, cap=5
	s3 := make([]int, 3, 10)        // len=3, cap=10
	s4 := []int{1, 2, 3}            // len=3, cap=3

	printSlice("s1(nil)", s1)
	printSlice("s2(make 5)", s2)
	printSlice("s3(make 3,10)", s3)
	printSlice("s4(literal)", s4)

	// sub-slice
	s5 := s4[1:3]
	printSlice("s5(s4[1:3])", s5)
}

func printSlice(name string, s []int) {
	fmt.Printf("%-20s len=%d  cap=%d  nil=%v\n",
		name, len(s), cap(s), s == nil)
}