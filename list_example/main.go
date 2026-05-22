package main

import (
	"container/list"
	"fmt"
)

func main() {
	l := list.New()

	// 원소 추가
	e1 := l.PushBack(1)
	e2 := l.PushBack(2)
	e3 := l.PushBack(3)
	_ = e2

	// 앞에 추가
	l.PushFront(0)

	// e3 앞에 삽입
	l.InsertBefore(2.5, e3)

	// 순회
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Printf("%v ", e.Value)
	}
	fmt.Println()
	// 0 1 2 2.5 3

	// 삭제
	l.Remove(e1)

	fmt.Println("len:", l.Len())

	// 역순 순회
	for e := l.Back(); e != nil; e = e.Prev() {
		fmt.Printf("%v ", e.Value)
	}
	fmt.Println()
}