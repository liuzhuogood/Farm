# Windows 11 测试记录（2026-12-08）

## 范围

上一轮 Windows 11 测试为 2026-12-07（`main` `f5b4be4`，证据 `docs/test/2026-12-07/`）。本轮基线 `main` `f9d3490`（与 `origin/main` 一致，`git fetch` 后无需拉取），期间提交：

- `379a71d`：`go-build.mjs` 对 darwin 产物做 macOS 11 overlay 与 minos 改写（`v2026.12.5-fix`），只影响 macOS 构建。
- `f9d3490`：S12 测试记录与反例二进制路径修正，仅文档。

两处未提交改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，属其他任务）保持原样，未纳入本轮判定。

发布侧无新包：`releases/latest` 仍为 `v2026.12.4`（tag 发布 2026-12-04T16:05Z），最高版本记录 `docs/versions/v2026.12.5-fix` 已开发完成但尚未发布。因此本轮是 `v2026.12.4` 同包替换安装复测。

测试包：`farm-windows-gui-amd64.exe` 44,775,936 字节，SHA-256 `9da03c9e7eac3bb6d1dcaf8eea43448c6de4fe5b9874caf55e0d1a3ac01afa00`（与 Release digest 一致）。

- 测试机：`WIN11TEST`（VMware 虚机，开工时未运行，`vmrun start` 拉起），Windows 11 企业版评估版 LTSC，build 26100。
- 宿主：`10.0.0.12`，虚机网卡 `nat/vmnet8`，guest `192.168.244.130`，开发机经 `ssh -J liuzhuo@10.0.0.12` 访问，CDP 走 `-L 19222:127.0.0.1:9222` 转发。
- 浏览器：Edge `158.0.4370.61`（经 `LogonType Interactive` 计划任务 `W11Edge1208` 在登录会话启动，`--remote-debugging-port=9222 --remote-allow-origins=* --disable-features=CalculateNativeWinOcclusion --app`）。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / MIUI 13.0.8，WiFi ADB `10.0.0.30:5555`。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` 核对分支与改动保护 | 通过：`HEAD`=`origin/main`=`f9d3490`；两处未提交改动保留 |
| 2 | 宿主 `vmrun start` 拉起虚机并确认地址 | 通过：`vmrun list` 显示运行；leases 最新 `WIN11TEST`=`192.168.244.130`，经跳板 SSH 可达（`10.0.0.119` 自 12-02 起已不可达） |
| 3 | 开发机下载 `farm-windows-gui-amd64.exe`，`shasum -a 256` 与 Release digest 比对 | 通过：`9da03c9e…afa00` 一致 |
| 4 | scp 至 `C:\Users\test\w11-1208\`，两侧 `Get-FileHash` 复核 | 通过：两侧前 16 位 `9DA03C9E7EAC3BB6` 一致 |
| 5 | 替换安装：停止 12-07 启动的实例（pid 1320/10708）、备份 `Farm-2026.12.4-prev1208.exe.bak`、覆盖 `桌面\Farm.exe` | 通过：安装后 44,775,936 字节，摘要与上传包一致 |
| 6 | 交互会话计划任务 `W11Launch1208` 启动桌面端 | 通过：Farm 5328 + runtime 7164，`127.0.0.1:1989` 监听，`desktop-ready-5328.json` 生成 |
| 7 | 接口矩阵 | 通过：`/api/version/health` → `v2026.12.4`；`/api/version/status` `state=idle`；`/api/desktop/health` `ready`；`/api/webrtc/poc` 404；`/`、`/tasks`、`/api`、`/fram.skill`、`/api/openapi.json` 均 200 |
| 8 | 设备发现 | 通过：`/api/devices` → `10.0.0.30:5555` `state=device`、`auto_reconnect=true`；`/api/automation/devices` 文本「设备 "Redmi" · 在线」；`/api/adb/lan` → `{"enabled":false,"port":5555}` |
| 9 | 页面渲染（设备列表 / 任务记录 / API） | 通过：三页正常渲染，`document.visibilityState=visible`（截图 01、08、09） |
| 10 | 局域网 ADB 开关：设置 → 通用设置 → 设备与电源，CDP 真实鼠标点击两次 | 通过：`#lan-adb role=switch`，`aria-checked` `false→true→false`，每次与 `GET /api/adb/lan` 同步（`enabled:true` → `enabled:false`），无 `[role=alert]`（截图 02、03、04） |
| 11 | 镜像页 WS 出画 | 通过：`/player?serial=…` canvas `448×1024`；设备侧秒表计时动画下两帧差异 1,845 像素（阈值 >16），帧在流动（截图 05） |
| 12 | 镜像区点击下传（CDP 鼠标，设备坐标 996,136「更多设置」） | 通过：`mCurrentFocus` 由 `DeskClockTabActivity` 变为 `PopupWindow`（时钟「更多设置」菜单弹出，截图 06） |
| 13 | WebRTC 出画（页面上下文 `RTCPeerConnection`） | 通过：offer 200，`codec=h264`、`448×1024`、`m=video 9 UDP/TLS/RTP/SAVPF 102`、candidate `192.168.244.130:50017`（落在 `50000-50099`）；answer 200 `{"ok":true}`，`connectionState=connected`；`framesDecoded` 3→67→104→157→208、`bytesReceived` 58 KB→425 KB、探针 `readyState=4`、`currentTime` 0.39→14.52（截图 07） |
| 14 | 自动化 observe | 通过：`GET /api/automation/observe?serial=…&formats=ref,ocr&diff=false&settle_ms=300` → 200，`screen 1080x2400 · app: Home`，57 个元素带 `@X,Y` 坐标 |
| 15 | 自动化 act：`tap @413,844`（相册）→ `keyevent back` → `check 相册` | 通过：`tap` 完成 1/1，焦点变为 `com.miui.gallery/.HomePageActivity`；`keyevent back` 回到 `com.miui.home`；`check 相册` 命中 1/1（`tree:uiautomator`） |
| 16 | 自动化参数校验：未知 serial | 通过：`POST /api/automation/act?serial=bad` → 404 `device_unavailable`（与 12-07 记录一致） |
| 17 | 侧边栏「重启 ADB 服务」（`POST /api/adb/restart`） | 通过：`{"ok":true}` 200；随后 10 次 ×9 s 轮询（90 s）设备全程 `state=device`；期间 scrcpy 重连失败 3 次（`device '10.0.0.30:5555' not found`）约 6 s 后恢复 `server 就绪 codec=h264 976x2176`，WS 出画复测两帧差异 229,204 像素（截图 10） |
| 18 | 收尾还原 | 通过：设备回桌面并锁屏（`mWakefulness=Asleep`、`mScreenState=OFF`），`stay_on_while_plugged_in=0`、`screen_off_timeout=60000` 未被改动；关闭 Edge；桌面端继续运行（pid 5328/7164，端口 1989）（截图 11） |

