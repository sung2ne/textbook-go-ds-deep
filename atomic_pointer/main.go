package main

import (
	"fmt"
	"sync/atomic"
)

type Config struct {
	MaxConns int
	Timeout  int
}

// 원자적으로 교체 가능한 설정
var globalConfig atomic.Pointer[Config]

func init() {
	globalConfig.Store(&Config{MaxConns: 100, Timeout: 30})
}

func getConfig() *Config {
	return globalConfig.Load() // 항상 일관된 값
}

func updateConfig(cfg *Config) {
	globalConfig.Store(cfg) // 원자적으로 교체
}

func main() {
	cfg := getConfig()
	fmt.Println(cfg.MaxConns) // 100

	updateConfig(&Config{MaxConns: 200, Timeout: 60})
	cfg = getConfig()
	fmt.Println(cfg.MaxConns) // 200
}