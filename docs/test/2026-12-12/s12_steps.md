# S12 测试记录（2026-12-12）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：`git pull` 拉最新代码、比对前一日到当日的功能变动、从 Releases 下载最新正式包替换安装 `/Applications/Farm.app` 并启动验证；正式包仍失败后，用当日 `main` 构建的 `farm`（macOS 11 兼容）替换包内服务，再验证接口、投屏、自动化与手机端适配。

- 代码：`main` = `origin/main` = `b66968e`（`git pull` 返回 Already up to date），`VERSION` = `v2026.12.9`
- 工作区：开始时干净；本轮新增 `docs/test/2026-12-12/` 证据；`frontend/dist`、`farm-amd64` 为构建产物（`.gitignore` 忽略项）
- 与上一轮的间隔：上次 S12 记录为 12-11（`122f591`），此后 12-11 00:00 起的 4 个提交全部是测试文档（`4d2931b`、`b14d412`、`122f591`、`b66968e`），**非 docs 路径的改动数为 0**，即当日没有运行时功能变动可测，本轮按同包回归执行
- 包：`releases/latest` 仍为 `v2026.12.4`（2026-12-04T16:05:01Z 发布，未发新包）；资产 `farm-v2026.12.4-macos-amd64-gui.dmg`（22,707,648 字节，digest `sha256:a9803d3b…28dc3d4`）
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64 / 16 GB
- 手机：Redmi `10.0.0.30:5555` 全程在线（`state=device`、电量 100%、CPU 温度 20.8 ℃、前台 `com.miui.home`；开跑时为锁屏休眠，已用 `KEYCODE_WAKEUP` + `wm dismiss-keyguard` 唤醒解锁）
- 安装前状态：`/Applications/Farm.app` 为 bundle `2026.12.4` + 12-11 替换进去的 minos 11.0 服务（`farm` sha256 `ed0f6e00…d85a95`，38181/38184 进程常驻、1989 监听）

## 阶段一：v2026.12.4 正式包替换安装（不通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 开发机从 Release 下载 amd64 GUI DMG，`shasum -a 256` | `a9803d3b…28dc3d4`，与 Release digest 一致（22,707,648 字节） |
| 2 | `scp` 到 S12 `/tmp/s12-test-1212/`，设备侧复核摘要 | 一致（同摘要、同字节数） |
| 3 | `hdiutil attach -nobrowse -readonly -mountpoint /tmp/s12-1212/mnt`（rc=0），先 `ls` 确认挂载点内确有 `Farm.app` | 通过（未误挂其他镜像） |
| 4 | 核对包内版本与最低系统 | bundle `2026.12.4`；`LSMinimumSystemVersion=10.13`；`farm` `LC_BUILD_VERSION minos 12.0`、`SecTrustCopyCertificateChain` 引用 1 处；`node scripts/verification/macos-min-system.mjs <包内 farm>` 断言失败：`minos=12.0 高于声明的 11.0`（与 #4 一致） |
| 5 | 替换安装：退出运行中的 Farm → `pkill` → `rm -rf /Applications/Farm.app` → `cp -R` → `xattr -dr com.apple.quarantine` → `hdiutil detach`（rc 全 0） | 通过；安装后 `farm` `c542f515…96d70c`、`farm-gui` `d70383a2…fd0317`，与包内一致 |
| 6 | `caffeinate -u -t 3` + `open -a /Applications/Farm.app`（rc=0），6 次 2 秒轮询 | 全部无 Farm 进程、1989 未监听、SPA `/health` http=000、未生成 `desktop-endpoint.json` |
| 7 | 崩溃报告 `farm_2026-12-12-101412` / `farm-gui_2026-12-12-101412` | `farm`：EXC_CRASH (SIGABRT)、`Termination Reason: DYLD, [0x4] Symbol missing`、缺 `_SecTrustCopyCertificateChain`；`farm-gui`：SIGABRT，panic 落在 `did_finish_launching` |
| 8 | CLI 对照 `/Applications/Farm.app/Contents/MacOS/farm --no-gui --help` | `dyld: Symbol not found: _SecTrustCopyCertificateChain … built for Mac OS X 12.0`，`rc=134` |
| 9 | 取证 | 系统「Farm 意外退出」报告截图 `s12_01-official-crash.png`（本轮崩溃对话框正常弹出，含 farm-gui panic 栈）；`cliclick c:1089,912` 点「好」关掉报告，避免影响后续启动 |

