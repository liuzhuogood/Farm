package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"farm/internal/apidocs"
)

func TestOpenAPISpecDocumentsRegisteredAPIs(t *testing.T) {
	var spec struct {
		OpenAPI    string                     `json:"openapi"`
		Paths      map[string]json.RawMessage `json:"paths"`
		Components struct {
			Schemas    map[string]json.RawMessage `json:"schemas"`
			Parameters map[string]json.RawMessage `json:"parameters"`
		} `json:"components"`
	}
	if err := json.Unmarshal(openAPISpec, &spec); err != nil {
		t.Fatalf("parse embedded OpenAPI spec: %v", err)
	}
	if spec.OpenAPI != "3.1.0" {
		t.Fatalf("unexpected OpenAPI version %q", spec.OpenAPI)
	}

	expectedPaths := []string{
		// 设备与控制
		"/api/devices",
		"/api/rotate",
		"/api/screen-state",
		"/api/reboot",
		// 实时投屏
		"/ws",
		// 录像
		"/api/recordings",
		"/api/recordings/{recording_id}",
		"/api/recordings/{recording_id}/stop",
		"/api/recordings/{recording_id}/download",
		"/api/recordings/download",
		// 截图
		"/api/screenshots",
		"/api/screenshots/{screenshot_id}",
		// 回放
		"/api/replay/start",
		"/api/replay/stop",
		"/api/replay/pause",
		"/api/replay/seek",
		"/api/replay/segment",
		"/api/replay",
		// ADB 与按键
		"/api/adb/commands",
		"/api/adb/commands/{command_id}",
		"/api/adb/restart",
		"/api/adb/lan",
		"/api/sendkey",
		"/api/operation-logs",
		// 文件管理
		"/api/files",
		"/api/files/download",
		"/api/files/upload",
		"/api/files/folders",
		"/api/files/move",
		"/api/files/rename",
		"/api/files/delete",
		"/api/files/undo",
		// UI 检查
		"/api/ui/xml",
		"/api/ui/page-info",
		// Vision
		"/api/vision/stream",
		"/api/vision/results",
		"/api/vision/stats",
		"/api/vision/debug",
		// OCR
		"/api/vision/ocr",
		"/api/ocr/status",
		"/api/ocr/start",
		"/api/ocr/stop",
		"/api/ocr/config",
		"/api/ocr/test",
		// 模板管理
		"/api/templates",
		"/api/templates/export",
		"/api/templates/import",
		"/api/templates/{id}",
		"/api/templates/{id}/image",
		// 设备状态与AI决策
		"/api/device-state/{serial}",
		"/api/device-state/{serial}/decision",
		"/api/system/service-config",
		// AI 集成与技能市场
		"/api/ai-integrations",
		"/api/skills",
		"/api/skills/{id}",
		"/api/skills/{id}/download",
		"/api/skills/{id}/install",
		// 系统元接口
		"/api/openapi.json",
	}

	for _, path := range expectedPaths {
		if _, ok := spec.Paths[path]; !ok {
			t.Errorf("registered API %s is missing from the OpenAPI spec", path)
		}
	}

	// 验证核心出入参组件 Schema 完整性
	expectedSchemas := []string{
		"Device",
		"RotateResponse",
		"ScreenStateResponse",
		"SimpleOkResponse",
		"ErrorResponse",
		"StartRecordingRequest",
		"RecordingView",
		"RecordingsListResponse",
		"ScreenshotEntry",
		"ScreenshotsListResponse",
		"StartReplayRequest",
		"PauseReplayRequest",
		"SeekReplayRequest",
		"SegmentReplayRequest",
		"ReplayView",
		"ReplayStatusResponse",
		"ADBCommandRequest",
		"ADBCommandView",
		"SendKeyRequest",
		"FileItem",
		"FileListResponse",
		"FileActionResponse",
		"CreateFolderRequest",
		"MoveFileRequest",
		"RenameFileRequest",
		"DeleteFilesRequest",
		"DeleteFilesResponse",
		"UndoFilesRequest",
		"UIXMLResponse",
		"UIPageInfoResponse",
		"VisionActionRequest",
		"VisionSessionStats",
		"VisionDebugEvent",
		"VisionDebugResponse",
		"VisionObject",
		"VisionMessage",
		"Template",
		"TemplatesListResponse",
		"CreateTemplateRequest",
		"UpdateTemplateRequest",
		"AiTool",
		"AiIntegrationsResponse",
		"SkillSummary",
		"SkillDetail",
		"SkillsListResponse",
		"SkillInstallRequest",
		"SkillInstallTargetResult",
		"SkillInstallResponse",
		"DeviceTotalState",
		"TotalStateAndDecision",
		"ServiceConfig",
	}

	for _, schemaName := range expectedSchemas {
		if _, ok := spec.Components.Schemas[schemaName]; !ok {
			t.Errorf("component schema %s is missing from the OpenAPI spec", schemaName)
		}
	}
}

