package main

import "fmt"

func main() {
	original := []int{1, 2, 3, 4, 5}
	sub := original[1:4] // [2, 3, 4]

	fmt.Println("sub 수정 전:", original) // [1 2 3 4 5]

	sub[0] = 999 // sub[0]은 original[1]과 같은 메모리!

	fmt.Println("sub 수정 후:", original) // [1 999 3 4 5]
}