package btree

import (
	"fmt"
	"github.com/google/btree"
)

// Int는 btree.Item 인터페이스를 구현하는 정수 타입입니다.
type Int int

func (x Int) Less(than btree.Item) bool {
	return x < than.(Int)
}

func GoogleBTreeDemo() {
	tree := btree.New(32) // 차수 32 (데이터베이스 스타일)

	for i := 0; i < 100; i++ {
		tree.ReplaceOrInsert(Int(i))
	}

	fmt.Printf("크기: %d\n", tree.Len())

	// 범위 순회
	tree.AscendRange(Int(10), Int(20), func(item btree.Item) bool {
		fmt.Printf("%d ", item)
		return true
	})
	fmt.Println()
}