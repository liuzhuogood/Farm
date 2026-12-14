# S12 测试记录（2026-12-14）

## 范围

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试：`git pull` 拉最新代码、比对前一日到当日的功能变动、从 Releases 下载最新正式包替换安装 `/Applications/Farm.app` 并启动验证；正式包仍失败后，用当日 `main` 构建的 `farm`（macOS 11 兼容）替换包内服务，再验证接口、投屏（含 WebRTC）、小窗与手机端适配。

- 代码：`main` = `origin/main` = `b28ef16`（`git fetch` 后无新提交，`git status -sb` 显示 `main...origin/main` 齐平），`VERSION` = `v2026.12.9`
- 工作区：开始时有 2 个与本轮无关的未提交改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，+153/−59，用户侧在研改动，本轮**未触碰**）。为保证「当日 main 构建」对应 `HEAD`，构建在 `git worktree add --detach /tmp/farm-clean-main b28ef16` 的干净副本上进行，前台 `frontend/dist` 未被改动
- 变动范围：12-13 10:09（`b28ef16`，第 15 次 S12 测试）→ 12-14 10:00 期间 `main` 上**没有新的业务提交**（只有 t3 checkpoint 引用），非 docs 路径改动数为 0；`releases/latest` 仍为 `v2026.12.4`（2026-12-04T16:05:01Z 发布，未再出包）。因此本轮按「同包回归 + 补齐上轮未覆盖项」执行
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64 / 16 GB，`10.0.0.12`，SSH 免密可用
- 手机：Redmi（`atom`/M2004J7AC，Android 12）`10.0.0.30:5555` 全程 `state=device`；开跑为锁屏休眠，已用 `adb shell input keyevent KEYCODE_WAKEUP` + `wm dismiss-keyguard` 唤醒解锁
- 开发机：macOS 26.7.1 / arm64，Google Chrome 158.0.8127.108（`--headless=new` + CDP，`websocket-client` 驱动）
- 安装前状态：`/Applications/Farm.app` 为 bundle `2026.12.4` + 12-13 替换进去的 minos 11.0 服务（`farm` sha256 `a6ce0030…7cc7d7ef`，`farm-gui` 48094 / `farm` 48097 常驻、1989 监听）

## 阶段一：v2026.12.4 正式包替换安装（不通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 开发机 `gh release download v2026.12.4`（amd64 GUI DMG），`shasum -a 256` | `farm-v2026.12.4-macos-amd64-gui.dmg` 22,707,648 字节，sha256 `a9803d3b…28dc3d4`，与 Release digest 一致 |
| 2 | `scp` 到 S12 `/tmp/s12-1214/`，设备侧复核摘要 | 一致（同摘要、同字节数） |
| 3 | `hdiutil attach -nobrowse -readonly -mountpoint /tmp/s12-1214/mnt`（rc=0），先 `ls` 确认挂载点内确有 `Farm.app` | 通过（`Farm.app` + `Applications` 软链 + 指引 txt） |
| 4 | 核对包内版本与最低系统 | bundle `2026.12.4`；`LSMinimumSystemVersion=10.13`（`defaults read`）；`farm` `LC_BUILD_VERSION minos 12.0`、`nm -u` 命中 `SecTrustCopyCertificateChain` 1 处；`node scripts/verification/macos-min-system.mjs <包内 farm>` 断言失败：`minos=12.0 高于声明的 11.0`（与 #4 一致） |
| 5 | 替换安装：`osascript quit` → `pkill` → `rm -rf /Applications/Farm.app` → `cp -R` → `xattr -dr com.apple.quarantine` → `hdiutil detach`（rc 全 0） | 通过；安装后 `farm` `c542f515…96d70c`、`farm-gui` `d70383a2…fd0317`，与包内一致 |
| 6 | `caffeinate -u -t 3` + `open -a /Applications/Farm.app`（rc=0），6 次 2 秒轮询 | 仅 `farm-gui`(47926) 短暂出现，随后全部退出；1989 未监听、SPA `/health` http=000、未生成 `desktop-endpoint.json` |
| 7 | 崩溃报告 `farm_2026-12-14-100224` / `farm-gui_2026-12-14-100224` | `farm`：EXC_CRASH (SIGABRT)、`Termination Reason: DYLD, [0x4] Symbol missing`、缺 `_SecTrustCopyCertificateChain`；`farm-gui`：SIGABRT，panic 栈落在 `tao::platform_impl::platform::app_delegate::did_finish_launching` |
| 8 | CLI 对照 `/Applications/Farm.app/Contents/MacOS/farm --no-gui --help` | `dyld: Symbol not found: _SecTrustCopyCertificateChain … built for Mac OS X 12.0`，`rc=134`（Abort trap: 6） |
| 9 | 取证 | 系统「Farm 意外退出」报告截图 `s12_01-official-crash.png`（含 Version 2026.12.4 与 panic 栈）；`cliclick c:1089,912` 点「好」关闭，避免影响后续启动 |

