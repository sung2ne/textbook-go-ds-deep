package main

import (
	"fmt"
	"generic_set"
)

func main() {
	a := generic_set.New("apple", "banana", "cherry")
	b := generic_set.New("banana", "cherry", "date")

	fmt.Println("합집합:", generic_set.Union(a, b))
	fmt.Println("교집합:", generic_set.Intersection(a, b))
	fmt.Println("차집합(a-b):", generic_set.Difference(a, b))
}