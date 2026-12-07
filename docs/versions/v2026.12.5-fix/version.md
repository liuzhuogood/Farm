# v2026.12.5：恢复 macOS 11 桌面端可启动（#4）

## 修复

- 根因：Go 1.25 起 darwin 链接器把 `LC_BUILD_VERSION` 的 `minos` 写死为 12.0，`crypto/x509` 也改用 macOS 12 才有的 `SecTrustCopyCertificateChain`；macOS 11 上 dyld 在启动阶段报 `Symbol not found` 终止 `farm`，桌面外壳随之 panic，而 `Info.plist` 仍声明 10.13。
- 构建期用 `go build -overlay` 把标准库 darwin 证书链实现换回 Go 1.24 的 `SecTrustGetCertificateCount` / `SecTrustGetCertificateAtIndex`，再把产物 Mach-O 的 `minos` 改写为 11.0（`scripts/go-macos11.mjs`）。
- `scripts/go-build.mjs` 作为 Go 构建统一入口：darwin 目标自动应用补丁、改写 minos，并断言产物不再引用该符号；标准库结构与预期不符时直接失败，不静默出包。
- `scripts/build.sh`、`scripts/build-desktop.mjs` 改为走该入口；App 声明的最低系统由 10.13 改为 11.0（`desktop/tauri.conf.json`）。
- 新增 `scripts/verification/macos-min-system.mjs` 并接入 macOS DMG、darwin CLI 与 desktop 工作流：App 的 `LSMinimumSystemVersion` 必须为 11.0，`farm` / `farm-gui` 的 minos 不得高于 11.0，且不得引用 `SecTrustCopyCertificateChain`。

## 验证

- `node --test scripts/go-macos11.test.mjs`：补丁替换、`macOS`/`macos` 包别名、Mach-O minos 读写与符号识别全部通过；标准库变化时用例断言会失败。
- 本机构建：darwin amd64 / arm64 产物 minos 11.0，`SecTrustCopyCertificateChain` 引用 0 处，旧 API 3 处；`bash scripts/build.sh` 路径同样产出 11.0。
- 校验脚本正反用例：修复后的二进制 PASS；`v2026.12.4` 原件报 `minos=12.0 高于声明的 11.0`。
- S12（MacBookPro11,3 / macOS 11.7.6 x86_64）真机：把修复后的 `farm` 换进 `v2026.12.4` 安装包后 App 启动成功，`/api/desktop/health` 就绪、1989 监听；内置 ADB 经 HTTPS 安装成功（同时验证系统证书链）、`/api/version/check` 200、局域网设备在线、自动化 observe/act 通过、WS 投屏 h264 448×1024（唤醒滑动后两帧差异 24,670 像素）、WebRTC `framesDecoded` 0→75。详见 `docs/test/2026-12-07/s12_steps.md`。

## 发布

待发布：需要以 `v2026.12.5` 标签触发 CI 生成正式包，发布后再用正式 DMG 在 S12 复测替换安装。
