// Package lanadb stores the "局域网 ADB 转换" switch: with it enabled the device
// manager runs `adb -s <serial> tcpip 5555` for every USB device that appears,
// so the phone also listens for LAN ADB connections.
package lanadb

import (
	"encoding/json"
	"log"
	"sync"
)

const (
	// Port 固定为 5555，与设置项文案一致。
	Port = 5555

	configKey = "lan_adb"
)

// Config 局域网 ADB 转换配置。
type Config struct {
	Enabled bool `json:"enabled"`
}

// Backend 持久化 system_configs 的最小接口，*db.DB 满足；nil 表示无持久化。
type Backend interface {
	GetConfig(string) (string, error)
	SetConfig(string, string) error
}

// Store 并发安全的设置存取。
type Store struct {
	mu      sync.RWMutex
	backend Backend
	enabled bool
}

// New 创建 Store 并加载已保存配置；backend 可为 nil（仅内存状态）。
func New(backend Backend) *Store {
	s := &Store{backend: backend}
	if backend == nil {
		return s
	}
	raw, err := backend.GetConfig(configKey)
	if err != nil {
		log.Printf("[LanADB] 读取配置失败: %v", err)
		return s
	}
	if raw == "" {
		return s
	}
	var c Config
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		log.Printf("[LanADB] 配置无效，按关闭处理: %v", err)
		return s
	}
	s.enabled = c.Enabled
	return s
}

// Config 返回当前配置。
func (s *Store) Config() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Config{Enabled: s.enabled}
}

// Enabled 返回是否启用局域网 ADB 转换。
func (s *Store) Enabled() bool { return s.Config().Enabled }

// Set 保存并即时生效；之后的设备变动按下一次刷新执行转换。
func (s *Store) Set(enabled bool) error {
	if s.backend != nil {
		raw, err := json.Marshal(Config{Enabled: enabled})
		if err != nil {
			return err
		}
		if err := s.backend.SetConfig(configKey, string(raw)); err != nil {
			return err
		}
	}
	s.mu.Lock()
	changed := s.enabled != enabled
	s.enabled = enabled
	s.mu.Unlock()
	if changed {
		log.Printf("[LanADB] 局域网 ADB 转换已设为 %t", enabled)
	}
	return nil
}
