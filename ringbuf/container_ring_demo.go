package ringbuf

import (
	"container/ring"
	"fmt"
)

func ContainerRingDemo() {
	// 크기 5인 원형 링 생성
	r := ring.New(5)

	// 값 채우기
	for i := 0; i < r.Len(); i++ {
		r.Value = i
		r = r.Next()
	}

	
	// 순회
	r.Do(func(v interface{}) {
		fmt.Print(v, " ")
	})
	fmt.Println()

	// 이동
	r = r.Move(2) // 2칸 앞으로
	fmt.Println("현재:", r.Value)

	// 링 분리/연결
	r2 := ring.New(3)
	for i := 0; i < 3; i++ {
		r2.Value = i * 10
		r2 = r2.Next()
	}
	// r의 현재 위치 뒤에 r2 연결
	r.Link(r2)
	fmt.Println("연결 후 길이:", r.Len())
	
}