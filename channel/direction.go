package channel

import "fmt"

// producer는 송신만 가능한 채널을 받습니다.
func producer(out chan<- int) {
	for i := 0; i < 5; i++ {
		out <- i
	}
	close(out)
}

// consumer는 수신만 가능한 채널을 받습니다.
func consumer(in <-chan int) {
	for v := range in {
		fmt.Println(v)
	}
}

// DirectionDemo는 채널 방향 타입을 보여줍니다.
func DirectionDemo() {
	
	ch := make(chan int, 10)

	go producer(ch) // chan int → chan<- int 자동 변환
	consumer(ch)    // chan int → <-chan int 자동 변환
	
}