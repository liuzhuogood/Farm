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
- [x] 真机实测（S5，v2026.12.4）：开启开关后 3 台 USB 设备 `getprop service.adb.tcp.port=5555`，`10.0.0.104/244/248:5555` 均监听；对 485edb64 执行 `adb usb` 关掉 5555 后，下一轮刷新自动重转回 `tcpip 5555`（日志「已转换为局域网 ADB serial=485edb64」，端口重新 OPEN）。
- [x] 浏览器实测（S5，Chrome）：设置 → 通用设置 → 设备与电源可见「局域网 ADB 转换」开关，点击切换后 `GET /api/adb/lan` 返回同步变化，服务端日志记录「局域网 ADB 转换已设为 true/false」。

## 发布

- [x] beta：`v2026.12.4-beta.1` · https://github.com/liuzhuogood/Farm/releases/tag/v2026.12.4-beta.1
  - Actions [47363791010](https://github.com/liuzhuogood/Farm/actions/runs/47363791010) 全绿（docker 按 beta 跳过）；14 个资产齐全；`prerelease: true`；当时 `releases/latest` 仍指向 `v2026.11.25`。
- [x] 正式：`v2026.12.4` · https://github.com/liuzhuogood/Farm/releases/tag/v2026.12.4
  - Actions [47368578068](https://github.com/liuzhuogood/Farm/actions/runs/47368578068) 全绿（含 docker）；PyPI [47368577946](https://github.com/liuzhuogood/Farm/actions/runs/47368577946) 成功；14 个资产齐全；`releases/latest` 已指向 `v2026.12.4`。
- [x] S5（10.0.0.5）已换正式资产 `farm-linux-amd64-cli`（sha256 `231a44b9407a2c9c8ec16cf4584c5a988aab99fad68f1d15a3d15d27e3d7ff2a`），`/api/version/health` 返回 `v2026.12.4`；「重启 ADB 服务」返回 200、密钥指纹未变、在线设备保持 `device`、`<defunct>` 为 0。
