# S12 测试记录（2026-12-05）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：拉最新代码、比对前一日到当日的功能变动、下载最新正式发布包替换安装 `/Applications/Farm.app` 并启动验证。

- 代码：`main` = `origin/main` = `37cb458`（2026-12-05 10:00 前拉取，`git fetch` 后无新提交）
- 工作区：既有无关改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，小窗旋转适配）保持原样未触碰
- 上次 S12 测试基线：`f5c00f6`（2026-12-04）。期间 5 个提交：`2ea62e4`（**唯一功能改动**：局域网 ADB 转换开关 + WebRTC 媒体端口固定 `50000-50099`）、`7ae500c` / `f7f6c9d`（v2026.12.4 版本号同步与发布登记）、`7baa9fc` / `37cb458`（windows11 / macmini 测试记录）
- 包：`v2026.12.4` 正式版（2026-12-04T16:05:01Z，`releases/latest`），资产 `farm-v2026.12.4-macos-amd64-gui.dmg`（22,707,648 字节），Release digest `sha256:a9803d3b…28dc3d4`
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64
- 安装前版本：`2026.11.25`

## 执行步骤与结果

1. 拉取代码：`git fetch origin`，`main` 与 `origin/main` 同为 `37cb458`；工作区两处无关改动保持未提交。
2. 核对当日变动：上表 5 个提交中唯一功能改动为 `2ea62e4`（`internal/device/lan_adb.go`、`frontend/src/components/system/LanADBSettings.vue`、`internal/devicertc/bridge.go` 等），未改动 macOS 部署目标；`go.mod` 仍为 `go 1.25.5`，`release.yml` / `macos-dmg.yml` 均用 `go-version-file: go.mod`。
3. 下载与校验：开发机从 Releases 下载 DMG（`shasum -a 256` = `a9803d3b…28dc3d4`，与 Release digest 一致），`scp` 至 S12 `/tmp/s12-test-1205/`，设备上 `shasum -a 256` 复核一致，文件大小 22,707,648 字节与 Release 资产一致。
4. 安装前检查：`/Applications/Farm.app` 为 `2026.11.25`，无 Farm 进程、无 Farm 监听端口。
5. 替换安装：`hdiutil attach -nobrowse -readonly -mountpoint /tmp/s12-test-1205/mnt`（rc=0，先 `ls` 确认挂载点内存在 `Farm.app`），退出运行中的 Farm，删除旧 `/Applications/Farm.app`，复制新 bundle（rc=0），`xattr -dr com.apple.quarantine`，`hdiutil detach`（rc=0）。bundle 版本 `2026.12.4`，`LSMinimumSystemVersion` 仍声明 `10.13`；adhoc 签名，`spctl` 判定 `rejected`（与既往一致）。
6. 复核包内最低系统：`farm` 为 `LC_BUILD_VERSION minos 12.0 (sdk 12.0)`，`farm-gui` 为 `LC_VERSION_MIN_MACOSX 10.13 (sdk 15.5)` —— 与 `Info.plist` 声明的 10.13 冲突，和 11-27 以来的结论一致，正式版与新版功能均未修复该冲突。
7. `caffeinate -u -t 3` 唤醒显示器后 `open -a /Applications/Farm.app`（rc=0），等待 12 秒检查：无 Farm 进程、无 farm 监听端口、`/api/desktop/health` 返回 `http=000`、`Application Support/com.farm.desktop/` 未生成 `desktop-endpoint.json`（仅追加日志）。
8. 同一次启动新增两份崩溃报告（10:02:20）：`farm` 为 `Termination Reason: DYLD, [0x4] Symbol missing`，缺 `_SecTrustCopyCertificateChain`（`built for Mac OS X 12.0`）；`farm-gui` 为 `EXC_CRASH (SIGABRT)`，Rust panic 落在 `tao::platform_impl::platform::app_delegate::did_finish_launching`。
9. 命令行对照：`/Applications/Farm.app/Contents/MacOS/farm --no-gui` 同样在 dyld 阶段失败，`cli_exit=134`；`desktop.log` 连续打印同一 dyld 错误。
10. 系统对话框：`CoreServicesUIAgent` 在运行，但 `System Events` 无法查到 Farm 进程（-1728），本轮截图未确认到「Farm 的问题报告」对话框。
11. 因 App 无法启动，`2ea62e4` 的局域网 ADB 开关（`GET/PUT /api/adb/lan`）、固定媒体端口、设备发现、投屏（WebRTC/WS）、自动化触控、依赖管理、应用内更新在 S12 上**全部无法验证**。
12. 取证：把关键结论与崩溃摘要分别渲染为大字号 HTML，`scp` 至 S12 后用 Chrome 打开，`sudo launchctl asuser 502 sudo -u <user> /usr/sbin/screencapture -x` 截屏（rc=0）；SSH 会话内 AppleEvent 被 TCC 拒绝（Finder -1743 / System Events -1728），无法按窗口 id 截屏。

## 验收

**不通过（第 9 次复现，与 11-27、11-28、11-29、11-30、12-02、12-03、12-04 根因一致）。** 下载、摘要校验、替换安装均通过，但正式版 `v2026.12.4` 的桌面包在 macOS 11.7.6 上仍启动即被 dyld 终止。

与上一轮的差异：安装包由 `v2026.11.25` 换为 `v2026.12.4`（digest 不同，bundle 版本 2026.12.4），当日唯一功能改动 `2ea62e4` 属设备服务与前端设置侧，受同一崩溃阻塞无法验证；崩溃根因、minOS 冲突与结论完全一致。

## 结论与建议

- 根因未变：DMG 与 `Info.plist` 声明 `10.13`，随包 Go 侧二进制 `minos 12.0`（`go.mod` 的 `go 1.25.5` 决定了 darwin 最低部署目标为 macOS 12）。
- 两个方向（见 [#4](https://github.com/liuzhuogood/Farm/issues/4)）：按 macOS 11 部署目标构建随包 Go 服务（固定更早 Go 工具链或提供等价实现）；或确定只支持 macOS 12+ 时把 `LSMinimumSystemVersion` 改为 `12.0` 并在发版说明写明支持范围。
- 已在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加当日复测说明（第 9 次），待修复后的新包再复测回填。
- 建议在 CI 增加 `farm` 二进制 `minos` 与 `LSMinimumSystemVersion` 的一致性校验，把该问题在构建阶段拦截，而不是每轮真机复现。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、代码与发布基线、下载与摘要、安装、otool、启动与健康检查、崩溃摘要、CLI 对照、取证方式，已脱敏）
- 截图：`s12-evidence.png`（结论与包内 minOS 一致性取证）、`s12-crash-log.png`（两份崩溃报告关键行、CLI 退出码与 otool 结果）
- 报告：`s12_report.html`
