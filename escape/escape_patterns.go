package escape

import "fmt"

// ❌ interface{} 매개변수는 힙 할당 유발
func printAny(v interface{}) {
	fmt.Println(v)
}

// 인터페이스 변환 시 값이 힙으로 탈출
func pattern1() {
	
	x := 42
	printAny(x) // x가 interface{}로 박싱 → 힙 할당
	
}