package device

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"farm/internal/dependencies"
	"farm/internal/lanadb"
)

// lan_adb.go — "局域网 ADB 转换"：设备以 USB 方式在线时执行
// `adb -s <serial> tcpip 5555`，使该机同时监听局域网 ADB。
//
// 触发点是每轮 adb devices 刷新：USB 设备首次出现在线时转换一次；设备
// 拔掉后清除标记，重新插入会再转换一次。命令失败按冷却时间重试，避免
// 每 2 秒重启一次 adbd。

const (
	lanADBCommandTimeout = 20 * time.Second
	lanADBRetryInterval  = 30 * time.Second
)

// SetLanADB 挂载局域网 ADB 转换设置存储（main 启动时在 Start 之前注入）。
func (m *Manager) SetLanADB(store *lanadb.Store) { m.lanADB = store }

// syncLanADB 按当前 USB 在线设备集合推进转换状态。
func (m *Manager) syncLanADB(usbSerials []string) {
	if m.lanADB == nil || !m.lanADB.Enabled() {
		// 关闭时清空标记：重新开启后按当时在线的 USB 设备重新转换。
		m.lanMu.Lock()
		m.lanDone = map[string]bool{}
		m.lanRetry = map[string]time.Time{}
		m.lanMu.Unlock()
		return
	}

	present := make(map[string]bool, len(usbSerials))
	now := time.Now()
	m.lanMu.Lock()
	for _, serial := range usbSerials {
		if serial == "" {
			continue
		}
		present[serial] = true
		if m.lanDone[serial] || m.lanInFlight[serial] {
			continue
		}
		if retryAt, ok := m.lanRetry[serial]; ok && now.Before(retryAt) {
			continue
		}
		m.lanInFlight[serial] = true
		go m.convertToLanADB(serial)
	}
	for serial := range m.lanDone {
		if !present[serial] {
			delete(m.lanDone, serial)
		}
	}
	for serial := range m.lanRetry {
		if !present[serial] {
			delete(m.lanRetry, serial)
		}
	}
	for serial := range m.lanInFlight {
		if !present[serial] {
			delete(m.lanInFlight, serial)
		}
	}
	m.lanMu.Unlock()
}

func (m *Manager) convertToLanADB(serial string) {
	ctx, cancel := context.WithTimeout(context.Background(), lanADBCommandTimeout)
	defer cancel()
	run := m.runLanADB
	if run == nil {
		run = m.adbTCPIP
	}
	err := run(ctx, serial)

	m.lanMu.Lock()
	delete(m.lanInFlight, serial)
	if err != nil {
		m.lanRetry[serial] = time.Now().Add(lanADBRetryInterval)
	} else {
		m.lanDone[serial] = true
		delete(m.lanRetry, serial)
	}
	m.lanMu.Unlock()

	if err != nil {
		log.Printf("[Device] 局域网 ADB 转换失败 serial=%s（%s 后重试）: %v", serial, lanADBRetryInterval, err)
	}
}

func (m *Manager) adbTCPIP(ctx context.Context, serial string) error {
	if m.adbTCPPort(ctx, serial) == lanadb.Port {
		// 已经是局域网 ADB（例如刚转换完 adbd 重启、刷新又看到设备）：
		// 不再重启一次 adbd，避免拔插与重启之间反复断开。
		log.Printf("[Device] 局域网 ADB 已在监听 serial=%s port=%d", serial, lanadb.Port)
		return nil
	}
	cmd := dependencies.CommandContext(ctx, m.adbPath, "-s", serial, "tcpip", strconv.Itoa(lanadb.Port))
	cmd.Dir = os.TempDir()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("adb tcpip: %w: %s", err, strings.TrimSpace(string(out)))
	}
	log.Printf("[Device] 已转换为局域网 ADB serial=%s port=%d", serial, lanadb.Port)
	return nil
}

// adbTCPPort 读取设备当前的 adbd TCP 端口，0 表示未开启（读取失败也按未开启处理）。
func (m *Manager) adbTCPPort(ctx context.Context, serial string) int {
	cmd := dependencies.CommandContext(ctx, m.adbPath, "-s", serial, "shell", "getprop", "service.adb.tcp.port")
	cmd.Dir = os.TempDir()
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	port, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return port
}

// usbOnlineSerials 从 adb devices 结果中挑出以 USB 通道在线、可直接执行
// shell 命令的 serial。
func usbOnlineSerials(adbDevices map[string]Device) []string {
	serials := make([]string, 0, len(adbDevices))
	for _, d := range adbDevices {
		if d.adbUSB && d.State == "device" {
			serials = append(serials, d.Serial)
		}
	}
	return serials
}
