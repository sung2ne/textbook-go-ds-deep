package lockfree

import (
	"sync/atomic"
)

const (
	versionShift = 32
	indexMask    = 0xFFFFFFFF
)

// VersionedStack은 ABA 방지 버전 카운터를 사용하는 스택입니다.
// 최대 2^32개 원소를 지원합니다.
type VersionedStack struct {
	top uint64 // 상위 32bit: 버전, 하위 32bit: 배열 인덱스
	buf []int
	// 실제 구현은 더 복잡하지만, 개념 설명을 위해 단순화
}

// packPointer는 버전과 인덱스를 하나의 uint64로 패킹합니다.
func packPointer(version uint32, index uint32) uint64 {
	return (uint64(version) << versionShift) | uint64(index)
}

// unpackPointer는 uint64에서 버전과 인덱스를 추출합니다.
func unpackPointer(p uint64) (version uint32, index uint32) {
	version = uint32(p >> versionShift)
	index = uint32(p & indexMask)
	return
}

// CAS with version increment는 버전을 올리면서 CAS를 수행합니다.
func casWithVersion(addr *uint64, oldVersion, oldIndex, newIndex uint32) bool {
	old := packPointer(oldVersion, oldIndex)
	new := packPointer(oldVersion+1, newIndex) // 버전 증가!
	return atomic.CompareAndSwapUint64(addr, old, new)
}