**结论：第 14 次复现 [#4](https://github.com/liuzhuogood/Farm/issues/4)**，根因与 11-27 起各轮一致：包内 `farm` 仍是 Go 1.25 旧构建（`minos 12.0` + macOS 12 专属符号），而 `Info.plist` 声明 `10.13`。

## 阶段二：当日 main 构建的服务替换（通过）

这一步验证「按 macOS 11 构建随包服务」的修复路径与当日功能面，不代表发布包已修好。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `pnpm --dir frontend build`（产物内嵌进 Go 二进制） | 通过（512 ms；仅有 >500 kB chunk 提示） |
| 2 | `GOOS=darwin GOARCH=amd64 node scripts/go-build.mjs -o farm-amd64 .` | `farm-amd64 minOS 11.0（声明 11.0）`；40,544,960 字节；sha256 `a6f608eb7e0f…9da7f610`；`otool` 复核 `minos 11.0` |
| 3 | `node scripts/verification/macos-min-system.mjs farm-amd64` | PASS（minos=11.0，无 macOS 12 专属符号）；同一脚本对正式包断言失败，见阶段一 #4 |
| 4 | `scp` 到 S12 后复核摘要（两侧一致）；备份原件 `farm-2026.12.4-orig`，替换包内 `farm`，`codesign --force --deep -s -`（rc=0） | 通过；安装后 `farm` `fd62aab6aa38…6bb3cf1cd`、`minos 11.0` |
| 5 | `caffeinate -u -t 3` + `open -a`，10 次 2 秒轮询 | `farm-gui`(34575) + `farm`(34578) 常驻，1989 LISTEN，`/api/desktop/health` 200 `{"status":"ready"}`，生成 `desktop-endpoint.json` / `desktop-ready-34575.json`，全程无波动 |

## 阶段三：接口与功能面（通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 路由矩阵 `/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/fram.skill`、`/api/version/health`、`/api/version/status` | 全部 200（SPA 1760B、OpenAPI 351,454B、fram.skill 16,129B） |
| 2 | `GET /api/version/check` | 200：`runtime_mode=desktop`、`update_method=app`、`current_version=v2026.12.9`、`latest_version=v2026.12.4`、`has_update=false` |
| 3 | `GET /api/dependencies` | ADB 内置 1.0.41、Python `/usr/local/bin/python3` 3.15.2、scrcpy-server 内置「与 App 配套」，均已安装 |
| 4 | `GET /api/devices` | Redmi `state=device`、`online=true`、`auto_reconnect=true`，含电量/温度/前台包名遥测 |
| 5 | Bearer 鉴权边界 | `/api/desktop/health` 无令牌 401、带 `desktop-ready` 令牌 200；`/api/devices`、`/api/adb/lan`、`/api/version/desktop-endpoint` 本机直连免令牌 200（与鉴权约定一致） |
| 6 | `GET/PUT /api/adb/lan` | `GET` → `{"enabled":false,"port":5555}`；`PUT {"enabled":true}` → `true`；`PUT {"enabled":false}` → 恢复 `false` |
| 7 | `POST /api/automation/act?title=…`（纯文本 `keyevent home`）+ `GET /api/automation/observe` | act 200：任务 `task_1e0139304b5ca1609f7bdb27` 完成 1/1；observe 200：1080×2400 桌面 7 节点（`com.miui.home` 前台） |
| 8 | `GET /api/automation/tasks?serial=…` | 200，含本轮 `S12每日测试主页`（1 步已完成）与 12-11、12-07 历史任务 |

## 阶段四：界面、投屏与小窗（通过）

S12 的原生截屏本轮可用（崩溃对话框取证成功），但为避免遮挡与陈旧帧，页面级证据仍走 `ssh -L 21990:127.0.0.1:1989` + 开发机 headless Chrome 渲染。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 桌面端 8 个页面（1440×900）：`/`、`/tasks`、`/api`、`/ai-integration`、`/files`、`/dashboard`、`/settings/general`、`/settings/dependencies` | 全部渲染正常，侧栏可见、无横向溢出（`scrollWidth === innerWidth === 1440`）；截图 `s12_02`–`s12_09` |
| 2 | 手机端适配（CDP `Emulation.setDeviceMetricsOverride` 390×844@2x） | 8 个页面均出现底部标签栏「手机端主导航」（设备/任务/AI/API/设置）、侧栏隐藏、`scrollWidth === innerWidth === 390`（无横向溢出）；截图 `s12_10`–`s12_17` |
| 3 | 投屏出画（桌面 1440×900 与手机 390×844 的 `/player?serial=…`） | 服务端 `[ws] server 就绪 serial=10.0.0.30:5555 codec=h264 448x1024`；页面渲染设备真实画面（设置页/桌面），截图 `s12_19-ui-player.png`、`s12_18-m-player.png` |
| 4 | WS 帧是否流动（连续两次取镜像画面，中间在设备上切到应用抽屉） | canvas 裁剪区变化像素占比 **0.9091**，画面确实实时更新；证据 `s12_23-ws-home.png` → `s12_24-ws-appdrawer.png` |
| 5 | 首页点设备卡片打开小窗（CDP 点击卡片 270×508 的中心，先 `mouseMoved` 再按下抬起） | 小窗打开，canvas 350×800 实时镜像（截图 `s12_20-ui-float.png`） |
| 6 | 小窗面积自适应（三种视口） | 1440×900 → 350×800（0.4375）、800×500 → 201×459（0.4379）、390×844 → 349×798（0.4373），与设备 448×1024（0.4375）一致，比例不变；截图 `s12_21`/`s12_22` |
| 7 | 原生 App 窗口（Bundle `2026.12.4` + 当日 minos 11.0 服务） | 窗口与设备卡片、悬浮工具条正常渲染；截图 `s12_25-native-app.png`（窗口沿用上一轮的窄宽度，未做尺寸调整） |

## 观测与异常

- **正式包仍崩溃**：`v2026.12.4` 自 12-04 发布后未再出包，`farm` 的 `minos` 仍是 12.0；当日 `main` 构建入口产出正常（minos 11.0、无 macOS 12 符号）。
- **本轮无运行时改动**：12-11 00:00 → 12-12 10:13 的 4 个提交全部为测试文档，故回归结论与 12-11 可比，不构成新回退。
- **OCR 服务不可用（环境项，与 12-11 一致）**：`automation.observe.stage` 报「所有 OCR 服务均不可用」（`127.0.0.1:8032`、`127.0.0.1:8031`、`10.0.0.11:8000` 均拒连），随后降级为纯 Accessibility 感知，observe 仍返回 200 与 7 个节点。
- **WebRTC 通道本轮未协商**：播放走 WS（日志仅 `[ws] server 就绪 … codec=h264 448x1024`），`[webrtc] WebRTC 视频通道已启用` 只有启动行、无 `[rtc]` 会话行；与 12-11 相同，该路径由 macmini 12-12 记录覆盖。
- **文件管理页为空态**：`/files` 渲染标题与工具条 + 骨架行，页面右上角显示「容量信息不可用」，属无设备文件上下文的正常空态。
- **S12 地址变化**：本轮 `s12.lan` 解析到 `10.0.0.12`（macOS 11.7.6 / x86_64 / 用户 `liuzhuo`，SSH 免密可用）；同网段 `10.0.0.10` 是另一台已换机的 macOS（OpenSSH 10.3、拒绝本机密钥、开 VNC），不要按旧 IP 直连。

## 验收

**不通过（第 14 次复现 #4）。** 下载、摘要校验、替换安装均通过，但正式包 `v2026.12.4` 在 macOS 11.7.6 上仍启动即被 dyld 终止（`farm` 缺 `_SecTrustCopyCertificateChain`，`farm-gui` 随之 SIGABRT）；当日 `main` 构建（minos 11.0）替换后启动、路由、版本、依赖、设备、ADB 开关、自动化、桌面/手机端界面、WS 投屏与小窗自适应全部通过。

未覆盖：正式包内含的桌面端真实窗口像素证据（仅取到原生窗口截图，未做交互）、WebRTC 出画与固定媒体端口、设备旋转后的横屏小窗、应用内更新执行、macOS 10.13–10.15、Windows/Linux 侧。

## 结论与建议

- 根因未变：Go 1.25 起 darwin `minos` 固定 12.0 且 `crypto/x509` 引用 macOS 12 专属 `SecTrustCopyCertificateChain`；`v2026.12.4` 包内 `farm` 仍是旧构建。
- `docs/versions/v2026.12.5-fix/tasks.md` 的「正式 DMG 发布后在 S12 复测替换安装」仍无法勾选：需先按 `v2026.12.5`（或更高）发版，再跑一次替换安装。
- 建议把 `scripts/verification/macos-min-system.mjs` 保留在 DMG 发布门禁里：本轮该脚本对正式包内的 `farm` 直接断言失败（`minos=12.0 高于声明的 11.0`），能在发版前拦住同类问题。
- 已在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加当日复测说明（第 14 次），不新建 issue。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、代码与发布包、下载与摘要、挂载与 otool、替换安装、启动轮询、崩溃摘要、当日构建与校验、部署、接口矩阵、鉴权、自动化、收尾状态、UI 断言、小窗尺寸）
- 截图：`s12_01-official-crash.png`（正式包崩溃报告）、`s12_02`–`s12_09`（桌面端 8 页）、`s12_10`–`s12_17`（手机端 8 页）、`s12_18-m-player.png`（手机端投屏）、`s12_19-ui-player.png`（桌面端投屏）、`s12_20-ui-float.png`（首页小窗）、`s12_21`/`s12_22`（小窗 800×500 与 390×844）、`s12_23`/`s12_24`（WS 帧流动前后）、`s12_25-native-app.png`（原生窗口）
- 报告：`s12_report.html`
