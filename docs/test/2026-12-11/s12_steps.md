# S12 测试记录（2026-12-11）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：`git pull` 拉最新代码、比对前一日到当日的功能变动、从 Releases 下载最新正式包替换安装 `/Applications/Farm.app` 并启动验证；正式包失败后按既有做法用当日 `main` 构建的 `farm`（macOS 11 兼容）替换包内服务，再验证接口与新功能面。

- 代码：`main` = `origin/main` = `b14d412`（`git pull --ff-only` 返回 Already up to date），`VERSION` = `v2026.12.9`
- 工作区：干净（`git status --short` 为空）；`web/dist` 由构建生成，属 `.gitignore` 忽略项
- 与上一轮 S12 的间隔：上次 S12 记录为 12-08（`7247ed3`），此后非文档改动两大项
  - `a9f6a5c` `feat(mobile)`：手机端适配 v2026.12.9（`useIsMobile` 767px 断点、`MobileTabBar`、`AppShell`/`AppHeader`/`SplitLayout`/`HomePhoneView`/`DevicePlayer`/`SettingsPage`/`FilesView`/`TaskRecordsView`/`DashboardView` 等 24 个文件，含版本号同步）
  - `6ac6a7d` `fix(player)`：小窗按画面面积适配旋转，横屏不再压成一条（`FloatingPlayer.vue`、`desktop/src/links.rs`）
  - 其余提交为 windows11 / macmini 测试记录与避坑指南（`bedddc2`、`9c3bc78`、`4d2931b`、`b14d412`、`c01b374`）
  - 12-10 00:00 → 12-11 10:00 只有 `bedddc2`、`9c3bc78`、`4d2931b`、`b14d412` 四个提交，全部是测试文档，**无运行时改动**
- 包：`releases/latest` 仍为 `v2026.12.4`（2026-12-04T16:05:01Z 发布，未发新包）；资产 `farm-v2026.12.4-macos-amd64-gui.dmg`（22,707,648 字节，digest `sha256:a9803d3b…28dc3d4`）
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64 / 16 GB
- 手机：Redmi `10.0.0.30:5555` 本轮**在线可用**（`ping` 0% 丢包、`nc 5555` 通、`/api/devices` `state=device`，Android 12 / arm64-v8a / 电量 100% / CPU 温度 41.5 ℃），上一轮（12-08）离线
- 安装前状态：`/Applications/Farm.app` 为 12-09 的包（bundle `2026.12.4` + 已替换的 minos 11.0 服务），本轮按流程重新下载正式包并覆盖安装

## 阶段一：v2026.12.4 正式包替换安装（不通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 开发机从 Release 下载 amd64 GUI DMG，`shasum -a 256` | `a9803d3b…28dc3d4`，与 Release digest 一致（22,707,648 字节） |
| 2 | `scp` 到 S12 `/tmp/s12-test-1211/`，设备侧复核摘要 | 一致（两侧同摘要、同字节数） |
| 3 | `hdiutil attach -nobrowse -readonly -mountpoint`（rc=0），先 `ls` 确认挂载点内 `Farm.app` | 通过 |
| 4 | 核对包内版本与最低系统 | bundle `2026.12.4`；`LSMinimumSystemVersion=10.13`；`farm` `LC_BUILD_VERSION minos 12.0 (sdk 12.0)`、`SecTrustCopyCertificateChain` 引用 1 处；`scripts/verification/macos-min-system.mjs` 对该 `.app` 断言失败（与 #4 一致） |
| 5 | 替换安装：退出运行中的 Farm → `pkill` → `rm -rf /Applications/Farm.app` → `cp -R` → `xattr -dr com.apple.quarantine` → `hdiutil detach`（rc 全 0） | 通过；安装后 `farm` sha256 `c542f515…96d70c`、`farm-gui` `d70383a2…fd0317` |
| 6 | `caffeinate -u -t 3` + `open -a /Applications/Farm.app`（rc=0），6 次 2 秒轮询 | 全部无 Farm 进程、1989 未监听、`/health` http=000、未生成 `desktop-endpoint.json` |
| 7 | 崩溃报告 `farm_2026-12-11-100136` / `farm-gui_2026-12-11-100137` | `farm`：EXC_CRASH (SIGABRT)、`Termination Reason: DYLD, [0x4] Symbol missing`、缺 `_SecTrustCopyCertificateChain`（`built for Mac OS X 12.0`）；`farm-gui`：SIGABRT（panic 落在 `did_finish_launching`） |
| 8 | CLI 对照 `/Applications/Farm.app/Contents/MacOS/farm --no-gui --help` | `dyld: Symbol not found: _SecTrustCopyCertificateChain`，`rc=134`；`desktop.log` 同步打印该错误 |
| 9 | 取证 | S12 桌面截图 `s12_01-official-crash.png`：系统「Farm 意外退出」报告 + 后台已启动的旧实例 |

