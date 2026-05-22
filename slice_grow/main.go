package main

import "fmt"

func main() {
	var s []int
	prevCap := 0

	for i := 0; i <= 2048; i++ {
		s = append(s, i)
		if cap(s) != prevCap {
			ratio := float64(cap(s)) / float64(max(prevCap, 1))
			fmt.Printf("len=%5d  cap=%5d  ratio=%.2f\n", len(s), cap(s), ratio)
			prevCap = cap(s)
		}
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}