package btree

import "fmt"

const minDegree = 2 // t=2: 최소 차수, B-Tree의 기본 예제

// bNode는 B-Tree 노드입니다.
type bNode struct {
	keys     []int
	children []*bNode
	leaf     bool
}

// BTree는 B-Tree입니다.
type BTree struct {
	root *bNode
	t    int // 최소 차수
}

// NewBTree는 최소 차수 t의 B-Tree를 생성합니다.
func NewBTree(t int) *BTree {
	if t < 2 {
		t = 2
	}
	root := &bNode{leaf: true}
	return &BTree{root: root, t: t}
}


// Search는 키를 찾아 (노드, 인덱스)를 반환합니다.
func (bt *BTree) Search(key int) (*bNode, int) {
	return search(bt.root, key)
}

func search(node *bNode, key int) (*bNode, int) {
	i := 0
	for i < len(node.keys) && key > node.keys[i] {
		i++
	}
	if i < len(node.keys) && key == node.keys[i] {
		return node, i
	}
	if node.leaf {
		return nil, -1
	}
	return search(node.children[i], key)
}

// Insert는 키를 삽입합니다.
func (bt *BTree) Insert(key int) {
	root := bt.root
	if len(root.keys) == 2*bt.t-1 {
		// 루트가 가득 찼으면 루트 분할
		newRoot := &bNode{leaf: false}
		newRoot.children = append(newRoot.children, bt.root)
		bt.splitChild(newRoot, 0)
		bt.root = newRoot
	}
	bt.insertNonFull(bt.root, key)
}

// splitChild는 parent.children[i]를 분할합니다.
func (bt *BTree) splitChild(parent *bNode, i int) {
	t := bt.t
	fullChild := parent.children[i]
	newChild := &bNode{leaf: fullChild.leaf}

	// 중간 키를 부모로 올림
	midKey := fullChild.keys[t-1]

	// 오른쪽 절반을 새 노드로
	newChild.keys = append(newChild.keys, fullChild.keys[t:]...)
	if !fullChild.leaf {
		newChild.children = append(newChild.children, fullChild.children[t:]...)
		fullChild.children = fullChild.children[:t]
	}
	fullChild.keys = fullChild.keys[:t-1]

	// 부모에 중간 키 삽입
	parent.keys = append(parent.keys, 0)
	copy(parent.keys[i+1:], parent.keys[i:])
	parent.keys[i] = midKey

	// 부모에 새 자식 추가
	parent.children = append(parent.children, nil)
	copy(parent.children[i+2:], parent.children[i+1:])
	parent.children[i+1] = newChild
}

func (bt *BTree) insertNonFull(node *bNode, key int) {
	i := len(node.keys) - 1
	if node.leaf {
		node.keys = append(node.keys, 0)
		for i >= 0 && key < node.keys[i] {
			node.keys[i+1] = node.keys[i]
			i--
		}
		node.keys[i+1] = key
	} else {
		for i >= 0 && key < node.keys[i] {
			i--
		}
		i++
		if len(node.children[i].keys) == 2*bt.t-1 {
			bt.splitChild(node, i)
			if key > node.keys[i] {
				i++
			}
		}
		bt.insertNonFull(node.children[i], key)
	}
}

// Print는 B-Tree를 레벨 순서로 출력합니다.
func (bt *BTree) Print() {
	printLevel([]*bNode{bt.root}, 0)
}

func printLevel(nodes []*bNode, level int) {
	if len(nodes) == 0 {
		return
	}
	fmt.Printf("레벨 %d: ", level)
	var nextLevel []*bNode
	for _, node := range nodes {
		fmt.Print(node.keys, " ")
		nextLevel = append(nextLevel, node.children...)
	}
	fmt.Println()
	printLevel(nextLevel, level+1)
}