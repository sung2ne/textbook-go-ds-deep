package main

import (
	"fmt"
	"generics"
)

func main() {
	var intStack generics.Stack[int]
	intStack.Push(1)
	intStack.Push(2)
	v, _ := intStack.Pop()
	fmt.Println(v) // 2

	var strStack generics.Stack[string]
	strStack.Push("hello")
	strStack.Push("world")
	s, _ := strStack.Pop()
	fmt.Println(s) // world
}