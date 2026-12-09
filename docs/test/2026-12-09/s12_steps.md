# S12 测试记录（2026-12-09）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：拉最新代码、比对前一日到当日的变动、从 Releases 下载最新正式包替换安装 `/Applications/Farm.app` 并启动验证。

- 代码：`main` = `origin/main` = `ff5b640`（`git fetch`/`git pull --ff-only` 后已是最新）
- 工作区：既有无关改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，小窗旋转适配）保持原样，未改动、未暂存
- 当日变动（12-08 10:00 → 12-09 10:00，1 个提交）：`ff5b640`「test(macmini)：v2026.12.4 同包回归通过，补 ADB 密钥误覆盖恢复踩坑」，只改测试文档与避坑指南，**无功能/构建代码改动**；`VERSION` 仍为 `v2026.12.4`
- 包：`releases/latest` 仍为 `v2026.12.4`（12-04 16:05Z 发布），资产 `farm-v2026.12.4-macos-amd64-gui.dmg`（22,707,648 字节，digest `sha256:a9803d3b…28dc3d4`），与 12-08 同一份包
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64

## 阶段零：桌面恢复（10:00–10:02）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `sudo launchctl asuser 502 sudo -u liuzhuo screencapture -x` 取证 | 屏幕停在 liuzhuo 登录窗口（「输入密码」+「取消」），SSH 下无法输入口令（12-08 遗留的误锁） |
| 2 | `sudo -n defaults read /Library/Preferences/com.apple.loginwindow autoLoginUser` | `liuzhuo`，自动登录可用 |
| 3 | `sudo -n shutdown -r now`，40 s 后 SSH 恢复 | 桌面已登录：`Dock`/`Finder` 就绪，`farm-gui`(324)+`farm`(398) 随登录自启，1989 LISTEN，`desktop-endpoint.json` 生成 |

## 阶段一：v2026.12.4 正式包替换安装（不通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 开发机从 Release 下载 amd64 GUI DMG，`shasum -a 256` | `a9803d3b…28dc3d4`，与 Release digest 一致 |
| 2 | `scp` 到 S12 `/tmp/s12-test-1209/`，设备侧复核摘要 | 一致（22,707,648 字节） |
| 3 | 退出运行中的 Farm（`pkill farm-gui`/`farm`）后 `hdiutil attach -nobrowse -readonly -mountpoint`（rc=0），先 `ls` 确认挂载点内 `Farm.app` | 通过，无残留进程、1989 释放 |
| 4 | 核对包内信息 | bundle `2026.12.4`；`LSMinimumSystemVersion=10.13`；`farm` `LC_BUILD_VERSION minos 12.0 (sdk 12.0)`、`SecTrustCopyCertificateChain` 引用 1 处；`farm-gui` 为 `LC_VERSION_MIN_MACOSX 10.13` |
| 5 | 替换安装：`rm -rf /Applications/Farm.app` → `cp -R` → `xattr -dr com.apple.quarantine` → `hdiutil detach`（rc 全 0） | 通过；安装后 `farm` sha256 `c542f515…96d70c`、`farm-gui` `d70383a2…fd0317` |
| 6 | `caffeinate -u -t 3` + `open -a /Applications/Farm.app`（rc=0），10 次 2 秒轮询 | 全程无 `farm`/`farm-gui` 进程、1989 未监听、`/health` http=000、未生成 `desktop-endpoint.json` |
| 7 | 系统弹窗取证 | 出现「Farm 意外退出」报告：`farm-gui [967]` `EXC_CRASH (SIGABRT)`，栈顶 `did_finish_launching`（见 `s12_03`） |
| 8 | 崩溃报告 `farm_2026-12-09-100355` / `farm-gui_2026-12-09-100400` | `farm`：`Termination Reason: DYLD, [0x4] Symbol missing`，缺 `_SecTrustCopyCertificateChain`（`built for Mac OS X 12.0`） |
| 9 | CLI 对照 `/Applications/Farm.app/Contents/MacOS/farm --no-gui --help` | dyld 缺符号，`rc=134`（Abort trap: 6） |

