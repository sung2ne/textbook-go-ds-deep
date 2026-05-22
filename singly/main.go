package main

import (
	"fmt"
	"singly"
)

func main() {
	var l singly.SinglyLinkedList[int]

	l.PushFront(3)
	l.PushFront(2)
	l.PushFront(1)
	l.PushBack(4)
	l.PushBack(5)

	fmt.Println(l.ToSlice()) // [1 2 3 4 5]
	fmt.Println("len:", l.Len())

	v, ok := l.PopFront()
	fmt.Println(v, ok) // 1 true

	fmt.Println(l.ToSlice()) // [2 3 4 5]

	// 비교 가능한 타입 탐색
	fmt.Println(singly.Contains(&l, 3)) // true
	fmt.Println(singly.Contains(&l, 9)) // false
}