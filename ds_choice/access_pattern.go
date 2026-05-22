package ds_choice

// 패턴 1: 순서가 중요하고 정수 인덱스로 접근
// → slice
type OrderedData struct {
	items []string // items[0], items[1], ...
}

// 패턴 2: 키로 빠른 조회, 삽입/삭제 빈번
// → map
type KeyValueStore struct {
	data map[string]string
}

// 패턴 3: goroutine 간 데이터 전달
// → channel
type Pipeline struct {
	jobs chan int
	results chan int
}

// 패턴 4: 정렬된 순서 유지, 범위 탐색 필요
// → sort.Search on sorted slice (소규모) or skip list/btree (대규모)