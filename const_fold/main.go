package main

import "fmt"

const (
	KB = 1024
	MB = KB * 1024  // 컴파일 타임에 1048576으로 계산됨
	GB = MB * 1024  // 컴파일 타임에 1073741824로 계산됨
)

func main() {
	size := GB * 2  // 컴파일 타임에 2147483648로 계산됨
	fmt.Println(size)

	// 죽은 코드 제거
	if false {
		fmt.Println("이 코드는 컴파일 결과에 포함되지 않음")
	}
}