package main

// 포인터 반환 — x가 함수를 탈출
func newInt(v int) *int {
	x := v
	return &x // x에 대한 포인터가 함수 밖으로 나감
}

// 반환하지 않음 — x는 스택에 남음
func localInt(v int) int {
	x := v
	return x // 값 복사, x는 스택에 있어도 됨
}