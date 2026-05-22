package main

import (
	"fmt"
	"bst"
)

func main() {
	t := &bst.BST[int]{}
	values := []int{5, 3, 7, 1, 4, 6, 8}
	for _, v := range values {
		t.Insert(v)
	}

	fmt.Println(t.Search(4))  // true
	fmt.Println(t.Search(9))  // false

	t.Delete(3)
	fmt.Println(t.Search(3))  // false

	// 중위 순회로 정렬된 결과 확인
	fmt.Println(t.InOrder()) // [1 4 5 6 7 8]
}