# S12 测试记录（2026-12-06）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：拉最新代码、比对前一日到当日的功能变动、下载最新发布包替换安装 `/Applications/Farm.app` 并启动验证。

- 代码：`main` = `origin/main` = `aa91051`（`git pull --ff-only` 报 Already up to date）
- 工作区：既有无关改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，小窗旋转适配）保持原样未触碰
- 上次 S12 测试基线：`24c93d3`（2026-12-05）。期间仅 1 个提交 `aa91051`，14 个文件全部在 `docs/test/2026-12-06/`（macmini 证据）与 `docs/测试避坑指南.md` 内，**无功能代码改动**
- 包：`v2026.12.4` 正式版（2026-12-04T16:05:01Z，仍为 `releases/latest`，与 12-05 同一版本、无新包），资产 `farm-v2026.12.4-macos-amd64-gui.dmg`（22,707,648 字节），Release digest `sha256:a9803d3b…28dc3d4`
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64
- 安装前版本：`2026.12.4`（12-05 已装同包，本轮按要求重新下载并替换安装）

## 执行步骤与结果

1. 拉取代码：`git fetch origin` + `git pull --ff-only`，`main` 与 `origin/main` 同为 `aa91051`；工作区两处无关改动保持未提交。
2. 核对当日变动：`24c93d3..aa91051` 只有 `aa91051`（macmini 测试记录 13 个文件 + 避坑指南 2 条规则），无源码、无构建或部署目标改动；`go.mod` 仍为 `go 1.25.5`，`release.yml` / `macos-dmg.yml` 均用 `go-version-file: go.mod`。
3. 下载与校验：开发机从 Releases 重新下载 DMG（`shasum -a 256` = `a9803d3b…28dc3d4`，与 Release digest 一致），`scp` 至 S12 `/tmp/s12-test-1206/`，设备上 `shasum -a 256` 复核一致，文件大小与 Release 资产一致。
4. 安装前检查：`/Applications/Farm.app` 为 `2026.12.4`，无 Farm 进程、无 Farm 监听端口；`DiagnosticReports` 内已有 12-05 23:40:31 的两份 Farm 崩溃报告（当日复测之外再次启动留下的，根因一致）。
5. 替换安装：`hdiutil attach -nobrowse -readonly -mountpoint /tmp/s12-test-1206/mnt`（rc=0，先 `ls` 确认挂载点内存在 `Farm.app`），`rm -rf /Applications/Farm.app` 后复制新 bundle（rc=0），`xattr -dr com.apple.quarantine`，`hdiutil detach`（rc=0）。bundle 版本 `2026.12.4`，`LSMinimumSystemVersion` 仍声明 `10.13`；adhoc 签名，`spctl` 判定 `rejected`（与既往一致）。
6. 包内最低系统复核：`farm` 为 `LC_BUILD_VERSION minos 12.0 (sdk 12.0)`，`farm-gui` 为 `LC_VERSION_MIN_MACOSX 10.13 (sdk 15.5)` —— 与 `Info.plist` 的 `10.13` 冲突，自 11-27 起的结论未变。
7. `caffeinate -u -t 3` 唤醒显示器后 `open -a /Applications/Farm.app`（rc=0），等待 15 秒检查：无 Farm 进程、无 farm 监听端口、`/api/desktop/health` 返回 `http=000`、`com.farm.desktop/` 未生成 `desktop-endpoint.json`（只有日志追加）。
8. 新增两份崩溃报告（10:02:34）：`farm` 为 `Termination Reason: DYLD, [0x4] Symbol missing`，缺 `_SecTrustCopyCertificateChain`（`built for Mac OS X 12.0`）；`farm-gui` 为 `EXC_CRASH (SIGABRT)`，Rust panic 落在 `tao::platform_impl::platform::app_delegate::did_finish_launching`。
9. 命令行对照：`/Applications/Farm.app/Contents/MacOS/farm --no-gui` 同样在 dyld 阶段失败，`cli_exit=134`；`desktop.log` 连续打印同一 dyld 错误，`desktop-gui.log` 每次启动只留「桌面外壳启动」一行。
10. 因 App 无法启动，`v2026.12.4` 的局域网 ADB 开关（`GET/PUT /api/adb/lan`）、固定媒体端口 `50000-50099`、设备发现、投屏（WebRTC/WS）、自动化触控、依赖管理、应用内更新在 S12 上**全部无法验证**；本轮亦无新增功能面可测。
11. 取证：把结论与崩溃摘要渲染为大字号 HTML，`scp` 至 S12 后用 Chrome 打开，`sudo launchctl asuser 502 sudo -u <user> /usr/sbin/screencapture -x` 截屏（rc=0）；SSH 会话内 AppleEvent 被 TCC 拒绝（Finder -1743 / System Events -1728），无法按窗口 id 截屏。

## 验收

**不通过（第 10 次复现，与 11-27、11-28、11-29、11-30、12-02、12-03、12-04、12-05 根因一致）。** 下载、摘要校验、替换安装均通过，但正式版 `v2026.12.4` 的桌面包在 macOS 11.7.6 上仍启动即被 dyld 终止。

与上一轮的差异：安装包与 digest 完全相同（`releases/latest` 未变动）；当日唯一提交 `aa91051` 只含测试记录与避坑指南，属纯文档改动，因此本轮是同一包的替换安装复测，崩溃根因、minOS 冲突与结论完全一致。

## 结论与建议

- 根因未变：DMG 与 `Info.plist` 声明 `10.13`，随包 Go 侧二进制 `minos 12.0`（`go.mod` 的 `go 1.25.5` 决定了 darwin 最低部署目标为 macOS 12）。
- 两个方向（见 [#4](https://github.com/liuzhuogood/Farm/issues/4)）：按 macOS 11 部署目标构建随包 Go 服务（固定更早 Go 工具链或提供等价实现）；或确定只支持 macOS 12+ 时把 `LSMinimumSystemVersion` 改为 `12.0` 并在发版说明写明支持范围。
- 已在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加当日复测说明（第 10 次），待修复后的新包再复测回填。
- 在 CI 增加 `farm` 二进制 `minos` 与 `LSMinimumSystemVersion` 的一致性校验，把该问题在构建阶段拦截，而不是每轮真机复现；在无新包的日期可直接复用上一轮结论，减少重复真机取证。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、代码与发布基线、下载与摘要、安装、otool、启动与健康检查、两份崩溃摘要、CLI 对照、取证方式，已脱敏）
- 截图：`s12-evidence.png`（验收结论取证：设备与系统版本、摘要校验、安装结果、启动状态与根因）、`s12-crash-log.png`（两份崩溃报告关键行、CLI 退出码与 otool 结果）
- 报告：`s12_report.html`
