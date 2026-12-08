# S12 测试记录（2026-12-08）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：拉最新代码、比对前一日到当日的功能变动、从 Releases 下载最新正式包替换安装 `/Applications/Farm.app` 并启动验证。

- 代码：`main` = `origin/main` = `7247ed3`（`git fetch`/`git pull` 后无新增）
- 工作区：既有无关改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，小窗旋转适配）保持原样，未改动、未暂存
- 当日变动（12-07 00:00 → 12-08 10:00，6 个提交）：唯一与运行/构建相关的是 `379a71d`「按 11.0 构建随包服务」（`scripts/go-build.mjs`、`scripts/go-macos11.mjs`、`scripts/build.sh`、`scripts/build-desktop.mjs`、`desktop/tauri.conf.json`、`scripts/verification/macos-min-system.mjs`）；其余 5 个只改测试文档与避坑指南。**该修复未进任何发布包**。
- 包：`releases/latest` 仍为 `v2026.12.4`（12-04 16:05Z 发布），资产 `farm-v2026.12.4-macos-amd64-gui.dmg`（22,707,648 字节，digest `sha256:a9803d3b…28dc3d4`）
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64
- 安装前版本：`2026.12.4`（12-07 替换过包内服务的那份）

## 阶段一：v2026.12.4 正式包替换安装（不通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 开发机从 Release 下载 amd64 GUI DMG，`shasum -a 256` | `a9803d3b…28dc3d4`，与 Release digest 一致 |
| 2 | `scp` 到 S12 `/tmp/s12-test-1208/`，设备侧复核摘要 | 一致（22,707,648 字节） |
| 3 | `hdiutil attach -nobrowse -readonly -mountpoint`（rc=0），先 `ls` 确认挂载点内 `Farm.app` | 通过 |
| 4 | 核对包内 bundle 与服务最低系统 | bundle `2026.12.4`；`LSMinimumSystemVersion=10.13`；`farm` 的 `LC_BUILD_VERSION minos 12.0 (sdk 12.0)`；`farm-gui` 为 `LC_VERSION_MIN_MACOSX` |
| 5 | 替换安装：退出运行中的 Farm → `rm -rf /Applications/Farm.app` → `cp -R` → `xattr -dr com.apple.quarantine` → `hdiutil detach`（rc 全 0） | 通过，安装后 `farm` sha256 `c542f515…96d70c`、`farm-gui` `d70383a2…fd0317` |
| 6 | `caffeinate -u -t 3` + `open -a /Applications/Farm.app`（rc=0），6 次 2 秒轮询 | 全部无 Farm 进程、1989 未监听、`/health` http=000、未生成 `desktop-endpoint.json` |
| 7 | 崩溃报告 `farm_2026-12-08-100109` / `farm-gui_2026-12-08-100110` | `farm`：EXC_CRASH (SIGABRT)、`Termination Reason: DYLD, [0x4] Symbol missing`、缺 `_SecTrustCopyCertificateChain`（`built for Mac OS X 12.0`）；`farm-gui`：SIGABRT（Rust panic 落在 `did_finish_launching`） |
| 8 | CLI 对照 `/Applications/Farm.app/Contents/MacOS/farm --no-gui --help` | dyld 缺符号，`rc=134`（Abort trap: 6）；`desktop.log` 同步打印该 dyld 错误 |

