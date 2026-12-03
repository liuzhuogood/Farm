package device

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// adbServerHost 返回 adb server 的本地地址，支持 ANDROID_ADB_SERVER_ADDRESS。
func adbServerHost() string {
	if host := strings.TrimSpace(os.Getenv("ANDROID_ADB_SERVER_ADDRESS")); host != "" {
		return host
	}
	return "127.0.0.1"
}

// adbServerPort 返回 adb server 监听的本地端口，支持 ANDROID_ADB_SERVER_PORT。
func adbServerPort() int {
	if raw := strings.TrimSpace(os.Getenv("ANDROID_ADB_SERVER_PORT")); raw != "" {
		if port, err := strconv.Atoi(raw); err == nil && port > 0 && port < 65536 {
			return port
		}
	}
	return 5037
}

// adbServerListening 报告地址上是否已有服务在监听（adb server 存活即 true）。
func adbServerListening(host string, port int) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 300*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// waitADBServerStopped 轮询等待端口释放，返回端口是否已不再被监听。
// kill-server 返回后 server 往往还没退出，此时立刻 start-server 会撞
// "could not install *smartsocket* listener: Address already in use"。
func waitADBServerStopped(ctx context.Context, host string, port int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if !adbServerListening(host, port) {
			return true
		}
		if ctx.Err() != nil || time.Now().After(deadline) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// adbKeyDir 复现 adb 选择用户密钥目录的规则：
// ANDROID_USER_HOME（adb 30+）→ ANDROID_SDK_HOME/.android（旧版兼容）→ $HOME/.android。
func adbKeyDir() string {
	if dir := strings.TrimSpace(os.Getenv("ANDROID_USER_HOME")); dir != "" {
		return dir
	}
	if legacy := strings.TrimSpace(os.Getenv("ANDROID_SDK_HOME")); legacy != "" {
		return filepath.Join(legacy, ".android")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".android")
}

// adbKeyIdentity 返回当前 adb 主机密钥路径与短指纹。
// 指纹为空表示密钥文件缺失：下一次 adb server 启动会生成全新密钥，
// 设备上已有的授权随之失效。
func adbKeyIdentity() (path string, fingerprint string) {
	dir := adbKeyDir()
	if dir == "" {
		return "", ""
	}
	path = filepath.Join(dir, "adbkey.pub")
	data, err := os.ReadFile(path)
	if err != nil {
		return path, ""
	}
	sum := sha256.Sum256(bytes.TrimSpace(data))
	return path, hex.EncodeToString(sum[:])[:16]
}

// logADBIdentity 记录 adb 主机密钥身份；身份变化时明确告警。
// 密钥换了就等于换了 adb server 的身份，所有设备都会变未授权。
func (m *Manager) logADBIdentity() {
	path, fingerprint := adbKeyIdentity()
	if fingerprint == "" {
		log.Printf("[Device] 未找到 adb 主机密钥 %s：下一次 adb server 启动会新建密钥，已授权设备需重新授权", path)
		return
	}
	m.identityMu.Lock()
	previous := m.adbKeyID
	m.adbKeyID = fingerprint
	m.identityMu.Unlock()
	if previous != "" && previous != fingerprint {
		log.Printf("[Device] adb 主机密钥已变化 %s→%s（%s）：全部设备需要重新授权", previous, fingerprint, path)
		return
	}
	log.Printf("[Device] adb 主机密钥 %s sha256=%s", path, fingerprint)
}
