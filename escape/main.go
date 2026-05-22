package main

// Case 1: 스택 할당
func noEscape() int {
	x := 42
	return x
}

// Case 2: 힙 할당 — 포인터가 함수 밖으로 나감
func escapeToHeap() *int {
	x := 42
	return &x // x가 함수를 탈출(escape)
}

// Case 3: 인터페이스로 박싱 — 힙 할당
func escapeViaInterface() interface{} {
	x := 42
	return x // interface{}로 변환 시 heap으로 escape
}

// Case 4: 클로저 캡처 — 힙 할당
func escapeViaClosure() func() int {
	x := 42
	return func() int { return x } // x가 클로저에 캡처됨
}

func main() {
	_ = noEscape()
	_ = escapeToHeap()
	_ = escapeViaInterface()
	_ = escapeViaClosure()
}