package main

import "fmt"

// 두 레이아웃 비교
// 인터리브: key0, val0, key1, val1, ...
// 분리:     key0, key1, ..., val0, val1, ...

// 예: map[string]bool에서 키만 탐색할 때
// 인터리브: string(16B), bool(1B+7B패딩) = 24B씩 건너뜀
// 분리:     string(16B)씩 연속 접근 → 캐시 효율적

func main() {
	m := map[string]bool{
		"alice": true,
		"bob":   false,
		"carol": true,
	}
	for k, v := range m {
		fmt.Println(k, v)
	}
}