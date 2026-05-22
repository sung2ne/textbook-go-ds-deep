package trie

// Autocomplete는 접두사로 시작하는 모든 단어를 반환합니다
func (t *Trie) Autocomplete(prefix string) []string {
	curr := t.root
	for _, ch := range prefix {
		node, ok := curr.children[ch]
		if !ok {
			return nil
		}
		curr = node
	}

	var results []string
	var dfs func(*TrieNode, string)
	dfs = func(node *TrieNode, path string) {
		if node.isEnd {
			results = append(results, path)
		}
		for ch, child := range node.children {
			dfs(child, path+string(ch))
		}
	}
	dfs(curr, prefix)
	return results
}