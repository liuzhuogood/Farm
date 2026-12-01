package device

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"farm/internal/lanadb"
)

// lanADBRecorder 记录自动转换调用，并按调用顺序通知测试。
type lanADBRecorder struct {
	mu    sync.Mutex
	calls []string
	err   error
	done  chan string
}

func newLanADBRecorder() *lanADBRecorder {
	return &lanADBRecorder{done: make(chan string, 16)}
}

func (r *lanADBRecorder) run(_ context.Context, serial string) error {
	r.mu.Lock()
	r.calls = append(r.calls, serial)
	err := r.err
	r.mu.Unlock()
	r.done <- serial
	return err
}

func (r *lanADBRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.calls...)
}

func (r *lanADBRecorder) wait(t *testing.T) {
	t.Helper()
	select {
	case <-r.done:
	case <-time.After(2 * time.Second):
		t.Fatal("等待 adb tcpip 调用超时")
	}
}

func newLanADBManager(store *lanadb.Store) (*Manager, *lanADBRecorder) {
	recorder := newLanADBRecorder()
	m := NewManager("false", nil)
	m.SetLanADB(store)
	m.runLanADB = recorder.run
	return m, recorder
}

func TestSyncLanADBSkipsWhenDisabled(t *testing.T) {
	store := lanadb.New(nil)
	m, recorder := newLanADBManager(store)

	m.syncLanADB([]string{"RFCW10JXYZ"})
	time.Sleep(50 * time.Millisecond)
	if calls := recorder.snapshot(); len(calls) != 0 {
		t.Fatalf("关闭时不应执行转换，实际 %v", calls)
	}
}

func TestSyncLanADBConvertsOncePerUSBPresence(t *testing.T) {
	store := lanadb.New(nil)
	if err := store.Set(true); err != nil {
		t.Fatal(err)
	}
	m, recorder := newLanADBManager(store)

	m.syncLanADB([]string{"RFCW10JXYZ"})
	recorder.wait(t)

	// 设备保持在线：刷新不重复执行。
	m.syncLanADB([]string{"RFCW10JXYZ"})
	time.Sleep(50 * time.Millisecond)
	if calls := recorder.snapshot(); len(calls) != 1 {
		t.Fatalf("在线期间只应转换一次，实际 %v", calls)
	}

	// 拔掉后重新插入：再次转换。
	m.syncLanADB(nil)
	m.syncLanADB([]string{"RFCW10JXYZ"})
	recorder.wait(t)
	if calls := recorder.snapshot(); len(calls) != 2 {
		t.Fatalf("重新插入后应再次转换，实际 %v", calls)
	}
}

func TestSyncLanADBRetriesAfterFailure(t *testing.T) {
	store := lanadb.New(nil)
	if err := store.Set(true); err != nil {
		t.Fatal(err)
	}
	m, recorder := newLanADBManager(store)
	recorder.err = errors.New("device unauthorized")

	m.syncLanADB([]string{"RFCW10JXYZ"})
	recorder.wait(t)

	// 失败进入冷却，紧接着的刷新不重试。
	m.syncLanADB([]string{"RFCW10JXYZ"})
	time.Sleep(50 * time.Millisecond)
	if calls := recorder.snapshot(); len(calls) != 1 {
		t.Fatalf("冷却期内不应重试，实际 %v", calls)
	}

	// 冷却结束后重试。
	m.lanMu.Lock()
	m.lanRetry["RFCW10JXYZ"] = time.Now().Add(-time.Second)
	m.lanMu.Unlock()
	recorder.err = nil
	m.syncLanADB([]string{"RFCW10JXYZ"})
	recorder.wait(t)
	if calls := recorder.snapshot(); len(calls) != 2 {
		t.Fatalf("冷却结束后应重试，实际 %v", calls)
	}

	// 成功后不再重复。
	m.syncLanADB([]string{"RFCW10JXYZ"})
	time.Sleep(50 * time.Millisecond)
	if calls := recorder.snapshot(); len(calls) != 2 {
		t.Fatalf("成功后不应重复转换，实际 %v", calls)
	}
}

func TestSyncLanADBReenabledAfterTurningOff(t *testing.T) {
	store := lanadb.New(nil)
	m, recorder := newLanADBManager(store)

	if err := store.Set(true); err != nil {
		t.Fatal(err)
	}
	m.syncLanADB([]string{"RFCW10JXYZ"})
	recorder.wait(t)

	if err := store.Set(false); err != nil {
		t.Fatal(err)
	}
	m.syncLanADB([]string{"RFCW10JXYZ"})

	if err := store.Set(true); err != nil {
		t.Fatal(err)
	}
	m.syncLanADB([]string{"RFCW10JXYZ"})
	recorder.wait(t)
	if calls := recorder.snapshot(); len(calls) != 2 {
		t.Fatalf("重新开启后应对在线设备再转换一次，实际 %v", calls)
	}
}

