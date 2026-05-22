package bloomfilter

import (
	"hash"
	"hash/fnv"
	"math"
)

// BloomFilter는 확률적 멤버십 검사 자료구조입니다.
type BloomFilter struct {
	bits    []uint64  // 비트 배열 (uint64 단위)
	k       uint      // 해시 함수 수
	m       uint      // 비트 배열 크기
	hashers []hash.Hash64
}


// NewBloomFilter는 주어진 예상 원소 수와 오류율로 Bloom Filter를 생성합니다.
// n: 예상 원소 수
// fpr: 허용 false positive rate (0.01 = 1%)
func NewBloomFilter(n uint, fpr float64) *BloomFilter {
	// 최적 비트 수: m = -n * ln(fpr) / (ln(2))^2
	m := uint(math.Ceil(-float64(n) * math.Log(fpr) / (math.Log(2) * math.Log(2))))
	// uint64 단위로 올림
	words := (m + 63) / 64

	// 최적 해시 함수 수: k = (m/n) * ln(2)
	k := uint(math.Ceil(float64(m) / float64(n) * math.Log(2)))

	// FNV 기반 k개 해시 함수 시뮬레이션 (double hashing)
	return &BloomFilter{
		bits: make([]uint64, words),
		k:    k,
		m:    words * 64,
	}
}

// getPositions는 데이터의 k개 비트 위치를 반환합니다.
// double hashing: h1(x) + i*h2(x) 방식으로 k개 독립적 해시 생성
func (bf *BloomFilter) getPositions(data []byte) []uint {
	h1 := fnv.New64a()
	h1.Write(data)
	v1 := h1.Sum64()

	h2 := fnv.New64()
	h2.Write(data)
	v2 := h2.Sum64()

	positions := make([]uint, bf.k)
	for i := uint(0); i < bf.k; i++ {
		positions[i] = uint((v1 + uint64(i)*v2) % uint64(bf.m))
	}
	return positions
}

// Add는 데이터를 Bloom Filter에 추가합니다.
func (bf *BloomFilter) Add(data []byte) {
	for _, pos := range bf.getPositions(data) {
		word := pos / 64
		bit := pos % 64
		bf.bits[word] |= 1 << bit
	}
}

// Contains는 데이터가 있을 수 있는지 확인합니다.
// false → 확실히 없음
// true → 있을 수 있음 (false positive 가능)
func (bf *BloomFilter) Contains(data []byte) bool {
	for _, pos := range bf.getPositions(data) {
		word := pos / 64
		bit := pos % 64
		if bf.bits[word]&(1<<bit) == 0 {
			return false
		}
	}
	return true
}

// EstimateFPR은 현재 채워진 원소 수 n에 대한 예상 false positive rate를 반환합니다.
func (bf *BloomFilter) EstimateFPR(n uint) float64 {
	// fpr = (1 - e^(-k*n/m))^k
	exponent := -float64(bf.k) * float64(n) / float64(bf.m)
	return math.Pow(1-math.Exp(exponent), float64(bf.k))
}