# v2026.12.4 任务清单

## 开发

- [x] 新增「局域网 ADB 转换」开关（设置 → 通用设置 → 设备与电源）。
- [x] USB 在线设备按每轮 `adb devices` 刷新执行一次 `adb tcpip 5555`，在线期间只转换一次，拔插后重转，失败 30 秒冷却重试。
- [x] 新增 `GET /api/adb/lan`、`PUT /api/adb/lan`，OpenAPI 与术语字典同步登记。
- [x] WebRTC 媒体 UDP 端口固定 `50000-50099`，补端口范围测试。
- [x] 新增 `scripts/deploy/docker-compose.yml`。

## 验证

- [x] `go build ./...`、`go vet`、`go test ./internal/lanadb/ ./internal/device/ ./internal/devicertc/`。
- [x] 单测覆盖开关持久化、单次转换、拔插重转、失败冷却重试、媒体端口范围。
- [ ] 真机实测：带 USB 设备开启开关后确认 `adb tcpip 5555` 生效并能 `adb connect <ip>:5555`（S5 环境待部署后验证）。
- [ ] 浏览器实测通用设置开关读写与提示（S5 部署后验证）。

## 发布

- [ ] beta：`v2026.12.4-beta.1`，Actions 全绿、资产齐全、`prerelease: true`。
- [ ] 正式：`v2026.12.4`，Actions 全绿（含 docker）、`releases/latest` 指向本版。
- [ ] S5（10.0.0.5）部署正式资产并复测设备与「重启 ADB 服务」。