func TestUSBOnlineSerials(t *testing.T) {
	adbDevices := map[string]Device{
		"RFCW10JXYZ":        {Serial: "RFCW10JXYZ", State: "device", adbUSB: true},
		"10.0.0.104:5555":   {Serial: "10.0.0.104:5555", State: "device"},
		"ZYXWVUTS":          {Serial: "ZYXWVUTS", State: "unauthorized", adbUSB: true},
		"192.168.1.10:5555": {Serial: "192.168.1.10:5555", State: "offline"},
	}
	got := usbOnlineSerials(adbDevices)
	if len(got) != 1 || got[0] != "RFCW10JXYZ" {
		t.Fatalf("只应挑出 USB 在线设备，实际 %v", got)
	}
}

// buildFakeTCPIPADB 编译一个只响应 getprop / tcpip 的假 adb：
// FAKE_ADB_TCP_PORT 决定 getprop 输出，tcpip 调用写入 FAKE_ADB_CALL_LOG。
func buildFakeTCPIPADB(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	source := `package main
import ("fmt"; "os"; "strings")
func main() {
	args := strings.Join(os.Args[1:], " ")
	switch {
	case strings.Contains(args, "getprop service.adb.tcp.port"):
		fmt.Print(os.Getenv("FAKE_ADB_TCP_PORT"))
	case strings.HasSuffix(args, " tcpip 5555"):
		file, _ := os.OpenFile(os.Getenv("FAKE_ADB_CALL_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if file != nil { fmt.Fprintln(file, args); file.Close() }
		fmt.Print("restarting in TCP mode port: 5555")
	default:
		fmt.Fprintf(os.Stderr, "unexpected fake adb args: %s", args)
		os.Exit(10)
	}
}`
	src := filepath.Join(dir, "fake_adb.go")
	if err := os.WriteFile(src, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "fake-adb")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, src).CombinedOutput(); err != nil {
		t.Fatalf("build fake adb: %v: %s", err, out)
	}
	return bin
}

func TestADBTCPIPRunsOnceAndSkipsAlreadyConvertedDevice(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "calls.log")
	t.Setenv("FAKE_ADB_CALL_LOG", logPath)
	t.Setenv("FAKE_ADB_TCP_PORT", "")
	m := NewManager(buildFakeTCPIPADB(t), nil)

	if err := m.adbTCPIP(context.Background(), "RFCW10JXYZ"); err != nil {
		t.Fatalf("未转换设备应执行 adb tcpip: %v", err)
	}
	calls, err := os.ReadFile(logPath)
	if err != nil || strings.Count(string(calls), "tcpip 5555") != 1 {
		t.Fatalf("应记录一次 tcpip 调用，实际 %q, %v", calls, err)
	}
	if !strings.Contains(string(calls), "-s RFCW10JXYZ") {
		t.Fatalf("命令必须带设备 serial: %s", calls)
	}

	// 已是 5555 时不再重启 adbd。
	t.Setenv("FAKE_ADB_TCP_PORT", "5555")
	if err := m.adbTCPIP(context.Background(), "RFCW10JXYZ"); err != nil {
		t.Fatalf("已转换设备应直接成功: %v", err)
	}
	calls, _ = os.ReadFile(logPath)
	if strings.Count(string(calls), "tcpip 5555") != 1 {
		t.Fatalf("已转换设备不应再次执行，实际 %q", calls)
	}
}

func TestADBTCPIPReportsCommandFailure(t *testing.T) {
	t.Setenv("FAKE_ADB_CALL_LOG", filepath.Join(t.TempDir(), "calls.log"))
	t.Setenv("FAKE_ADB_TCP_PORT", "5555")
	m := NewManager("false", nil)
	if err := m.adbTCPIP(context.Background(), "RFCW10JXYZ"); err == nil {
		t.Fatal("adb 执行失败应返回错误")
	}
}

func TestParseDevicesMarksUSBTransports(t *testing.T) {
	output := `List of devices attached
RFCW10JXYZ            device usb:336592896X product:panther model:Pixel_7 device:panther transport_id:2
10.0.0.104:5555       device product:PD2072 model:V2072A device:PD2072 transport_id:1
`
	adbMap := make(map[string]Device)
	for _, d := range parseDevices(output) {
		adbMap[d.Serial] = d
	}
	serials := usbOnlineSerials(adbMap)
	if len(serials) != 1 || serials[0] != "RFCW10JXYZ" {
		t.Fatalf("应只把带 usb: 字段的设备视为 USB，实际 %v", serials)
	}
}
