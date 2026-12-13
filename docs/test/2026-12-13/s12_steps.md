# S12 测试记录（2026-12-13）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：`git pull` 拉最新代码、比对前一日到当日的功能变动、从 Releases 下载最新正式包替换安装 `/Applications/Farm.app` 并启动验证；正式包仍失败后，用当日 `main` 构建的 `farm`（macOS 11 兼容）替换包内服务，再验证接口、投屏、小窗与手机端适配。

- 代码：`main` = `origin/main` = `83a51aa`（`git fetch` 后无新提交，`git status -sb` 显示 `main...origin/main` 齐平），`VERSION` = `v2026.12.9`
- 工作区：开始时有 2 个与本轮无关的未提交改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，共 +153/−59，用户侧在研改动，本轮**未触碰**）。为保证「当日 main 构建」对应 `HEAD`，构建改在 `git worktree add --detach /tmp/farm-clean-main 83a51aa` 的干净副本上进行，前台 `frontend/dist` 未被改动
- 变动范围：12-12 10:13（`23dfd7f`）→ 12-13 10:00 只有 1 个提交 `83a51aa`（Windows 11 测试文档 + 避坑指南），**非 docs 路径的改动数为 0**，即当日没有运行时功能变动可测，本轮按同包回归执行
- 包：`releases/latest` 仍为 `v2026.12.4`（2026-12-04T16:05:01Z 发布，未发新包）；资产 `farm-v2026.12.4-macos-amd64-gui.dmg`（22,707,648 字节，digest `sha256:a9803d3b…28dc3d4`）
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64 / 16 GB，`s12.lan` → `10.0.0.12`，SSH 免密可用
- 手机：Redmi（`atom`/M2004J7AC，Android 12）`10.0.0.30:5555` 全程 `state=device`；开跑时为锁屏休眠，已用 `adb shell input keyevent KEYCODE_WAKEUP` + `wm dismiss-keyguard` 唤醒解锁
- 安装前状态：`/Applications/Farm.app` 为 bundle `2026.12.4` + 12-12 替换进去的 minos 11.0 服务（`farm` sha256 `fd62aab6…6bb3cf1c`，`farm-gui` 34575 / `farm` 34578 常驻、1989 监听）

## 阶段一：v2026.12.4 正式包替换安装（不通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 开发机从 Release 下载 amd64 GUI DMG，`shasum -a 256` | `a9803d3b…28dc3d4`，与 Release digest 一致（22,707,648 字节） |
| 2 | `scp` 到 S12 `/tmp/s12-test-1213/`，设备侧复核摘要 | 一致（同摘要、同字节数） |
| 3 | `hdiutil attach -nobrowse -readonly -mountpoint /tmp/s12-1213/mnt`（rc=0），先 `ls` 确认挂载点内确有 `Farm.app` | 通过（未误挂其他镜像） |
| 4 | 核对包内版本与最低系统 | bundle `2026.12.4`；`LSMinimumSystemVersion=10.13`；`farm` `LC_BUILD_VERSION minos 12.0`、`nm -u` 命中 `SecTrustCopyCertificateChain` 1 处；`node scripts/verification/macos-min-system.mjs <包内 farm>` 断言失败：`minos=12.0 高于声明的 11.0`（与 #4 一致） |
| 5 | 替换安装：退出运行中的 Farm → `pkill` → `rm -rf /Applications/Farm.app` → `cp -R` → `xattr -dr com.apple.quarantine` → `hdiutil detach`（rc 全 0） | 通过；安装后 `farm` `c542f515…96d70c`、`farm-gui` `d70383a2…fd0317`，与包内一致 |
| 6 | `caffeinate -u -t 3` + `open -a /Applications/Farm.app`（rc=0），6 次 2 秒轮询 | 仅 `farm-gui`(53507) 短暂出现，随后全部退出；1989 未监听、SPA `/health` http=000、未生成 `desktop-endpoint.json` |
| 7 | 崩溃报告 `farm_2026-12-13-100129` / `farm-gui_2026-12-13-100129` | `farm`：EXC_CRASH (SIGABRT)、`Termination Reason: DYLD, [0x4] Symbol missing`、缺 `_SecTrustCopyCertificateChain`（hint: built for Mac OS X 12.0）；`farm-gui`：SIGABRT，panic 落在 `tao::…::did_finish_launching` |
| 8 | CLI 对照 `/Applications/Farm.app/Contents/MacOS/farm --no-gui --help` | `dyld: Symbol not found: _SecTrustCopyCertificateChain`，`rc=134` |
| 9 | 取证 | 系统「Farm 意外退出」报告截图 `s12_01-official-crash.png`（含 Version 2026.12.4、panic 栈）；`cliclick c:1089,912` 点「好」关闭，避免影响后续启动 |

