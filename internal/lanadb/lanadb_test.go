package lanadb

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type memoryBackend struct {
	value map[string]string
	fail  error
}

func (b *memoryBackend) GetConfig(key string) (string, error) {
	if b.fail != nil {
		return "", b.fail
	}
	return b.value[key], nil
}

func (b *memoryBackend) SetConfig(key, value string) error {
	if b.fail != nil {
		return b.fail
	}
	if b.value == nil {
		b.value = map[string]string{}
	}
	b.value[key] = value
	return nil
}

func TestStoreDefaultsToDisabled(t *testing.T) {
	store := New(nil)
	if store.Enabled() {
		t.Fatal("默认应关闭")
	}
	if Port != 5555 {
		t.Fatalf("端口应为 5555，实际 %d", Port)
	}
}

func TestStorePersistsAcrossRestart(t *testing.T) {
	backend := &memoryBackend{}
	store := New(backend)
	if err := store.Set(true); err != nil {
		t.Fatal(err)
	}
	if !New(backend).Enabled() {
		t.Fatal("重启后应保持开启")
	}
	if err := store.Set(false); err != nil {
		t.Fatal(err)
	}
	if New(backend).Enabled() {
		t.Fatal("关闭后应保持关闭")
	}
}

func TestStoreIgnoresInvalidPersistedConfig(t *testing.T) {
	backend := &memoryBackend{value: map[string]string{configKey: "{not json"}}
	if New(backend).Enabled() {
		t.Fatal("无效配置应按关闭处理")
	}
}

func TestRoutesReadAndWriteConfig(t *testing.T) {
	store := New(nil)
	mux := http.NewServeMux()
	store.RegisterRoutes(mux)

	get := httptest.NewRecorder()
	mux.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/api/adb/lan", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("GET 状态码 %d", get.Code)
	}
	var view configView
	if err := json.Unmarshal(get.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if view.Enabled || view.Port != Port {
		t.Fatalf("默认响应不符: %+v", view)
	}

	put := httptest.NewRecorder()
	mux.ServeHTTP(put, httptest.NewRequest(http.MethodPut, "/api/adb/lan", strings.NewReader(`{"enabled":true}`)))
	if put.Code != http.StatusOK {
		t.Fatalf("PUT 状态码 %d: %s", put.Code, put.Body.String())
	}
	if err := json.Unmarshal(put.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if !view.Enabled {
		t.Fatalf("PUT 后应开启: %+v", view)
	}
	if !store.Enabled() {
		t.Fatal("设置未即时生效")
	}
}

func TestRoutesRejectInvalidBody(t *testing.T) {
	store := New(nil)
	mux := http.NewServeMux()
	store.RegisterRoutes(mux)

	for _, body := range []string{`{}`, `{"enabled":"yes"}`, `{"enabled":true,"port":1234}`, `{"enabled":true} {}`} {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodPut, "/api/adb/lan", strings.NewReader(body)))
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("body %s 应返回 400，实际 %d", body, recorder.Code)
		}
	}
	if store.Enabled() {
		t.Fatal("非法请求不应改动配置")
	}
}
