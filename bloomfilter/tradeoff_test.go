package bloomfilter

import (
	"fmt"
	"testing"
)

func TestBloomFilterTradeoff(t *testing.T) {
	n := uint(1_000_000) // 100만 원소

	fpRates := []float64{0.01, 0.001, 0.0001}
	for _, fpr := range fpRates {
		bf := NewBloomFilter(n, fpr)
		bits := len(bf.bits) * 64
		bytes := bits / 8
		fmt.Printf("FPR %.4f: 비트 %d개, 메모리 %.2f MB, k=%d\n",
			fpr, bits, float64(bytes)/1024/1024, bf.k)
	}
}

func TestBloomFilterCorrectness(t *testing.T) {
	bf := NewBloomFilter(10000, 0.01)

	// 1000개 추가
	added := make([][]byte, 1000)
	for i := 0; i < 1000; i++ {
		key := fmt.Appendf(nil, "item-%d", i)
		added[i] = key
		bf.Add(key)
	}

	// 추가한 것들은 반드시 contains
	for _, key := range added {
		if !bf.Contains(key) {
			t.Errorf("false negative: %s", key)
		}
	}

	// false positive rate 측정
	falsePos := 0
	for i := 2000; i < 3000; i++ {
		key := fmt.Appendf(nil, "item-%d", i)
		if bf.Contains(key) {
			falsePos++
		}
	}
	fpr := float64(falsePos) / 1000.0
	fmt.Printf("실제 FPR: %.4f (이론치: %.4f)\n", fpr, bf.EstimateFPR(1000))
}