## 结论

- `v2026.12.4` 正式版在 Windows 11（build 26100）上：替换安装、交互会话启动、版本/状态接口、设备发现、三页渲染、局域网 ADB 开关、WS 出画、触控下传、WebRTC 出画、自动化 observe/act、ADB 重启后保持授权，全部通过；与 12-07 相比无功能回退。
- 本轮无源码改动与新增缺陷，不新建 issue、不追加评论。

## 观察项与未执行

- **WS 首连分辨率与重启后不同（非缺陷）**：首连会话按 scrcpy 默认 `max_size=1024` 出 `448×1024`；ADB 重启后的新会话带画质参数出 `976×2176`。两种尺寸均正常出帧，日志见 `[ws] server 就绪` 行。
- **WebRTC 桥接未应答会占用到超时**：脚本首轮 offer 已建立但未回 answer（中途异常退出），后续 offer 报 502 `ICE 候选收集超时`，等旧桥接回收后正常；属于测试脚本时序问题，不是产品缺陷。
- **页内 `RTCPeerConnection` 探针不要 await 整段**：等待 20 s 以上出画时，`Runtime.evaluate` 会超过 CDP WebSocket 超时；改为先启动探针写入 `window.__rtc`，再短轮询。
- **桌面截屏仍需交互会话**：SSH 会话内 `CopyFromScreen` 报「句柄无效」，与避坑指南一致，改用 `W11Shot1208` 计划任务截图。
- 未执行：USB 设备插入 → `tcpip 5555` 真机链路（虚机无 USB 直通设备）、应用内更新（guest 内 GitHub 不可达）、beta 通道隔离与 8081 实例、长时间稳定性、多设备群控、设备旋转下的小窗适配（相关改动仍在工作区未提交）。

## 测试机侧产物

- 目录：`C:\Users\test\w11-1208\`（`farm-windows-gui-amd64.exe`、`install.ps1`、`launch.ps1`、`regtask.ps1`、`edge.ps1`、`regedge.ps1`、`api.ps1`、`hash.ps1`、`post.ps1`、`logs.ps1`、`dumplog.ps1`、`shot.ps1`、`regshot.ps1`、`badserial.ps1`）。
- 输出：`launch.txt`、`edge.txt`、`farm-desktop-tail.log`、`farm-channels.log`、`desktop-restored.png`。
- 备份：`桌面\Farm-2026.12.4-prev1208.exe.bak`（与当前包同摘要，12-07 安装的正式版）。
- 计划任务：`W11Launch1208`、`W11Edge1208`、`W11Shot1208`（均为 `Interactive` + `-WindowStyle Hidden`）。
- 开发机侧：`/tmp/w11-2026-12-08/` 下 `cdp.py`、`step_home.py`、`step_settings.py`、`step_player.py`、`step_tap.py`、`webrtc_start.js`。

## 文件

- 步骤：`windows11_steps.md`（当前文件）
- 日志：`windows11_logs.txt`
- 报告：`windows11_report.html`
- 截图：`windows11_01-ui-home.png`、`windows11_02-lanadb-before.png`、`windows11_03-lanadb-on.png`、`windows11_04-lanadb-off.png`、`windows11_05-player-ws.png`、`windows11_06-player-tap.png`、`windows11_07-player-webrtc.png`、`windows11_08-ui-tasks.png`、`windows11_09-ui-api.png`、`windows11_10-player-ws-after-adb-restart.png`、`windows11_11-restored.png`