func TestAPIDocsConsistency(t *testing.T) {
	TestOpenAPISpecDocumentsRegisteredAPIs(t)
}

func TestAPIDocsPageGuardsScriptTagGrouping(t *testing.T) {
	pageBytes, err := webFS.ReadFile("web/api-docs.html")
	if err != nil {
		t.Fatalf("read embedded API docs page: %v", err)
	}
	page := string(pageBytes)
	if !strings.Contains(page, "if(tag==='脚本')continue") {
		t.Errorf("API docs page is missing %q", "if(tag==='脚本')continue")
	}
	if !strings.Contains(page, "fram.skill") {
		t.Errorf("API docs page is missing link to automation docs")
	}
}

func TestAutomationAPIDocsPage(t *testing.T) {
	pageTemplate, err := webFS.ReadFile("web/fram.skill")
	if err != nil {
		t.Fatalf("read embedded automation API docs page: %v", err)
	}
	spec, err := automationAPIsManager.GetAutomationSpec()
	if err != nil {
		t.Fatalf("get filtered automation spec: %v", err)
	}
	page, err := apidocs.RenderAutomationHTML(pageTemplate, spec)
	if err != nil {
		t.Fatalf("render automation API docs page: %v", err)
	}
	rendered := string(page)
	for _, want := range []string{
		"# Farm AI 自动化接口",
		"GET /api/automation/observe?serial=",
		"formats=xml",
		"原始 XML",
		"formats=xml 时不适用",
		"GET /api/automation/logs?format=text",
		"POST /api/automation/act?serial=",
		"POST /api/automation/tasks?serial=",
		"task_id",
		"outcome",
		"title：必填，由调用的 AI",
		"title=检查设置",
		"GET /api/automation/devices",
		"tap @540,960",
		"keyevent home｜back",
		"sendkey 你好 Farm",
		"set-copy 你好 Farm",
		"复制选中文字：copy",
		"粘贴到输入框：paste",
		"清空输入框：  clear",
		"rm task-output",
		"serial 必填，选择产物所在的在线设备",
		"默认 observe（ref,ocr）",
		"GET /api/v1/vision/latest-frame?serial=",
		"POST /api/v1/vision/latest-frame?serial=",
		"adb shell getprop ro.product.model",
		"mkdir task-output",
		"screenshot task-output",
		"record 5 task-output",
		"GET /api/automation/artifacts?serial=",
		"GET /api/automation/artifacts/download?serial=",
		"### 锁定与解锁",
		"GET /api/screen-state?serial=",
		"screenLocked",
		"adb shell input keyevent KEYCODE_WAKEUP",
		"adb shell wm dismiss-keyguard",
		"adb shell input keyevent KEYCODE_SLEEP",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("server-rendered automation docs are missing %q", want)
		}
	}
	for _, unwanted := range []string{"识别屏幕文字：ocr", "ocr 无需参数", "更多能力", "全量接口规范", "MCP &amp; Safety", "Automation &amp; Vision", "### GET /api/devices", "### POST /api/v1/", "尚未实现", "Content-Type", "application/json", "\"type\":", "### POST /api/automation/observe"} {
		if strings.Contains(rendered, unwanted) {
			t.Errorf("automation contract still contains withdrawn content %q", unwanted)
		}
	}
	if strings.Contains(rendered, "<script") || strings.Contains(rendered, "fetch(") {
		t.Error("server-rendered automation docs must not require client-side JavaScript or follow-up fetches")
	}
	if strings.Contains(rendered, "SERVER_RENDERED_MARKDOWN") {
		t.Error("server-rendered automation docs contain an unexpanded template marker")
	}
}

