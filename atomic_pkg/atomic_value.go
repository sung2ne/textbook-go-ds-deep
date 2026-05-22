package atomic_pkg

import (
	"fmt"
	"sync/atomic"
)

// Config는 자주 읽히는 설정 구조체입니다.
type Config struct {
	MaxRetries int
	Timeout    int
	Debug      bool
}

// ConfigHolder는 원자적으로 업데이트 가능한 설정 홀더입니다.
type ConfigHolder struct {
	v atomic.Value
}


// Load는 현재 설정을 반환합니다. 락 없이 안전합니다.
func (h *ConfigHolder) Load() *Config {
	v := h.v.Load()
	if v == nil {
		return nil
	}
	return v.(*Config)
}

// Store는 새 설정을 원자적으로 저장합니다.
func (h *ConfigHolder) Store(cfg *Config) {
	h.v.Store(cfg)
}


func AtomicValueDemo() {
	holder := &ConfigHolder{}
	holder.Store(&Config{MaxRetries: 3, Timeout: 30, Debug: false})

	// 여러 goroutine이 동시에 읽어도 안전
	cfg := holder.Load()
	fmt.Printf("MaxRetries: %d\n", cfg.MaxRetries)

	// 핫 리로드: 새 설정으로 원자적 교체
	holder.Store(&Config{MaxRetries: 5, Timeout: 60, Debug: true})
	cfg = holder.Load()
	fmt.Printf("MaxRetries(after): %d\n", cfg.MaxRetries)
}