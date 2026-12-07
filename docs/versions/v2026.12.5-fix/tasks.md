# v2026.12.5 任务清单

## 修复

- [x] 定位根因：Go 1.25 darwin 产物 minos=12.0，且引用 macOS 12 专属 `SecTrustCopyCertificateChain`。
- [x] 构建期替换标准库 darwin 证书链实现（overlay），并把 Mach-O minos 改写为 11.0。
- [x] 统一 Go 构建入口 `scripts/go-build.mjs`，`scripts/build.sh` 与 `scripts/build-desktop.mjs` 接入。
- [x] App 声明最低系统改为 11.0（`desktop/tauri.conf.json`）。
- [x] `scripts/verification/macos-min-system.mjs` 接入 macos-dmg / release / desktop 工作流。
- [x] 单测 `scripts/go-macos11.test.mjs` 覆盖补丁替换、包别名与 Mach-O minos。

## 验证

- [x] 本机 darwin amd64 / arm64 构建：minos 11.0，无 macOS 12 专属符号。
- [x] 校验脚本正反用例：修复产物通过，`v2026.12.4` 原件报 minos 过高。
- [x] S12（macOS 11.7.6 x86）：替换包内服务后启动、HTTPS、内置 ADB、设备、自动化、WS 投屏、WebRTC 全部实测通过。
- [ ] 正式 DMG 发布后在 S12 复测替换安装。
- [ ] macOS 11 arm64 实机复测（当前无可用设备）。
- [ ] 未覆盖：USB→局域网 ADB 转换、应用内更新、MCP、macOS 10.13–10.15。

## 发布

- [ ] beta：`v2026.12.5-beta.1`（待授权）
- [ ] 正式：`v2026.12.5`（待授权）
