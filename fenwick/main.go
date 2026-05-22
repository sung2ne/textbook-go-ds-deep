package main

import (
	"fmt"
	"fenwick"
)

func main() {
	// 배열: [1, 3, 5, 7, 9, 11]
	data := []int{1, 3, 5, 7, 9, 11}
	f := fenwick.New(len(data))
	for i, v := range data {
		f.Update(i+1, v) // 1-based
	}

	fmt.Println(f.RangeQuery(1, 3)) // 9 (1+3+5)
	fmt.Println(f.RangeQuery(2, 5)) // 24 (3+5+7+9)

	f.Update(3, 4) // data[2] += 4 → 9
	fmt.Println(f.RangeQuery(1, 3)) // 13 (1+3+9)
}