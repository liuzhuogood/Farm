# Windows 11 测试记录（2026-12-10）

## 范围

上一轮 Windows 11 测试为 2026-12-08（`main` `f9d3490`，证据 `docs/test/2026-12-08/`）。本轮基线 `main` `c01b374`（`git pull --ff-only` 后与 `origin/main` 一致，工作区干净），期间提交：

- `6ac6a7d`：`fix(player)` 小窗按画面面积适配旋转，横屏不再压成一条（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`）。
- `a9f6a5c`：`feat(mobile)` 手机端适配 v2026.12.9，页面与面板窄屏重排（`VERSION`、`desktop/*` 版本号、前端与文档）。
- `542218f`、`ff5b640`、`c01b374`：S12 / Mac mini 测试记录与手机端验证截图，仅文档。

两条功能提交都属于 **v2026.12.9 未发布内容**：`VERSION` 已是 `v2026.12.9`，`docs/versions/v2026.12.9-feature` 仍有 2 项未完成；发布侧 `releases/latest` 仍是 `v2026.12.4`（tag 发布 2026-12-04T16:05Z）。这两处改动分别位于前端 `dist`（随包内嵌）与 Tauri 桌面壳（Windows 包由 CI 的 MSVC 工具链产出，开发机无法交叉编译），因此**不在本轮可测包内**，本轮按工作流执行 `v2026.12.4` 正式版的同包替换安装复测。

测试包：`farm-windows-gui-amd64.exe` 44,775,936 字节，SHA-256 `9da03c9e7eac3bb6d1dcaf8eea43448c6de4fe5b9874caf55e0d1a3ac01afa00`（与 Release digest 一致）。

- 测试机：`WIN11TEST`（VMware 虚机，开工时未运行，宿主 `vmrun start ... nogui` 拉起），Windows 11 企业版评估版 LTSC，build 26100，交互会话 `test`（console，自动登录）。
- 宿主：`10.0.0.12`，虚机网卡仍为 `nat/vmnet8`，guest `192.168.244.130`（`10.0.0.119` 自 12-02 起不可达）；开发机经 `ssh -J liuzhuo@10.0.0.12` 访问，CDP 走 `-L 19222:127.0.0.1:9222`，HTTP 走 `-L 21989:127.0.0.1:1989`。
- 浏览器：Edge `158.0.4370.61`（`LogonType Interactive` 计划任务 `W11Edge1210` 在登录会话启动，`--remote-debugging-port=9222 --remote-allow-origins=* --user-data-dir=C:\Users\test\edge-1210 --disable-features=CalculateNativeWinOcclusion --app`）。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / MIUI 13.0.8，WiFi ADB `10.0.0.30:5555`。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git pull --ff-only` 核对分支与改动保护 | 通过：`HEAD`=`origin/main`=`c01b374`，工作区干净，无需拉取 |
| 2 | 宿主 `vmrun start` 拉起虚机并确认地址 | 通过：`vmrun list` 显示运行；`getGuestIPAddress` 期间报 Tools 未就绪（预期），改读 vmnet8 leases 与跳板 SSH 确认 `192.168.244.130` |
| 3 | 开发机下载 `farm-windows-gui-amd64.exe`，`shasum -a 256` 与 Release digest 比对 | 通过：`9da03c9e…afa00` 一致 |
| 4 | scp 至 `C:\Users\test\w11-1210\`，两侧 `Get-FileHash` 复核 | 通过：包 / 已安装 `桌面\Farm.exe` / 备份 `Farm-2026.12.4-prev1210.exe.bak` 前 16 位均 `9DA03C9E7EAC3BB6` |
| 5 | 替换安装：停止残留 Farm 进程（开工时 0 个）、备份旧包、覆盖 `桌面\Farm.exe` | 通过：安装后 44,775,936 字节、mtime `2026/12/10 0:03:09` |
| 6 | 交互会话计划任务 `W11Launch1210` 启动桌面端 | 通过：Farm 8596 + runtime farm.exe 1836，`127.0.0.1:1989` 监听，`desktop-ready-8596.json` 生成 |
| 7 | 接口矩阵（Bearer 令牌取 `desktop-ready-*.json` 最新一份） | 通过：`/api/version/health` → `v2026.12.4`；`/api/version/status` `state=idle`；`/api/desktop/health` `ready`；`/api/version/check` `current=latest=v2026.12.4`、`has_update=false`、`channel=stable`、`update_method=app`；`/api/webrtc/poc` 404；`/`、`/tasks`、`/api`、`/fram.skill`、`/api/openapi.json` 均 200 |
| 8 | 依赖与设备发现 | 通过：`/api/dependencies` 内置 ADB `36.0.2` 已安装（`…\Roaming\com.farm.desktop\dependencies\adb\adb.exe`）；`/api/devices` → `10.0.0.30:5555` `state=device`、`auto_reconnect=true`；`/api/automation/devices` 文本「设备 "Redmi" · 在线」；`/api/adb/lan` → `{"enabled":false,"port":5555}` |
| 9 | 设备预处理：唤醒、解锁、打开时钟秒表页（设备原为 `Asleep` + USB 调试弹窗） | 通过：`mWakefulness=Awake`，焦点 `DeskClockTabActivity`；`stay_on_while_plugged_in=0`、`screen_off_timeout=60000` 记录基线 |
| 10 | 页面渲染（设备列表） | 通过：`/` 渲染「设备列表 · Redmi · 相册 com.miui.gallery」卡片，`document.visibilityState=visible`，视口 1264×858（截图 01） |
| 11 | 局域网 ADB 开关：设置 → 通用设置，CDP 真实鼠标点击两次 | 通过：`#lan-adb role=switch`，`aria-checked` `false→true→false`，每次与 `GET /api/adb/lan` 同步（`enabled:true` → `enabled:false`），无 `[role=alert]`（截图 02、03、04） |
| 12 | 镜像页 WS 出画 | 通过：`/player?serial=…` canvas `448×1024`（rect 321×733）；秒表计时动画下两帧差异 1,336 像素（阈值 >16），帧在流动（截图 05） |
| 13 | 镜像区点击下传（CDP 鼠标，设备坐标 996,136「更多设置」） | 通过：`mCurrentFocus` 由 `DeskClockTabActivity` 变为 `PopupWindow:f063920`（时钟「更多设置」菜单弹出，截图 06） |
| 14 | WebRTC 出画（页面上下文 `RTCPeerConnection`，先起探针再短轮询） | 通过：offer 200，`codec=h264`、`448×1024`、`m=video 9 UDP/TLS/RTP/SAVPF 102`、candidate `192.168.244.130:50051`（落在 `50000-50099`）；answer 200 `{"ok":true}`，`connectionState=connected`；`framesDecoded` 0→49、`bytesReceived` 42 KB→151 KB、探针 `readyState=4`、`currentTime` 3.69（截图 07） |
| 15 | 任务记录 / API / AI 集成页渲染 | 通过：`/tasks` 列出本轮 3 条自动化任务（含步骤与耗时）、`/api` 显示服务地址与接口入口、`/ai-integration` 正常渲染（截图 08、09、10） |
| 16 | 设置子页渲染（依赖 / 关于） | 通过：依赖页列出 scrcpy-server 4.0 等内置依赖，关于页「当前版本 v2026.12.4」（截图 11、12） |
| 17 | 自动化 observe | 通过：`GET /api/automation/observe?serial=…&formats=ref,ocr&diff=false&settle_ms=300` → 200，`screen 1080x2400 · app: Home`，57 行元素带 `@X,Y` |
| 18 | 自动化 act：`tap @413,902`（相册）→ `keyevent back`×2 → `check 相册` | 通过：`tap` 1/1，焦点变为 `com.miui.gallery/.activity.HomePageActivity`；两次 `back` 回到桌面；`check 相册` 命中 1/1（`tree:uiautomator`） |
| 19 | 自动化参数校验：未知 serial | 通过：`POST /api/automation/act?serial=bad` → 404 `device_unavailable: serial "bad" is unknown or offline` |
| 20 | 侧边栏「重启 ADB 服务」（`POST /api/adb/restart`） | 通过：200；10 次 ×9 s 轮询（90 s）首个采样 `offline`、其余全程 `state=device`，`auto_reconnect=true`；scrcpy 重连失败 3 次（`device '10.0.0.30:5555' not found`）后约 12 s 恢复 `[ws] server 就绪 codec=h264 976x2176` |
| 21 | ADB 重启后 WS 复测 | 通过：新会话 canvas `976×2176`，两帧差异 1,205 像素，帧在流动（截图 13） |
| 22 | 小窗（浮动播放器）打开 | 通过：设备卡片点击后浮出小窗，canvas `2400×1072`（设备当时为相册横屏），尺寸两次采样稳定 360×161，比例与画面一致未压扁（截图 14） |
| 23 | 收尾：原生窗口取证 + 设备还原 + 关闭 Edge | 通过：`W11Shot1210` 交互会话截屏（Farm + Edge 窗口同在，截图 15）；设备回桌面并锁屏 `mWakefulness=Asleep`，`stay_on_while_plugged_in=0`、`screen_off_timeout=60000` 与基线一致；Edge 进程 0，桌面端 2 个进程继续运行、`1989` 仍在监听 |

## 结论

- `v2026.12.4` 正式版在 Windows 11（build 26100）上：替换安装、交互会话启动、版本/状态/更新检查接口、依赖与设备发现、设备列表 / 任务记录 / API / AI 集成 / 依赖 / 关于页渲染、局域网 ADB 开关、WS 出画、触控下传、WebRTC 出画、自动化 observe/act、ADB 重启后保持授权、小窗打开、设备还原，全部通过；与 12-08 相比无功能回退。
- 本轮无新增缺陷，不新建 issue、不追加评论。
- `v2026.12.9` 的两条功能提交（小窗旋转适配、手机端窄屏重排）不在本轮测试包内，需在发布 `v2026.12.9` 后用对应包复测。

## 观察项与未执行

- **包内无昨日功能改动**：`v2026.12.9` 尚未发布，`v2026.12.4` 包内嵌的前端 `dist` 与 Tauri 桌面壳仍是旧版本；Windows 包由 CI 在 MSVC 环境产出，开发机无法交叉编译，因此本轮只能做同包回归。
- **OCR 服务在 Windows 上不可用（环境项，非本轮回归）**：`observe` 的 `automation.observe.stage` 日志报 `所有 OCR 服务均不可用`（`127.0.0.1:8032`、`127.0.0.1:8031`、`10.0.0.11:8000` 均连接被拒），随后降级为纯 Accessibility 感知，`formats=ref,ocr` 仍返回 57 行。测试机未部署 OCR 服务，与 12-08 一致，不据此判定接口回归。
- **小窗画面为横屏尺寸**：本轮打开小窗时设备停在相册横屏，canvas 为 `2400×1072`；12-08 记录的是竖屏 `448×1024` / `976×2176`，两者都属正常，小窗尺寸随画面比例变化。
- **PowerShell 控制台显示中文为乱码**：`Invoke-WebRequest` 结果在 GBK 控制台打印成 `è¯·å¨ App å†…`，用 curl + Python 复核 `GET /api/version/check` 的 `release_notes` 是正确 UTF-8，不是接口编码缺陷。
- **`desktop.log` 混有历史记录**：日志文件跨轮次追加，本轮按 `2026/12/10` 过滤后 204 行入档。
- 未执行：USB 设备插入 → `tcpip 5555` 真机链路（虚机无 USB 直通）、应用内更新（guest 内 GitHub 不可达）、beta 通道隔离与 8081 实例、长时间稳定性、多设备群控、小窗旋转适配（改动未随包发布）。

## 测试机侧产物

- 目录：`C:\Users\test\w11-1210\`（`farm-windows-gui-amd64.exe`、`install.ps1`、`launch.ps1`、`regtask.ps1`、`edge.ps1`、`regedge.ps1`、`shot.ps1`、`regshot.ps1`、`api.ps1`、`logs.ps1`、`dumplog2.ps1`、`devprep.ps1`、`devunlock.ps1`、`devclock.ps1`、`devfocus.ps1`、`devrestore.ps1`、`probe.ps1`）。
- 输出：`launch.txt`、`edge.txt`、`farm-channels.log`、`farm-desktop-1210.log`、`windows11_15-desktop-native.png`。
- 备份：`桌面\Farm-2026.12.4-prev1210.exe.bak`（与本轮安装包同摘要）。
- 计划任务：`W11Launch1210`、`W11Edge1210`、`W11Shot1210`（均为 `Interactive` + `-WindowStyle Hidden`）。
- 开发机侧：`/tmp/w11-2026-12-10/` 下 `cdp.py`、`runps.sh`、`step_home.py`、`step_settings.py`、`step_player.py`、`step_tap.py`、`webrtc_start.js`、`step_webrtc_*.py`、`step_pages*.py`、`step_adbrestart.py`、`step_float.py`、`api_matrix.txt`。

## 文件

- 步骤：`windows11_steps.md`（当前文件）
- 日志：`windows11_logs.txt`
- 报告：`windows11_report.html`
- 截图：`windows11_01-ui-home.png`、`windows11_02-lanadb-before.png`、`windows11_03-lanadb-on.png`、`windows11_04-lanadb-off.png`、`windows11_05-player-ws.png`、`windows11_06-player-tap.png`、`windows11_07-player-webrtc.png`、`windows11_08-ui-tasks.png`、`windows11_09-ui-api.png`、`windows11_10-ui-ai.png`、`windows11_11-ui-dependencies.png`、`windows11_12-ui-about.png`、`windows11_13-player-ws-after-adb-restart.png`、`windows11_14-ui-float-window.png`、`windows11_15-desktop-native.png`
