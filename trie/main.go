package main

import (
	"fmt"
	"trie"
)

func main() {
	t := trie.New()
	words := []string{"apple", "app", "application", "apply", "banana", "band"}
	for _, w := range words {
		t.Insert(w)
	}

	fmt.Println(t.Search("app"))         // true
	fmt.Println(t.Search("ap"))          // false
	fmt.Println(t.StartsWith("app"))     // true

	suggestions := t.Autocomplete("app")
	fmt.Println(suggestions) // [app apple application apply]
}