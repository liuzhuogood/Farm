# S12 测试记录（2026-11-29）

## 范围

对 S12（Mac Intel / macOS 11.7.6）做当日复测：拉取最新代码、下载最新发布包替换安装 `/Applications/Farm.app` 并启动，确认上一轮结论是否变化。

自 2026-11-28 10:06 至本轮开始，`main` 新增提交均为测试与文档（`15888f2` windows11、`122f0b9` macmini、`655d15f` 避坑指南），**没有功能代码提交**；上一轮唯一的待验证功能修复 `1f6aab8`（SDP `profile-level-id` 归一化）仍未进任何发布包。

- 代码：`main`，`655d15f`（与 `origin/main` 一致，`git fetch` 后无可拉取提交）
- 工作区：既有无关改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`）保持原样未触碰
- 包：`v2026.11.25-beta.1`（Release 页最新包，2026-11-24T08:55:36Z 发布；`releases/latest` 仍指向更早的 `v2026.11.24`）
- 资产：`farm-v2026.11.25-beta.1-macos-amd64-gui.dmg`（22,681,040 字节）
- SHA-256：`532ca1e50c9f5b8c282c9a62a6e9f50893bf375d93435f7081341b7bf74823ea`，与 Release 资产 digest 逐字节一致（本轮在 S12 上重新下载校验）
- 设备：S12，MacBook Pro 2013 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64

## 执行步骤与结果

1. 拉取代码：`git fetch --all --prune` 后 `main` 与 `origin/main` 同处 `655d15f`；当日提交只含测试与文档，无功能变动可测。
2. 核对 Release：`gh release view v2026.11.25-beta.1` 的 GUI DMG digest 为 `sha256:532ca1e5…1723ea`、大小 22,681,040 字节，与 11-27、11-28 测过的资产完全相同；11-24 之后没有新构建。
3. 在 S12 上重新下载 DMG 到 `/tmp/s12-test-1129/`，`shasum -a 256` 与 Release digest 一致。
4. 替换安装：挂载 DMG（挂载点 `/tmp/s12-test-1129/mnt`），删除旧 `/Applications/Farm.app`，复制新 bundle，剥离 `com.apple.quarantine`。bundle 版本 `2026.11.25-beta.1`，`LSMinimumSystemVersion` 声明 `10.13`；adhoc 签名，`spctl` 判定 `rejected`（与既往一致）。
5. `caffeinate -u -t 3` 唤醒显示器后 `open -a /Applications/Farm.app`，10 秒后检查：弹出“Farm 意外退出”对话框，未出现主窗口；`pgrep` 无 Farm 进程残留，`/api/desktop/health` 返回 `http=000`，1989 端口无监听。
6. 同一次启动新增两份崩溃报告（10:02:19 / 10:02:22）：`farm` 为 `Termination Reason: DYLD, [0x4] Symbol missing`，缺 `_SecTrustCopyCertificateChain`；`farm-gui` 为 `EXC_CRASH (SIGABRT)`，崩溃线程栈落在 `tao::platform_impl::platform::app_delegate::did_finish_launching` 的 Rust panic。
7. 命令行运行包内服务 `Contents/MacOS/farm --no-gui`：dyld 同样缺 `_SecTrustCopyCertificateChain`（自 macOS 12 起提供），`exit=134`。

## 验收

**不通过（与 11-27、11-28 结论一致，第 4 次复现）。** 下载、摘要校验与替换安装通过，但桌面包在 macOS 11.7.6 上启动即被 dyld 终止，设备发现、投屏（含未进包的 `1f6aab8`）、自动化触控、依赖管理、应用内更新等全部无法验证。

本轮与上一轮的差异只有证据层面：崩溃报告时间戳与进程号更新，结论与根因完全一致，无新信息。

## 结论与建议

- 根因未变：DMG 与 `Info.plist` 声明 `10.13`，随包 Go 侧二进制 `LC_BUILD_VERSION minos 12.0`（Go 1.25 起最低 macOS 12）。
- 两个可选方向（见 [#4](https://github.com/liuzhuogood/Farm/issues/4)）：按 macOS 11 部署目标构建随包 Go 服务；或确定只支持 macOS 12+ 时把 `LSMinimumSystemVersion` 改为 `12.0` 并在发版说明写明支持范围。
- 本轮不追加 issue 评论：同一资产、同一结论，11-28 已记录“必现（3/3）”，重复评论对定位无帮助；待修复后的新包（`beta.2` 及之后）再复测并回填 [#4](https://github.com/liuzhuogood/Farm/issues/4)。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、Release 摘要、安装结果、启动与健康检查、崩溃摘要、CLI 对照，已脱敏）
- 截图：`s12-launch-crash.png`（“Farm 意外退出”对话框，桌面无账号/主机名信息）
- 报告：`s12_report.html`