**结论：第 12 次复现 [#4](https://github.com/liuzhuogood/Farm/issues/4)，根因与 11-27 起各轮一致**：包内 `farm` 的 `minos` 仍为 12.0，`Info.plist` 却声明 10.13。

## 阶段二：12-07 构建修复的当日回归（通过）

用当日 `main` 的构建入口产出 darwin amd64 服务，替换包内 `farm` 后验证启动与核心接口；这一步验证的是 `379a71d` 的构建修复，不代表发布包已修好。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `node --test scripts/go-macos11.test.mjs` | 6/6 通过 |
| 2 | `GOOS=darwin GOARCH=amd64 node scripts/go-build.mjs -o farm-amd64 .` | `minos 11.0`（sdk 12.0），`SecTrustCopyCertificateChain` 引用 0 处，sha256 `b8a43022…f7e3e9` |
| 3 | `scp` 到 S12 后复核摘要（两侧一致）；备份原件为 `farm-2026.12.4-orig`，替换包内 `farm`，`codesign --force --deep -s -`（rc=0） | 通过 |
| 4 | `caffeinate -u -t 3` + `open -a`，10 次 2 秒轮询 | `farm-gui`(79776) + `farm`(79779) 常驻，1989 LISTEN，生成 `desktop-endpoint.json` / `desktop-ready-79776.json` |
| 5 | `GET /api/desktop/health`、`/api/version/health`、`/api/version/status` | `{"status":"ready"}`、`{"version":"v2026.12.4"}`、`state=idle` |
| 6 | 路由矩阵 `/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/fram.skill` | 全部 200；`/api/webrtc/poc` 404（PoC 默认关闭） |
| 7 | `GET /api/devices`、`GET /api/dependencies`、`GET /api/adb/lan` | 设备仅 `10.0.0.30:5555`（`offline`，手机 `Host is down`）；ADB 内置 1.0.41 已装、Python 3.15.2、scrcpy-server 已装；`{"enabled":false,"port":5555}` |
| 8 | `POST /api/adb/restart` | 200 `{"ok":true}`，3.05 s；重启后设备仍 `offline`，内置 `adb devices` 为空（设备侧离线，非服务异常） |
| 9 | `GET /api/version/check`（走 patched x509 的 HTTPS + 系统证书链） | 200（0.22 s）：`current=latest=v2026.12.4`、`channel=stable` |
| 10 | UI 取证：开发机 `ssh -L 21989:127.0.0.1:1989` 隧道 + headless Chrome `--screenshot` | 设备列表（未检测到在线设备）、任务记录（12-07 两条 Redmi 自动化记录）、API、AI 集成页均正常渲染 |

## 观测与异常

- **Android 设备离线**：Redmi `10.0.0.30` 本轮 `ping` 100% 丢包、`nc 5555` 报 `Host is down`，无线 ADB 与设备侧页面测试无法执行；WS 投屏、WebRTC、自动化 observe/act 本轮未覆盖。
- **S12 屏幕被锁**：取证过程中用 `cliclick` 点 Apple 菜单收窗口，误点到「锁定屏幕」，S12 进入锁屏；SSH 下 cliclick（user 与 root 身份）的合成事件在锁屏层不生效，无法输入密码解锁。随后改走「端口隧道 + 开发机 headless Chrome」取 UI 证据，S12 桌面端与 API 全程正常。**该机需人工解锁**（自动登录已配置，重启也会恢复）。已回写避坑指南。
- 安装包内 `farm` 已替换为 12-08 构建的 minos 11.0 版本，机器保持可用状态（原件留在 `/tmp/s12-test-1208/farm-2026.12.4-orig`）。

## 验收

**不通过（第 12 次复现 #4）。** 下载、摘要校验、替换安装均通过，但正式包 `v2026.12.4` 的桌面包在 macOS 11.7.6 上仍启动即被 dyld 终止；当日唯一的构建修复 `379a71d` 未进任何发布包。

与上一轮（12-07）的差异：代码仅前进到 `7247ed3`（无运行时改动），包与 12-07 完全相同；本轮额外复跑了当日 `main` 的构建入口与单测（6/6、minos 11.0），修复路径仍然有效。

## 结论与建议

- 根因未变：Go 1.25 起 darwin `minos` 固定 12.0，且 `crypto/x509` 引用 macOS 12 专属 `SecTrustCopyCertificateChain`；`v2026.12.4` 包内 `farm` 仍为旧构建。
- `docs/versions/v2026.12.5-fix` 的验收项「正式 DMG 发布后在 S12 复测替换安装」仍无法勾选：需先按 `v2026.12.5` 发版，再跑一次替换安装。
- 建议在 CI 里保留 `scripts/verification/macos-min-system.mjs` 门禁（已接入 DMG/darwin CLI/desktop 工作流），把 minos 与 `LSMinimumSystemVersion` 不一致拦在构建阶段。
- 已在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加当日复测说明（第 12 次），不新建 issue。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、下载与摘要、挂载与 otool、安装、启动轮询、崩溃摘要、CLI 对照、接口矩阵、ADB 重启、构建产物、version/check，已脱敏）
- 截图：`s12_01-official-crash.png`（正式包启动失败的系统崩溃报告 + 后台已启动的旧实例）、`s12_02-patched-window.png`（替换修复后二进制后的原生窗口，「未检测到在线设备」）、`s12_03-ui-home.png`、`s12_04-ui-tasks.png`、`s12_05-ui-api.png`、`s12_06-ui-ai.png`（S12 服务经隧道渲染的页面）
- 报告：`s12_report.html`