**结论：第 13 次复现 [#4](https://github.com/liuzhuogood/Farm/issues/4)**，包与 12-08 完全相同，根因未变（包内 `farm` minos 12.0 + macOS 12 专属符号，`Info.plist` 却声明 10.13）。

## 阶段二：当日 `main` 构建产物的启动回归（通过）

用当日 `main` 的构建入口产出 darwin amd64 服务替换包内 `farm`，验证启动与接口；这一步验证的是 `379a71d` 的构建修复，不代表发布包已修好。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `GOOS=darwin GOARCH=amd64 node scripts/go-build.mjs -o farm-amd64 .` | rc=0，`minOS 11.0（声明 11.0）`，`minos 11.0 / sdk 12.0`，`SecTrustCopyCertificateChain` 0 处，sha256 `36f14edc…cb10d17`（两侧一致） |
| 2 | 备份官方原件为 `/tmp/s12-test-1209/farm-2026.12.4-orig`，替换包内 `farm`，`codesign --force --deep -s -`（rc=0，adhoc） | 通过 |
| 3 | 首轮 `open -a` + 10 次轮询 | 只有 `farm-gui`(1154)，25 s 内无 sidecar、1989 未监听：屏幕上残留上一份包的「意外退出」报告与「重新打开窗口」弹窗，挡住了新实例的启动流程 |
| 4 | `cliclick c:566,450`（Don't Reopen）+ `c:1092,910`（崩溃报告「好」）后复查 | `farm`(1324) 拉起，日志 `[Desktop] 服务就绪: http://127.0.0.1:1989`；`desktop-endpoint.json` 生成 |
| 5 | 重启一次 `farm-gui`/`farm` 复核干净启动 | `farm-gui`(1860)+`farm`(1862) 常驻，1989 LISTEN |

## 阶段三：接口与功能冒烟（通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `GET /api/desktop/health`、`/api/version/health`、`/api/version/status` | `{"status":"ready"}`、`{"version":"v2026.12.4"}`、`state=idle` |
| 2 | 鉴权边界 | `/api/desktop/health` 无令牌 401；`/api/devices` 无令牌 200（与既有约定一致） |
| 3 | 路由矩阵 `/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/fram.skill` | 全部 200；`/api/webrtc/poc` 404（PoC 默认关闭） |
| 4 | `GET /api/devices`、`/api/dependencies`、`/api/adb/lan` | 设备仅 `10.0.0.30:5555`（`offline`）；ADB 内置 1.0.41、Python 3.15.2、scrcpy-server 已装；`{"enabled":false,"port":5555}` |
| 5 | `GET /api/version/check`（走 patched x509 的 HTTPS + 系统证书链） | 200（1.42 s）：`current=latest=v2026.12.4`、`channel=stable`、`has_update=false` |
| 6 | `POST /api/adb/restart` | 200 `{"ok":true}`，3.05 s；重启后内置 `adb devices` 为空（设备侧离线，非服务异常） |
| 7 | 设备可达性 | `10.0.0.30` ping 全丢、`nc 5555` 拒绝 → 手机侧不可达 |
| 8 | UI 取证：`ssh -L 21989:127.0.0.1:1989` 隧道 + 开发机 headless Chrome `--screenshot` | 设备列表、任务记录、API、AI 集成 4 页渲染正常 |

## 观测与异常

- **Android 设备离线**：Redmi `10.0.0.30` 本机 `ping` 100% 丢包、`nc 5555` 拒绝，WS 投屏、WebRTC、自动化 observe/act 本轮未覆盖（与 12-08 同因）。
- **系统崩溃弹窗阻塞后续启动**：官方包崩溃后残留的「意外退出」报告与「重新打开窗口」弹窗会挡住下一次启动（新 GUI 起来但 sidecar 不启动、1989 不监听）；用 `cliclick` 关闭两个弹窗后恢复。已回写避坑指南。
- **远端截屏返回陈旧帧**：10:07–10:08 期间 S12 的 `screencapture` 连续返回同一帧（仅时钟变化，App 重启后画面内容不变），未据此判定 UI 卡死；UI 证据改走隧道渲染。已回写避坑指南。
- **锁屏恢复方式**：12-08 遗留的登录窗口用 `sudo -n shutdown -r now` 走自动登录恢复（本机 `autoLoginUser=liuzhuo`），35–40 s 回到可用桌面。

## 验收

**不通过（第 13 次复现 #4）。** 下载、摘要校验、替换安装均通过；正式包 `v2026.12.4` 在 macOS 11.7.6 上仍启动即被 dyld 终止。当日无功能代码变动，构建修复（`379a71d`）仍未进任何发布包。

- `docs/versions/v2026.12.5-fix` 的「正式 DMG 发布后在 S12 复测替换安装」仍无法勾选：需先按 `v2026.12.5` 发版再跑替换安装。
- 已在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加当日复测说明（第 13 次），不新建 issue。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12_logs.txt`（环境、代码状态、锁屏与恢复、官方包安装与崩溃、构建产物与替换、接口矩阵、ADB 重启、UI 取证、收尾，已脱敏）
- 截图：`s12_01-locked-login.png`（10:00 的登录窗口）、`s12_02-desktop-restored.png`（重启自动登录后的桌面与自启的 Farm）、`s12_03-official-crash-dialog.png`（正式包崩溃的「意外退出」报告）、`s12_04-native-after-dismiss.png`（关掉弹窗后的原生窗口「未检测到在线设备」）、`s12_05-ui-home.png`、`s12_06-ui-tasks.png`、`s12_07-ui-api.png`、`s12_08-ui-ai.png`（S12 服务经隧道渲染的页面）
- 报告：`s12_report.html`
