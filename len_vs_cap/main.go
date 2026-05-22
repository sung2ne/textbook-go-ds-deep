package main

import "fmt"

func main() {
	// make로 버퍼 미리 확보
	buf := make([]byte, 0, 1024) // len=0, cap=1024

	// 데이터 추가 — 재할당 없이
	for i := 0; i < 512; i++ {
		buf = append(buf, byte(i))
	}
	fmt.Println(len(buf), cap(buf)) // 512, 1024

	// 슬라이싱으로 버퍼 재사용
	buf = buf[:0] // len=0으로 리셋, cap=1024 유지
	// 내부 배열은 그대로, 길이만 0으로
	fmt.Println(len(buf), cap(buf)) // 0, 1024

	// 다시 사용 — 재할당 없이
	for i := 0; i < 512; i++ {
		buf = append(buf, byte(i*2))
	}
	fmt.Println(len(buf), cap(buf)) // 512, 1024
}