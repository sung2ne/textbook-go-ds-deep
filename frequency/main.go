package main

import (
	"fmt"
	"slices"
	"strings"
)

func wordFrequency(text string) map[string]int {
	freq := make(map[string]int)
	for _, word := range strings.Fields(text) {
		freq[strings.ToLower(word)]++
	}
	return freq
}

func topN(freq map[string]int, n int) []string {
	type wf struct{ word string; count int }
	pairs := make([]wf, 0, len(freq))
	for w, c := range freq {
		pairs = append(pairs, wf{w, c})
	}
	slices.SortFunc(pairs, func(a, b wf) int {
		return b.count - a.count // 내림차순
	})

	result := make([]string, 0, n)
	for i := 0; i < n && i < len(pairs); i++ {
		result = append(result, fmt.Sprintf("%s:%d", pairs[i].word, pairs[i].count))
	}
	return result
}

func main() {
	text := "the quick brown fox jumps over the lazy dog the fox"
	freq := wordFrequency(text)
	fmt.Println(topN(freq, 3))
}