**结论：第 13 次复现 [#4](https://github.com/liuzhuogood/Farm/issues/4)**，根因与 11-27 起各轮一致：包内 `farm` 仍为 Go 1.25 旧构建（`minos 12.0` + macOS 12 专属符号），而 `Info.plist` 声明 `10.13`。

## 阶段二：当日 main 构建的服务替换（通过）

这一步验证「按 macOS 11 构建随包服务」的修复路径与当日功能面，不代表发布包已修好。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `pnpm --dir frontend build`（当日前端含 v2026.12.9 手机端适配，产物内嵌进 Go 二进制） | 通过（544 ms；仅有 >500 kB chunk 的提示） |
| 2 | `GOOS=darwin GOARCH=amd64 node scripts/go-build.mjs -o farm-amd64 .` | `minos 11.0`（sdk 12.0），`SecTrustCopyCertificateChain` 引用 0 处；40,544,960 字节；sha256 `b67ed4f2…70fb0f36` |
| 3 | `node scripts/verification/macos-min-system.mjs farm-amd64` | PASS（同一脚本对正式包 `.app` 断言失败，见阶段一 #4） |
| 4 | `scp` 到 S12 后复核摘要（两侧一致）；备份原件 `farm-2026.12.4-orig`，替换包内 `farm`，`codesign --force --deep -s -`（rc=0） | 通过 |
| 5 | `caffeinate -u -t 3` + `open -a`，10 次 2 秒轮询 | `farm-gui`(38181) + `farm`(38184) 常驻，1989 LISTEN，`/health` 200，生成 `desktop-endpoint.json` / `desktop-ready-38181.json` |

## 阶段三：接口与功能面（通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 路由矩阵 `/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/fram.skill`、`/api/version/health`、`/api/version/status` | 全部 200 |
| 2 | `GET /api/version/check` | 200：`runtime_mode=desktop`、`update_method=app`、`current_version=v2026.12.9`（当日源码版本）、`latest_version=v2026.12.4`、`has_update=false` |
| 3 | `GET /api/dependencies` | ADB 内置 1.0.41、Python `/usr/local/bin/python3` 3.15.2、scrcpy-server 内置，均已安装 |
| 4 | `GET /api/devices` | Redmi `10.0.0.30:5555` `state=device`、`online=true`，含电量/温度/前台包名等遥测 |
| 5 | `POST /api/automation/act?title=…`（纯文本 `keyevent home`） | 200，任务 `task_f4ed8110148c766d7bc1667a` 完成 1/1 |
| 6 | `GET /api/automation/observe` | 200：先是 USB 调试授权弹窗（`UsbDebuggingActivity`），`keyevent home` 后为 `com.miui.home` 桌面 57 个节点，尺寸 1080×2400 |
| 7 | `GET/PUT /api/adb/lan` | `GET` → `{"enabled":false,"port":5555}`；`PUT {"enabled":true}` → `{"enabled":true,"port":5555}`；`PUT {"enabled":false}` → 恢复 `false`（附加 `port` 字段会被 `DisallowUnknownFields` 拒绝，见避坑指南） |
| 8 | `GET /api/automation/tasks?serial=…` | 200，含本轮 `S12每日测试主页`（1 步 `keyevent home`，已完成）与历史任务 |
| 9 | 桌面端控制接口 Bearer 鉴权（路径已脱敏） | 无令牌 401、带 `desktop-ready` 令牌 200 |
| 10 | 投屏出画（S12 经隧道 + 开发机 headless Chrome / CDP） | `[ws] server 就绪 serial=10.0.0.30:5555 codec=h264 448x1024`；canvas 非黑像素占比 0.996 / 0.9975（间隔 3 s 两次采样），移动端与桌面端投屏页均正常出画 |
| 11 | 手机端适配（390×844@2x，v2026.12.9） | 8 个页面均出现底部标签栏 `手机端主导航`、左侧栏隐藏、`scrollWidth === innerWidth`（无横向溢出）；设置页二级标签横向排布；任务详情为全屏覆盖层 |
| 12 | 桌面端回归（1440×900） | 7 个页面侧栏正常、无横向溢出 |
| 13 | 小窗交互 | 桌面端点击设备卡片打开小窗，画面实时镜像；手机端点击卡片直接全屏浮出投屏画面（路径仍为 `/`）；小窗按视口面积自适应且保持画面比例（1440×900 → 350×800、800×500 → 201×460、390×844 → 350×800，比例 0.438 不变） |

## 观测与异常

- **正式包仍崩溃**：`v2026.12.4` 自 12-04 发布后未再出包，`farm` 的 `minos` 仍是 12.0；当日 `main` 构建入口产出正常（minos 11.0、无 macOS 12 符号）。
- **S12 截屏陈旧帧**：`screencapture` 连续多次返回同一帧（仅时钟变化），原生窗口取证不可靠；UI 证据统一改走 `ssh -L 21989:127.0.0.1:1989` + 开发机 headless Chrome 渲染，`s12_01` 的崩溃报告截图有效。
- **设备旋转不可用**：Redmi（MIUI 12）上 `settings put system user_rotation 1` 与 `cmd window user-rotation lock 1` 后 `dumpsys display` 仍为 `rotation 0`、`mRotation=ROTATION_0`，投屏分辨率保持 448×1024；`6ac6a7d` 的旋转适配只验证了「按面积自适应」部分，真实横屏切换未覆盖（该路径由 macmini 12-10 的模拟器用例覆盖）。
- **WebRTC 未启用**：本轮播放走 WS（服务端日志 `codec=h264 448x1024`），`lsof -iUDP` 未出现 `50000-50099` 端口；WebRTC 通道本轮未覆盖。
- **测试用设备状态**：`accelerometer_rotation=1`、`user_rotation=0` 已还原；`/api/adb/lan` 已恢复 `enabled=false`；包内 `farm` 保持 12-11 构建的 minos 11.0 版本（原件在 `/tmp/s12-test-1211/farm-2026.12.4-orig`），桌面端保持运行。

## 验收

**不通过（第 13 次复现 #4）。** 下载、摘要校验、替换安装均通过，但正式包 `v2026.12.4` 在 macOS 11.7.6 上仍启动即被 dyld 终止；当日 `main` 构建与替换后二进制启动、接口、投屏、自动化、手机端适配均通过。

未覆盖：正式包内含的桌面端（Tauri 壳）真实窗口像素证据（S12 截屏陈旧）、WebRTC 出画与固定媒体端口、设备旋转后的横屏小窗、应用内更新执行、macOS 10.13–10.15、Windows/Linux 侧。

## 结论与建议

- 根因未变：Go 1.25 起 darwin `minos` 固定 12.0 且 `crypto/x509` 引用 macOS 12 专属 `SecTrustCopyCertificateChain`；`v2026.12.4` 包内 `farm` 仍是旧构建。
- `docs/versions/v2026.12.5-fix` 的验收项「正式 DMG 发布后在 S12 复测替换安装」仍无法勾选：需先按 `v2026.12.5`（或更高）发版，再跑一次替换安装。
- 建议发版流水线保留 `scripts/verification/macos-min-system.mjs` 门禁，把 `minos` 与 `LSMinimumSystemVersion` 不一致拦在构建阶段。
- 已在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加当日复测说明（第 13 次），不新建 issue。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、下载与摘要、挂载与 otool、安装、启动轮询、崩溃摘要、CLI 对照、构建与校验、接口矩阵、自动化、ADB 开关、UI 断言与收尾，已脱敏）
- 截图：`s12_01-official-crash.png`（正式包崩溃报告）、`s12_02`–`s12_08`（S12 服务经隧道渲染的桌面端 7 页）、`s12_09`–`s12_16`（手机端 390×844 8 页）、`s12_17-m-player.png`（手机端投屏出画）、`s12_18-ui-float.png`（桌面小窗实时镜像）、`s12_19-m-tap-card.png`（手机端点卡片全屏浮出）、`s12_20-m-task-detail.png`（手机端任务详情覆盖层）、`s12_21-player-desktop.png`（桌面端投屏页）、`s12_22/23-float-*.png`（小窗面积自适应）
- 报告：`s12_report.html`
