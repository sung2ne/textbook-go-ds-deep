package main

import (
	"fmt"
	"github.com/google/btree"
)

type Item struct {
	Key   int
	Value string
}

func (a Item) Less(b btree.Item) bool {
	return a.Key < b.(Item).Key
}

func main() {
	tree := btree.New(32) // degree=32, 각 노드 최대 64개 키

	// 삽입
	tree.ReplaceOrInsert(Item{3, "three"})
	tree.ReplaceOrInsert(Item{1, "one"})
	tree.ReplaceOrInsert(Item{4, "four"})
	tree.ReplaceOrInsert(Item{1, "ONE"}) // 기존 키 교체
	tree.ReplaceOrInsert(Item{5, "five"})

	// 오름차순 순회
	tree.Ascend(func(item btree.Item) bool {
		i := item.(Item)
		fmt.Printf("%d: %s\n", i.Key, i.Value)
		return true // false 반환 시 순회 중단
	})

	// 범위 조회 [2, 4]
	fmt.Println("\n범위 [2, 4]:")
	tree.AscendRange(Item{Key: 2}, Item{Key: 5}, func(item btree.Item) bool {
		i := item.(Item)
		fmt.Printf("%d: %s\n", i.Key, i.Value)
		return true
	})
}