package skiplist

import (
	"cmp"
	"math/rand"
)

const maxLevel = 16
const probability = 0.5

// slNode는 Skip List의 노드입니다.
type slNode[K cmp.Ordered, V any] struct {
	key     K
	value   V
	forward []*slNode[K, V] // 각 레벨의 다음 노드
}

// SkipList는 정렬된 키-값 자료구조입니다.
type SkipList[K cmp.Ordered, V any] struct {
	head  *slNode[K, V]
	level int
	len   int
}


// NewSkipList는 빈 Skip List를 생성합니다.
func NewSkipList[K cmp.Ordered, V any]() *SkipList[K, V] {
	var zeroKey K
	var zeroVal V
	head := &slNode[K, V]{
		key:     zeroKey,
		value:   zeroVal,
		forward: make([]*slNode[K, V], maxLevel),
	}
	return &SkipList[K, V]{head: head, level: 1}
}

// randomLevel은 확률적으로 새 노드의 레벨을 결정합니다.
// 50% 확률로 레벨 증가, 최대 maxLevel.
func randomLevel() int {
	level := 1
	for level < maxLevel && rand.Float64() < probability {
		level++
	}
	return level
}

// Search는 키에 해당하는 값을 반환합니다.
func (sl *SkipList[K, V]) Search(key K) (V, bool) {
	cur := sl.head
	// 최고 레벨에서 시작해 내려오며 탐색
	for i := sl.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && cur.forward[i].key < key {
			cur = cur.forward[i] // 이 레벨에서 전진
		}
	}
	// 레벨 0에서 실제 확인
	cur = cur.forward[0]
	if cur != nil && cur.key == key {
		return cur.value, true
	}
	var zero V
	return zero, false
}

// Insert는 키-값 쌍을 삽입합니다.
func (sl *SkipList[K, V]) Insert(key K, value V) {
	// 각 레벨에서 삽입 위치 직전 노드 저장
	update := make([]*slNode[K, V], maxLevel)
	cur := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && cur.forward[i].key < key {
			cur = cur.forward[i]
		}
		update[i] = cur
	}

	cur = cur.forward[0]
	if cur != nil && cur.key == key {
		cur.value = value // 이미 있으면 값만 갱신
		return
	}

	// 새 노드 생성
	newLevel := randomLevel()
	if newLevel > sl.level {
		for i := sl.level; i < newLevel; i++ {
			update[i] = sl.head // 새 레벨의 직전은 head
		}
		sl.level = newLevel
	}

	newNode := &slNode[K, V]{
		key:     key,
		value:   value,
		forward: make([]*slNode[K, V], newLevel),
	}

	// 각 레벨에 노드 연결
	for i := 0; i < newLevel; i++ {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}
	sl.len++
}

// Delete는 키를 삭제합니다.
func (sl *SkipList[K, V]) Delete(key K) bool {
	update := make([]*slNode[K, V], maxLevel)
	cur := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && cur.forward[i].key < key {
			cur = cur.forward[i]
		}
		update[i] = cur
	}

	target := cur.forward[0]
	if target == nil || target.key != key {
		return false
	}

	for i := 0; i < sl.level; i++ {
		if update[i].forward[i] != target {
			break
		}
		update[i].forward[i] = target.forward[i]
	}

	// 불필요한 레벨 제거
	for sl.level > 1 && sl.head.forward[sl.level-1] == nil {
		sl.level--
	}
	sl.len--
	return true
}