**结论：第 15 次复现 [#4](https://github.com/liuzhuogood/Farm/issues/4)**，根因与 11-27 起各轮一致：包内 `farm` 仍是 Go 1.25 旧构建（`minos 12.0` + macOS 12 专属符号），而 `Info.plist` 声明 `10.13`。

## 阶段二：当日 main 构建的服务替换（通过）

这一步验证「按 macOS 11 构建随包服务」的修复路径与当日功能面，不代表发布包已修好。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git worktree add --detach /tmp/farm-clean-main 83a51aa` + 复用 `frontend/node_modules` | 干净副本，`git status` 为空；未改动前台工作区的 2 个在研文件 |
| 2 | `vue-tsc -b` + `vite build`（产物 `web/dist` 内嵌进 Go 二进制） | 通过（built in 501ms；仅有 >500 kB chunk 提示） |
| 3 | `GOOS=darwin GOARCH=amd64 node scripts/go-build.mjs -o /tmp/s12-1213/farm-amd64 .` | `farm-amd64 minOS 11.0（声明 11.0）`；40,540,864 字节；sha256 `b41a4ab0db89…1ede3f`；`otool` 复核 `minos 11.0` |
| 4 | `node scripts/verification/macos-min-system.mjs farm-amd64` | PASS（minos=11.0，无 macOS 12 专属符号）；同一脚本对正式包断言失败，见阶段一 #4 |
| 5 | `scp` 到 S12 后复核摘要（两侧一致 `b41a4ab0…`）；备份原件 `farm-2026.12.4-orig`，替换包内 `farm`，`codesign --force --deep -s -`（rc=0） | 通过；安装后 `farm` `a6ce0030…cc7d7ef`（重签名后摘要变化）、`minos 11.0` |
| 6 | `caffeinate -u -t 3` + `open -a`，10 次 2 秒轮询 | 第 8 次起 `farm-gui`(53677) + `farm`(53679) 常驻，1989 LISTEN，`/api/desktop/health` 无令牌 401 / 带令牌 200 `{"status":"ready"}`，生成 `desktop-endpoint.json`（port 1989, pid 53679）与 `desktop-ready-53677.json`，之后 3 次轮询无波动 |

## 阶段三：接口与功能面（通过，1 项环境限制）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 路由矩阵 `/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/fram.skill`、`/api/version/health`、`/api/version/status` | 全部 200（SPA 1760B、OpenAPI 351,454B、fram.skill 16,129B、health 25B、status 101B） |
| 2 | `GET /api/version/check` | **失败（环境项）**：`github api request failed: … lookup api.github.com: no such host`，3 次重试一致；S12 当前出网 DNS 异常（`ping github.com` / `curl https://www.baidu.com` 均失败，网关 `10.0.0.1` 可 ping 通），非应用缺陷；接口本身仍返回 200 与 `current_version=v2026.12.9` |
| 3 | `GET /api/dependencies` | ADB 内置 36.0.2（`…/dependencies/adb/adb`）、Python `/usr/local/bin/python3` 3.15.2、scrcpy-server 内置「与 App 配套」，均已安装 |
| 4 | `GET /api/devices` | Redmi `state=device`、`online=true`、`auto_reconnect=true`，含电量 100%、CPU 温度、前台 `com.miui.home` 遥测 |
| 5 | Bearer 鉴权边界 | `/api/desktop/health` 无令牌 401、带 `desktop-ready` 令牌 200；`/api/devices`、`/api/adb/lan`、`/api/version/desktop-endpoint` 本机直连免令牌 200（与鉴权约定一致） |
| 6 | `GET/PUT /api/adb/lan` | `GET` → `{"enabled":false,"port":5555}`；`PUT {"enabled":true}` → `true`；`PUT {"enabled":false}` → 恢复 `false`；多带 `port` 字段返回 `enabled 必须为布尔值`（预期校验） |
| 7 | `POST /api/automation/act?title=…&serial=…`（纯文本 `adb shell input keyevent KEYCODE_WAKEUP` / `wm dismiss-keyguard` / `input swipe` / `keyevent KEYCODE_HOME`） | 全部 200 且 `状态 已完成`（累计 13 条任务）；`keyevent KEYCODE_WAKEUP` 走 `keyevent` 通道会被拒（`invalid keyevent name`），改 `adb shell` 前缀后正常 |
| 8 | `GET /api/automation/observe?serial=…` | 设备休眠时 502 `fetch ui xml: invalid UI XML`（已知条件），唤醒后 200：`screen 1080x2400 · app: Home (com.miui.home) · portrait · keyboard hidden`，耗时 8.4s |
| 9 | `GET /api/automation/tasks?serial=…` | 200，13 条任务（本轮 6 条 + 历史），含步骤耗时与 artifacts |

## 阶段四：界面、投屏与小窗（通过）

S12 的原生截屏本轮可用（崩溃对话框取证成功），但为避免遮挡与陈旧帧，页面级证据仍走 `ssh -L 21989:127.0.0.1:1989` + 开发机 headless Chrome（CDP）渲染。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 桌面端 8 个页面（1440×900）：`/`、`/tasks`、`/api`、`/ai-integration`、`/files`、`/dashboard`、`/settings/general`、`/settings/dependencies` | 全部渲染正常，侧栏可见、无横向溢出（`scrollWidth === innerWidth === 1440`）；截图 `s12_02`–`s12_14` |
| 2 | 手机端适配（CDP `Emulation.setDeviceMetricsOverride` 390×844@2x） | 8 个页面均出现底部标签栏「手机端主导航」（设备/任务/AI/API/设置）、侧栏隐藏、`scrollWidth === innerWidth === 390`（无横向溢出）；截图 `m_02`–`m_14` |
| 3 | 投屏出画（桌面 1440×900 的 `/player?serial=…`） | canvas 339×775（比例 0.4374，设备 448×1024=0.4375），画面为设备真实桌面；服务端 `[ws] server 就绪 serial=10.0.0.30:5555 codec=h264 448x1024`；截图 `s12_19-ui-player-a.png` |
| 4 | WS 帧是否流动（两次取镜像画面，中间在设备上从桌面滑到应用抽屉） | canvas 裁剪区变化像素占比 **0.9946**（65,960 采样点），画面实时更新；证据 `s12_19-ui-player-a.png` → `s12_19-ui-player-b.png` |
| 5 | 手机端投屏（390×844@2x） | canvas 297×679（比例 0.4374），帧差 **0.9950**；截图 `s12_18-m-player-a.png` / `s12_18-m-player-b.png` |
| 6 | 首页点设备卡片打开小窗（CDP 点击按 serial 文本定位到的卡片矩形 268×478 中心，先 `mouseMoved` 再按下抬起） | 小窗打开，canvas 350×800 实时镜像（`s12_20-ui-float.png`）；帧差 0.0001 属静态桌面（设备画面未变化），另做小窗帧流动验证见 #8 |
| 7 | 小窗面积自适应（三种视口） | 1440×900 → 350×800（0.4375）、800×500 → 201×459（0.4379）、390×844 → 349×798（0.4373），与设备 448×1024（0.4375）一致，比例不变；截图 `s12_21-float-800x500.png`、`s12_22-float-390x844.png` |
| 8 | 小窗帧流动（小窗内两次取图，中间设备滑到应用抽屉） | 帧差 **0.9962**（70,000 采样点），确认不是「连接中…」占位；证据 `s12_23-float-home.png` → `s12_24-float-appdrawer.png` |
| 9 | 原生 App 窗口 | 窗口在桌面渲染（设备卡片、悬浮工具条、窄宽度布局），但被 UURemote 窗口与「登录网易 UU 远程」弹窗部分遮挡，远端 `screencapture` 两次取到同一帧（陈旧帧），仅作存在性证据：`s12_25-native-app.png` |
| 10 | 运行日志 | `desktop.log` 自 10:02 起 `ERROR` 行数 **0**；`[webrtc] WebRTC 视频通道已启用`、`[ws] server 就绪 … 448x1024`、`startSession 就绪耗时=513ms skippedPush=true` 正常；06:25 曾因设备侧 adbd 重启出现 `device offline`（此后自愈） |

## 观测与异常

- **正式包仍崩溃**：`v2026.12.4` 自 12-04 发布后未再出包，包内 `farm` 的 `minos` 仍是 12.0；当日 `main` 构建入口产出正常（minos 11.0、无 macOS 12 符号），说明修复路径有效、发布门禁仍缺 `macos-min-system.mjs` 断言。
- **本轮无运行时改动**：12-12 10:13 → 12-13 10:00 只有 1 个测试文档提交，回归结论与 12-12 可直接比较，不构成新回退。
- **S12 出网异常（新）**：`nslookup api.github.com` 经 `10.0.0.1` 有时成功，但 `ping`/`curl` 全面解析失败（`github.com`、`www.baidu.com` 均 `000`），导致 `/api/version/check` 连不上 GitHub API。属测试机网络环境问题，非应用回归；`/api/version/status` 仍正常返回 `idle`。
- **小窗静态画面帧差约为 0**：设备桌面静止时小窗帧差 0.0001，不能据此判定未出帧，需在设备侧制造画面变化再统计（#8 为 0.9962）。
- **原生窗口取证受限**：S12 的 UURemote 与系统通知遮挡 Farm 窗口，且远端 `screencapture` 出现陈旧帧；窗口级 UI 结论以隧道 + headless Chrome 渲染为准。
- **WebRTC 通道本轮未协商**：播放走 WS（日志仅 `[ws] server 就绪 … codec=h264 448x1024`），`[webrtc]` 只有启动行、无 `[rtc]` 会话行；与 12-12 相同，该路径仍由 macmini/windows11 记录覆盖。
- **文件管理页为空态**：`/files` 渲染标题与工具条 + 骨架行，右上角「容量信息不可用」，属无设备文件上下文的正常空态。
- **前台工作区隔离**：本轮未 `git stash` 也未改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`；构建走 detached worktree，避免把在研代码打进当日包。

## 验收

**不通过（第 15 次复现 #4）。** 下载、摘要校验、替换安装均通过，但正式包 `v2026.12.4` 在 macOS 11.7.6 上仍启动即被 dyld 终止（`farm` 缺 `_SecTrustCopyCertificateChain`，`farm-gui` 随之 SIGABRT）；当日 `main` 构建（minos 11.0）替换后启动、路由、版本状态、依赖、设备、ADB 开关、自动化、桌面/手机端界面、WS 投屏、小窗自适应与帧流动全部通过。

未覆盖：WebRTC 出画与固定媒体端口、设备旋转后的横屏小窗、应用内更新执行（依赖出网）、macOS 10.13–10.15、Windows/Linux 侧。

## 结论与建议

- 根因未变：Go 1.25 起 darwin `minos` 固定 12.0 且 `crypto/x509` 引用 macOS 12 专属 `SecTrustCopyCertificateChain`；`v2026.12.4` 包内 `farm` 仍是旧构建。`docs/versions/v2026.12.5-fix/tasks.md` 中「正式 DMG 发布后在 S12 复测替换安装」仍无法勾选，需按 `v2026.12.5` 或更高版本发版后再跑一次替换安装。
- 建议把 `scripts/verification/macos-min-system.mjs` 纳入 DMG 发布门禁：本轮它对正式包内的 `farm` 直接断言失败（`minos=12.0 高于声明的 11.0`），可在发版前拦住同类问题。
- S12 出网 DNS 需人工排查（`10.0.0.1` 解析不稳定），否则「检查更新」类用例在 S12 上无法验证。
- 已在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加当日复测说明（第 15 次），不新建 issue。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、代码与发布包、下载与摘要、挂载与 otool、替换安装、启动轮询、崩溃摘要、当日构建与校验、部署、接口矩阵、鉴权、ADB 开关、自动化、收尾状态、UI/投屏/小窗断言、网络与日志）
- 截图：`s12_01-official-crash.png`（正式包崩溃报告）、`s12_02`/`s12_08`–`s12_14`（桌面端 8 页）、`m_02`/`m_08`–`m_14`（手机端 8 页）、`s12_18-m-player-a/b.png`（手机端投屏前后）、`s12_19-ui-player-a/b.png`（桌面端投屏前后）、`s12_20-ui-float.png`（首页小窗）、`s12_21`/`s12_22`（小窗 800×500 与 390×844）、`s12_23`/`s12_24`（小窗帧流动前后）、`s12_25-native-app.png`（原生窗口）
- 报告：`s12_report.html`
