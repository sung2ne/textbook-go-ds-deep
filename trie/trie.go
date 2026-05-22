package trie

// TrieNode는 Trie의 노드입니다
type TrieNode struct {
	children map[rune]*TrieNode
	isEnd    bool // 이 노드에서 끝나는 단어가 있는가
}

type Trie struct {
	root *TrieNode
}

func New() *Trie {
	return &Trie{root: &TrieNode{children: make(map[rune]*TrieNode)}}
}

// Insert는 단어를 삽입합니다 — O(m)
func (t *Trie) Insert(word string) {
	curr := t.root
	for _, ch := range word {
		if _, ok := curr.children[ch]; !ok {
			curr.children[ch] = &TrieNode{children: make(map[rune]*TrieNode)}
		}
		curr = curr.children[ch]
	}
	curr.isEnd = true
}

// Search는 정확한 단어를 탐색합니다 — O(m)
func (t *Trie) Search(word string) bool {
	curr := t.root
	for _, ch := range word {
		if _, ok := curr.children[ch]; !ok {
			return false
		}
		curr = curr.children[ch]
	}
	return curr.isEnd
}

// StartsWith는 접두사를 가진 단어가 있는지 확인합니다 — O(m)
func (t *Trie) StartsWith(prefix string) bool {
	curr := t.root
	for _, ch := range prefix {
		if _, ok := curr.children[ch]; !ok {
			return false
		}
		curr = curr.children[ch]
	}
	return true
}