**结论：第 16 次复现 [#4](https://github.com/liuzhuogood/Farm/issues/4)**，根因与 11-27 起各轮一致：包内 `farm` 仍是 Go 1.25 旧构建（`minos 12.0` + macOS 12 专属符号），而 `Info.plist` 声明 `10.13`。

## 阶段二：当日 main 构建的服务替换（通过）

这一步验证「按 macOS 11 构建随包服务」的修复路径与当日功能面，不代表发布包已修好。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git worktree add --detach /tmp/farm-clean-main b28ef16` + 软链复用 `frontend/node_modules` | 干净副本，`git status` 为空；未改动前台工作区的 2 个在研文件 |
| 2 | `vue-tsc -b` + `vite build`（产物 `web/dist` 内嵌进 Go 二进制） | 通过（tsc rc=0，built in 594ms；仅有 >500 kB chunk 提示） |
| 3 | `GOOS=darwin GOARCH=amd64 node scripts/go-build.mjs -o /tmp/s12-1214/farm-amd64 .` | `minOS 11.0（声明 11.0）`；40,540,864 字节；sha256 `b41a4ab0…1ede3f`（与 12-13 同源构建逐字节一致）；`otool` 复核 `minos 11.0`、macOS 12 符号 0 处 |
| 4 | `node scripts/verification/macos-min-system.mjs farm-amd64` | PASS（minos=11.0，无 macOS 12 专属符号）；同一脚本对正式包断言失败，见阶段一 #4 |
| 5 | `scp` 到 S12 后复核摘要（两侧一致）；备份原件 `farm-2026.12.4-orig`，替换包内 `farm`，`codesign --force --deep -s -`（rc=0） | 通过；安装后 `farm` `a6ce0030…cc7d7ef`（重签名后摘要变化）、`minos 11.0` |
| 6 | `caffeinate -u -t 3` + `open -a`，10 次 2 秒轮询 | 第 1 次起 `farm-gui`(48094) + `farm`(48097) 常驻，1989 LISTEN，`/api/desktop/health` 无令牌 401 / 带令牌 200 `{"status":"ready"}`，生成 `desktop-endpoint.json`（port 1989, pid 48097）与 `desktop-ready-48094.json`，之后 9 次轮询无波动 |

## 阶段三：接口与功能面（通过，1 项环境限制）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 路由矩阵 `/`、`/tasks`、`/api`、`/ai-integration`、`/files`、`/dashboard`、`/settings/general`、`/api/openapi.json`、`/fram.skill`、`/api/version/health`、`/api/version/status` | 全部 200（SPA 各 1760B、OpenAPI 351,454B、fram.skill 16,129B、health 25B、status 101B） |
| 2 | `GET /api/version/check` | **失败（环境项）**：`github api request failed: … lookup api.github.com: no such host`；S12 出网不可用（`curl https://www.baidu.com` / `api.github.com` 均 http=000，网关 10.0.0.1 可 ping 通），非应用缺陷；`current_version=v2026.12.9` 正确 |
| 3 | `GET /api/dependencies` | ADB 内置 36.0.2（`…/dependencies/adb/adb`）、Python `/usr/local/bin/python3` 3.15.2、scrcpy-server 内置「与 App 配套」，均 installed |
| 4 | `GET /api/devices` | Redmi `10.0.0.30:5555` `state=device`、`online=true`、`auto_reconnect=true`，电量 100%、`cpu_temp_supported=true`、前台 `com.miui.home` |
| 5 | Bearer 鉴权边界 | `/api/desktop/health` 无令牌 401、带 `desktop-ready` 令牌 200；`/api/devices`、`/api/adb/lan`、`/api/version/status` 本机直连免令牌 200（与鉴权约定一致） |
| 6 | `GET/PUT /api/adb/lan` | `GET` → `{"enabled":false,"port":5555}`；`PUT {"enabled":true}` → `true`；`PUT {"enabled":false}` → 恢复 `false`；多带 `port` 字段返回 `enabled 必须为布尔值`（预期校验） |
| 7 | `POST /api/automation/act?title=…&serial=…`（纯文本 `adb shell input keyevent KEYCODE_WAKEUP` / `wm dismiss-keyguard` / `adb shell input swipe` / `keyevent home`） | 均 200 且「状态 已完成」；本轮累计产生 12 条任务 |
| 8 | `GET /api/automation/observe?serial=…` | 休眠时 502 `fetch ui xml: invalid UI XML`（已知条件）；唤醒后 200：`screen 1080x2400 · app: Home (com.miui.home) · portrait · keyboard hidden` |
| 9 | `GET /api/automation/tasks?serial=…` | 200，收尾时 26 条任务（含本轮 12 条 + 历史），含步骤耗时与 artifacts |
| 10 | `POST /api/webrtc/offer` + `/api/webrtc/answer` + `DELETE /api/webrtc/session`（页面内 `RTCPeerConnection` 校验） | 200；`connected`；`framesDecoded` 11→22→55→66（448×1024 h264，`bytesReceived` 192,770→811,681）；会话存活期服务进程 `lsof -iUDP` 命中 `50000-50099` 段（`10.0.0.12:50003`、`[fe80:4::…]:50061/50077/50027/50083/50044`）；关闭后服务端 `发送=115 丢弃=0` |

## 阶段四：界面、投屏与小窗（通过）

S12 的原生截屏本轮可用（崩溃对话框取证成功），但为避免遮挡与陈旧帧，页面级证据仍走 `ssh -L 22989:127.0.0.1:1989` + 开发机 headless Chrome（CDP）渲染。**本轮换用 22989**：残留的 21989 隧道实际指向 Windows 测试链（`-J liuzhuo@10.0.0.12 test@192.168.244.130`），不是 S12。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 桌面端 8 个页面（1440×900）：`/`、`/tasks`、`/api`、`/ai-integration`、`/files`、`/dashboard`、`/settings/general`、`/settings/dependencies` | 全部渲染正常，侧栏 236px 可见、无横向溢出（`scrollWidth === innerWidth === 1440`）；截图 `s12_02`–`s12_14` |
| 2 | 手机端适配（CDP `Emulation.setDeviceMetricsOverride` 390×844@2x） | 8 个页面均出现底部「手机端主导航」（设备/任务/AI/API/设置，`fixed bottom` 390×57）、侧栏隐藏（宽度 150~300 的侧栏候选数 0）、`scrollWidth === innerWidth === 390`；截图 `m_02`–`m_14` |
| 3 | 投屏出画（桌面 1440×900 的 `/player?serial=…`） | canvas 339×775（比例 0.4374，设备 448×1024=0.4375），服务端 `[ws] server 就绪 serial=10.0.0.30:5555 codec=h264 448x1024`；截图 `s12_19-ui-player-a.png` |
| 4 | WS 帧是否流动（两次取镜像画面，中间在设备上滑到应用抽屉） | canvas 裁剪区变化像素占比 **0.9584**，画面实时更新；证据 `s12_19-ui-player-a.png` → `s12_19-ui-player-b.png` |
| 5 | 手机端投屏（390×844@2x） | canvas 297×679（比例 0.4374），帧差 **0.3871**（打开的应用页面上有静态壁纸/白底区域，属正常差异）；截图 `s12_18-m-player-a.png` / `s12_18-m-player-b.png` |
| 6 | 首页点设备卡片打开小窗（CDP 点击按 serial 文本定位到的卡片矩形 268×478 中心，先 `mouseMoved` 再按下抬起） | 小窗打开，canvas 350×800 实时镜像（`s12_20-ui-float.png`）；首次帧差 0.0001 经复核为**设备已休眠**，唤醒后重测见 #8 |
| 7 | 小窗面积自适应（三种视口） | 1440×900 → 350×800（0.4375）、800×500 → 201×459（0.4379）、390×844 → 349×798（0.4373），与设备 448×1024（0.4375）一致；截图 `s12_21-float-800x500.png`、`s12_22-float-390x844.png` |
| 8 | 小窗帧流动（先 `KEYCODE_WAKEUP` + `keyevent home`，确认 `mWakefulness=Awake` 后，小窗内两次取图，中间设备滑到应用抽屉） | 帧差 **0.9862**（265,980 采样点），确认不是「连接中…」占位；证据 `s12_23-float-frames-a.png` → `s12_23-float-frames-b.png` |
| 9 | 原生 App 窗口 | 窗口在桌面渲染（设备卡片、悬浮工具条、窄宽度布局），但被 UURemote 窗口与「登录网易 UU 远程」弹窗部分遮挡，远端 `screencapture` 仍有陈旧帧条纹，仅作存在性证据：`s12_25-native-app.png` |
| 10 | 运行日志 | `desktop.log` 2026-12-14 全天 `ERROR` 行数 **0**；`[ws] server 就绪 … 448x1024`、`[webrtc] WebRTC 视频通道已启用（H.264 直通，ICE-Lite，无 STUN/TURN，媒体 UDP 50000-50099）`、`[webrtc] 连接状态 … state=connected/closed`、`[rtc] 会话已关闭 … dropped=0` 均正常 |

## 观测与异常

- **正式包仍崩溃**：`v2026.12.4` 自 12-04 发布后未再出包，包内 `farm` 的 `minos` 仍是 12.0；当日 `main` 构建入口产出正常（minos 11.0、无 macOS 12 符号），修复路径有效、发布门禁仍缺 `macos-min-system.mjs` 断言。
- **本轮无运行时改动**：12-13 10:09 → 12-14 10:00 没有业务提交，回归结论与 12-13 可直接比较，不构成新回退。
- **S12 出网异常（延续）**：`curl https://www.baidu.com`、`https://api.github.com` 均 http=000，`/api/version/check` 报 `no such host`；属测试机网络环境问题，非应用回归。
- **设备休眠时帧差约为 0**：小窗首轮帧差 0.0001，`dumpsys power` 显示 `mWakefulness=Asleep`；唤醒并 `keyevent home` 后重测为 0.9862，不能据静态帧差判定投屏停帧。
- **WebRTC 本轮首次在 S12 验证出画**：`framesDecoded` 25 秒内 11→66，媒体端口落在 `50000-50099`；服务端日志 `发送=115 丢弃=0`，推翻「S12 只能走 WS」的旧观察（旧轮只是页面未发起 WebRTC 会话）。
- **原生窗口取证受限**：S12 的 UURemote 与系统通知遮挡 Farm 窗口，且远端 `screencapture` 仍有陈旧帧；窗口级 UI 结论以隧道 + headless Chrome 渲染为准。
- **文件管理页为空态**：`/files` 渲染标题与工具条 + 骨架行，右上角「容量信息不可用」，属无设备文件上下文的正常空态。
- **前台工作区隔离**：本轮未 `git stash` 也未改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`；构建走 detached worktree，避免把在研代码打进当日包。

## 验收

**不通过（第 16 次复现 #4）。** 下载、摘要校验、替换安装均通过，但正式包 `v2026.12.4` 在 macOS 11.7.6 上仍启动即被 dyld 终止（`farm` 缺 `_SecTrustCopyCertificateChain`，`farm-gui` 随之 SIGABRT）；当日 `main` 构建（minos 11.0）替换后启动、路由、版本状态、依赖、设备、ADB 开关、自动化、WebRTC 出画与媒体端口、桌面/手机端界面、WS 投屏、小窗自适应与帧流动全部通过。

未覆盖：设备旋转后的横屏小窗（Redmi 侧 `settings put system user_rotation` 无效，已知限制）、应用内更新执行（依赖出网）、macOS 10.13–10.15、Windows/Linux 侧本轮。

## 结论与建议

- 根因未变：Go 1.25 起 darwin `minos` 固定 12.0 且 `crypto/x509` 引用 macOS 12 专属 `SecTrustCopyCertificateChain`；`v2026.12.4` 包内 `farm` 仍是旧构建。`docs/versions/v2026.12.5-fix/tasks.md` 中「正式 DMG 发布后在 S12 复测替换安装」仍无法勾选，需按 `v2026.12.5` 或更高版本发版后再跑一次替换安装。
- 建议把 `scripts/verification/macos-min-system.mjs` 纳入 DMG 发布门禁：本轮它对正式包内的 `farm` 直接断言失败（`minos=12.0 高于声明的 11.0`），可在发版前拦住同类问题。
- S12 出网 DNS 需人工排查（`10.0.0.1` 解析不稳定），否则「检查更新」类用例在 S12 上无法验证。
- 已在 [#4](https://github.com/liuzhuogood/Farm/issues/4) 追加当日复测说明（第 16 次），不新建 issue。

## 文件证据

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`（环境、代码与发布包、下载与摘要、挂载与 otool、替换安装、启动轮询、崩溃摘要、当日构建与校验、部署、接口矩阵、鉴权、ADB 开关、自动化、WebRTC、UI/投屏/小窗断言、网络与日志、收尾状态）
- 截图：`s12_01-official-crash.png`（正式包崩溃报告）、`s12_02`/`s12_08`–`s12_14`（桌面端 8 页）、`m_02`/`m_08`–`m_14`（手机端 8 页）、`s12_18-m-player-a/b.png`（手机端投屏前后）、`s12_19-ui-player-a/b.png`（桌面端投屏前后）、`s12_20-ui-float.png`（首页小窗）、`s12_21`/`s12_22`（小窗 800×500 与 390×844）、`s12_23-float-frames-a/b.png`（小窗帧流动前后）、`s12_25-native-app.png`（原生窗口）、`s12_26-webrtc.png`（WebRTC 页面）
- 报告：`s12_report.html`