func TestAutomationOpenAPISpecFiltering(t *testing.T) {
	if automationAPIsManager == nil {
		t.Fatalf("automationAPIsManager is not initialized")
	}
	specBytes, err := automationAPIsManager.GetAutomationSpec()
	if err != nil {
		t.Fatalf("GetAutomationSpec failed: %v", err)
	}

	var spec struct {
		OpenAPI string `json:"openapi"`
		Info    struct {
			Title string `json:"title"`
		} `json:"info"`
		Paths map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(specBytes, &spec); err != nil {
		t.Fatalf("unmarshal automation spec failed: %v", err)
	}

	if spec.OpenAPI != "3.1.0" {
		t.Fatalf("unexpected OpenAPI version %q", spec.OpenAPI)
	}
	if !strings.Contains(spec.Info.Title, "自动化") {
		t.Errorf("expected title to mention 自动化, got %q", spec.Info.Title)
	}

	// 技能契约仅公布 AI 专用紧凑接口。
	mustInclude := []string{
		"/api/automation/observe",
		"/api/automation/logs",
		"/api/automation/devices",
		"/api/automation/act",
		"/api/v1/vision/latest-frame",
		"/api/automation/artifacts",
		"/api/automation/artifacts/download",
		"/api/automation/tasks",
		"/api/automation/tasks/{task_id}",
		"/api/automation/tasks/{task_id}/finish",
	}
	for _, p := range mustInclude {
		if _, ok := spec.Paths[p]; !ok {
			t.Errorf("automation spec must include %s", p)
		}
	}

	// 自动化文档移除历史设备管理、调试、文件、模板与 OCR 运维接口
	mustExclude := []string{
		"/api/devices",
		"/api/devices/{serial}/latest-frame",
		"/mcp",
		"/api/safety/approvals",
		"/api/safety/policy",
		"/api/safety/history/tasks",
		"/api/v1/device-status",
		"/api/v1/actions/tap",
		"/api/v1/actions/swipe",
		"/api/v1/actions/events",
		"/api/v1/actions/send-key",
		"/api/v1/vision/check",
		"/api/v1/vision/wait",
		"/api/v1/vision/actions/tap-when",
		"/api/screen-state",
		"/api/rotate",
		"/api/sendkey",
		"/api/adb/commands",
		"/api/ui/xml",
		"/api/ui/page-info",
		"/api/vision/ocr",
		"/api/templates",
		"/api/files",
		"/api/dependencies",
		"/api/version/upgrade",
		"/api/version/status",
		"/api/ai-integrations",
		"/api/skills",
	}
	for _, p := range mustExclude {
		if _, ok := spec.Paths[p]; ok {
			t.Errorf("automation spec must exclude %s", p)
		}
	}
}

func TestAutomationOpenAPISpecHTTPEndpoints(t *testing.T) {
	// 1. 测试 /api/openapi-automation.json
	req1 := httptest.NewRequest(http.MethodGet, "/api/openapi-automation.json", nil)
	w1 := httptest.NewRecorder()
	serveAutomationOpenAPISpec(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/openapi-automation.json, got %d", w1.Code)
	}
	if ct := w1.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("expected json Content-Type, got %q", ct)
	}

	// 2. 测试 /api/openapi.json?scope=automation
	req2 := httptest.NewRequest(http.MethodGet, "/api/openapi.json?scope=automation", nil)
	w2 := httptest.NewRecorder()
	serveOpenAPISpec(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/openapi.json?scope=automation, got %d", w2.Code)
	}
	var spec2 struct {
		Paths map[string]interface{} `json:"paths"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &spec2); err != nil {
		t.Fatalf("parse response failed: %v", err)
	}
	if _, ok := spec2.Paths["/api/dependencies"]; ok {
		t.Errorf("expected dependencies to be excluded from automation spec via ?scope=automation")
	}

	// 3. 测试 /api/openapi.json (全量)
	req3 := httptest.NewRequest(http.MethodGet, "/api/openapi.json", nil)
	w3 := httptest.NewRecorder()
	serveOpenAPISpec(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/openapi.json, got %d", w3.Code)
	}
	var spec3 struct {
		Paths map[string]interface{} `json:"paths"`
	}
	if err := json.Unmarshal(w3.Body.Bytes(), &spec3); err != nil {
		t.Fatalf("parse response failed: %v", err)
	}
	if _, ok := spec3.Paths["/api/dependencies"]; !ok {
		t.Errorf("expected dependencies to be included in full openapi.json")
	}
}
