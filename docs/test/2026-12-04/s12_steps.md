# S12 测试记录（2026-12-04）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：拉最新代码、比对前一日到当日的功能变动、下载最新正式发布包替换安装 `/Applications/Farm.app` 并启动验证。

- 代码：`main` `a351a3a`（2026-12-04 09:30），`git pull --ff-only` 报 Already up to date
- 工作区：既有无关改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`）保持原样未触碰
- 当日变动：自 12-03 00:00 起 3 个提交 —— `51d5081`（ADB 重启后设备失授权修复 + 重启流程加固，**唯一功能改动**）、`53b71e0`（发布记录）、`a351a3a`（macmini 测试记录）
- 构建：`gh run list` 最新构建即 `51d5081`（12-03 14:59Z，Actions 全绿），此后无新构建
- 包：`v2026.11.25` 正式版（2026-12-03T15:14:51Z 发布，`releases/latest` 已指向它），资产 `farm-v2026.11.25-macos-amd64-gui.dmg`（22,699,248 字节），Release digest `sha256:16fc9df2…878cf2`
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64
- 安装前版本：`2026.11.25-beta.1`

## 执行步骤与结果

1. 拉取代码：`git pull --ff-only` 已是最新，`main` 位于 `a351a3a`；工作区既有两处无关改动保持未提交。
2. 读取当日变动：唯一功能改动是 `51d5081`「修复 ADB 重启后全部设备失授权并加固重启流程」（`internal/device/adbidentity.go`、`manager.go`、`main.go` 等），属于设备服务侧改动；`53b71e0`、`a351a3a` 只改发布记录与测试文档。
3. 在 S12 上下载 `v2026.11.25` 的 macOS amd64 GUI DMG 到 `/tmp/s12-test-1204/`，`shasum -a 256` = `16fc9df2…878cf2`，与 Release digest 一致；文件大小与 Release 资产一致。
4. 替换安装：`hdiutil attach -nobrowse -readonly -mountpoint /tmp/s12-test-1204/mnt`（rc=0，先 `ls` 确认挂载点内存在 `Farm.app`），退出运行中的 Farm，删除旧 `/Applications/Farm.app`，复制新 bundle，`xattr -dr com.apple.quarantine`，`hdiutil detach`（rc=0）。bundle 版本 `2026.11.25`，`LSMinimumSystemVersion` 仍声明 `10.13`；adhoc 签名，`spctl` 判定 `rejected`（与既往一致）。
5. 复核包内最低系统：`farm` 为 `LC_BUILD_VERSION minos 12.0 (sdk 12.0)`，`farm-gui` 为 `LC_VERSION_MIN_MACOSX 10.13 (sdk 15.5)` —— 与 `Info.plist` 声明的 10.13 冲突，和 11-27 以来的结论一致，正式版未修复。
6. `caffeinate -u -t 3` 唤醒显示器后 `open -a /Applications/Farm.app`（rc=0），等待 12 秒检查：无 Farm 进程、无 farm 监听端口、`/api/desktop/health` 返回 `http=000`、`Application Support/com.farm.desktop/` 未生成 `desktop-endpoint.json`（只有日志）。
7. 同一次启动新增两份崩溃报告（10:01:56）：`farm` 为 `Termination Reason: DYLD, [0x4] Symbol missing`，缺 `_SecTrustCopyCertificateChain`（`built for Mac OS X 12.0`）；`farm-gui` 为 `EXC_CRASH (SIGABRT)`，Rust panic 栈落在 `tao::platform_impl::platform::app_delegate::did_finish_launching`。系统「Farm 的问题报告」对话框本轮正常弹出。
8. 命令行对照：`/Applications/Farm.app/Contents/MacOS/farm --no-gui` 同样在 dyld 阶段失败，`cli_exit=134`；`desktop.log` 连续打印同一 dyld 错误。
9. 因 App 无法启动，`51d5081` 的 ADB 重启授权修复、设备发现、投屏（WebRTC/WS）、自动化触控、依赖管理、应用内更新在 S12 上**全部无法验证**。
10. 取证：把关键行渲染为大字号 HTML 在 Chrome 中打开后 `sudo launchctl asuser … screencapture -x` 截屏（`swift` 在 SSH 会话下取不到窗口列表，无法按窗口截屏），另保留含系统崩溃对话框的整屏截图。

## 验收

**不通过（第 8 次复现，与 11-27、11-28、11-29、11-30、12-02、12-03 根因一致）。** 下载、摘要校验、替换安装均通过，但正式版 `v2026.11.25` 的桌面包在 macOS 11.7.6 上仍启动即被 dyld 终止。

与上一轮的差异：安装包从 `2026.11.25-beta.1` 换为正式版 `2026.11.25`（digest 不同），当日唯一功能改动 `51d5081` 属设备服务侧，受同一崩溃阻塞无法验证；崩溃根因、minOS 冲突与结论完全一致。

## 结论与建议

- 根因未变：DMG 与 `Info.plist` 声明 `10.13`，随包 Go 侧二进制 `minos 12.0`（Go 1.25 起最低 macOS 12）。
- 两个方向（见 [#4](https://github.com/liuzhuogood/Farm/issues/4)）：按 macOS 11 部署目标构建随包 Go 服务（固定更早 Go 工具链或提供等价实现）；或确定只支持 macOS 12+ 时把 `LSMinimumSystemVersion` 改为 `12.0` 并在发版说明写明支持范围。
- 已在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加当日复测说明（第 8 次），待修复后的新包再复测回填。
- 建议在 CI 增加 `farm` 二进制 `minos` 与 `LSMinimumSystemVersion` 的一致性校验，把该问题在构建阶段拦截，而不是每轮真机复现。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、下载与摘要、安装、otool、启动与健康检查、崩溃摘要与 CLI 对照，已脱敏）
- 截图：`s12-evidence.png`（关键结论大字版取证图）、`s12-crash-dialog.png`（含系统「Farm 的问题报告」对话框的整屏）
- 报告：`s12_report.html`
