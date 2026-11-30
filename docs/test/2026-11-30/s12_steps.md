# S12 测试记录（2026-11-30）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：拉取最新代码、下载最新发布包替换安装 `/Applications/Farm.app` 并启动，确认 11-29 的崩溃结论是否变化。

- 代码：`main`，`c84d779`（`git fetch --all --prune` 后与 `origin/main` 一致，无可拉取提交）
- 工作区：既有无关改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`）保持原样未触碰
- 包：`v2026.11.25-beta.1`（Release 页最新包，2026-11-24T08:55:36Z 发布；`releases/latest` 仍指向更早的 `v2026.11.24`）
- 资产：`farm-v2026.11.25-beta.1-macos-amd64-gui.dmg`（22,681,040 字节）
- SHA-256：`532ca1e50c9f5b8c282c9a62a6e9f50893bf375d93435f7081341b7bf74823ea`，与 Release 资产 digest 逐字节一致（本轮在 S12 上重新下载校验）
- 设备：S12，MacBook Pro 2013 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64

## 执行步骤与结果

1. 拉取代码：`git fetch --all --prune` 后 `main` 与 `origin/main` 同处 `c84d779`。
2. 核对当日变动：自 2026-11-29 00:00 起新增 3 个提交 —— `40a4462`（避坑指南文档）、`5127d10`（windows11 测试记录）、`c84d779`（macmini 测试记录），**没有任何功能代码变动**，没有新的可测功能面。
3. 核对 Release：`gh release view v2026.11.25-beta.1` 的 GUI DMG digest 为 `sha256:532ca1e5…1723ea`、大小 22,681,040 字节，与 11-27、11-28、11-29 测过的资产完全相同；11-24 之后没有新构建。
4. 在 S12 上重新下载 DMG 到 `/tmp/s12-test-1130/`，`shasum -a 256` 与 Release digest 一致。
5. 替换安装：`hdiutil attach -nobrowse -readonly -mountpoint /tmp/s12-test-1130/mnt`（rc=0，挂载后先 `ls` 确认 `mnt/Farm.app` 存在），删除旧 `/Applications/Farm.app`，复制新 bundle，`xattr -dr com.apple.quarantine`，`hdiutil detach`（rc=0）。bundle 版本 `2026.11.25-beta.1`，`LSMinimumSystemVersion` 声明 `10.13`；adhoc 签名，`spctl` 判定 `rejected`（与既往一致）。
6. `caffeinate -u -t 3` 唤醒显示器后 `open -a /Applications/Farm.app`，10 秒后检查：无 Farm 进程（`pgrep` rc=1），`/api/desktop/health` 返回 `http=000`，1989 端口无监听。
7. 同一次启动新增两份崩溃报告（10:01:39 / 10:01:41）：`farm` 为 `Termination Reason: DYLD, [0x4] Symbol missing`，缺 `_SecTrustCopyCertificateChain`（`built for Mac OS X 12.0`）；`farm-gui` 为 `EXC_CRASH (SIGABRT)`，崩溃线程栈落在 `tao::platform_impl::platform::app_delegate::did_finish_launching` 的 Rust panic。
8. 命令行运行包内服务 `Contents/MacOS/farm --no-gui`：dyld 同样缺 `_SecTrustCopyCertificateChain`，`exit=134`。
9. 二进制最低系统版本复核：`farm` 为 `LC_BUILD_VERSION minos 12.0`（sdk 12.0），`farm-gui` 为 `LC_VERSION_MIN_MACOSX 10.13`（sdk 15.5）。
10. 截图取证：本轮系统「Farm 意外退出」对话框未弹出（`CoreServicesUIAgent` 无窗口），改为在 Terminal 展示 dyld 错误与崩溃报告摘要并用 `sudo launchctl asuser 502 sudo -u liuzhuo screencapture` 截屏（普通 `screencapture` 在 S12 上只得壁纸，见避坑指南）。

## 验收

**不通过（与 11-27、11-28、11-29 结论一致，第 5 次复现）。** 下载、摘要校验与替换安装通过，但桌面包在 macOS 11.7.6 上启动即被 dyld 终止，设备发现、投屏（含未进包的 `1f6aab8`）、自动化触控、依赖管理、应用内更新等全部无法验证。

本轮与上一轮的差异只有证据层面：崩溃报告时间戳与进程号更新、截图方式改为 asuser 截屏，结论与根因完全一致，无新信息。

## 结论与建议

- 根因未变：DMG 与 `Info.plist` 声明 `10.13`，随包 Go 侧二进制 `LC_BUILD_VERSION minos 12.0`（Go 1.25 起最低 macOS 12）。
- 两个可选方向（见 [#4](https://github.com/liuzhuogood/Farm/issues/4)）：按 macOS 11 部署目标构建随包 Go 服务；或确定只支持 macOS 12+ 时把 `LSMinimumSystemVersion` 改为 `12.0` 并在发版说明写明支持范围。
- 已按工作流在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加一条当日复测说明（第 5 次、同一资产），待修复后的新包（`beta.2` 及之后）再复测回填。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、Release 摘要、安装结果、启动与健康检查、崩溃摘要、CLI 对照，已脱敏）
- 截图：`s12-cli-crash.png`（Terminal 中的 dyld 报错、两份崩溃报告关键行与包内版本，已含设备系统版本，桌面无账号/主机名信息）
- 报告：`s12_report.html`
