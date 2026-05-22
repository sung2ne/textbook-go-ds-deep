package main

import "fmt"

func storeInt(v interface{}) {
	_ = v
}

func storeStruct(v interface{}) {
	_ = v
}

type SmallStruct struct{ x int }
type LargeStruct struct{ data [100]int }

func main() {
	var i int = 42
	storeInt(i)                   // 스택에 있는 i가 interface{}로 boxing
	storeStruct(SmallStruct{42})  // 구조체가 힙으로 escape
	storeStruct(LargeStruct{})    // 구조체가 힙으로 escape

	fmt.Println("done")
}