package hash_table

const bucketCount = 16

type entry struct {
	key   string
	value int
	next  *entry
}

type HashTable struct {
	buckets [bucketCount]*entry
	count   int
}

func (h *HashTable) hash(key string) int {
	// FNV-1a 해시 (단순화)
	hash := 2166136261
	for i := 0; i < len(key); i++ {
		hash ^= int(key[i])
		hash *= 16777619
	}
	if hash < 0 {
		hash = -hash
	}
	return hash % bucketCount
}

func (h *HashTable) Set(key string, value int) {
	idx := h.hash(key)
	for e := h.buckets[idx]; e != nil; e = e.next {
		if e.key == key {
			e.value = value
			return
		}
	}
	// 앞에 추가 (체이닝)
	h.buckets[idx] = &entry{key: key, value: value, next: h.buckets[idx]}
	h.count++
}

func (h *HashTable) Get(key string) (int, bool) {
	idx := h.hash(key)
	for e := h.buckets[idx]; e != nil; e = e.next {
		if e.key == key {
			return e.value, true
		}
	}
	return 0, false
}