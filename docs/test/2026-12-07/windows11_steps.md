# Windows 11 测试记录（2026-12-07）

## 范围

上一轮 Windows 11 测试为 2026-12-05（`main` `f7f6c9d`，证据 `docs/test/2026-12-05/`）。本轮基线 `main` `f5b4be4`（与 `origin/main` 一致），期间提交：

- `37cb458`、`24c93d3`、`aa91051`、`f5b4be4`：macmini 与 S12 的测试记录及避坑指南，无源码、无构建或部署目标改动（`git diff 7baa9fc..HEAD -- . ':!docs'` 为空）。
- 工作区仍有未提交改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`），属其他任务，本轮不动、不纳入判定。

因此本轮是 `v2026.12.4` 同包替换安装复测，重点是打包路径回归与新功能（局域网 ADB 开关、固定 WebRTC 媒体端口）是否回退。

测试包：`v2026.12.4`（`releases/latest`，发布 2026-12-04T16:05Z），`farm-windows-gui-amd64.exe` 44,775,936 字节，SHA-256 `9da03c9e7eac3bb6d1dcaf8eea43448c6de4fe5b9874caf55e0d1a3ac01afa00`（与 Release digest 一致）。

- 测试机：`WIN11TEST`（VMware 虚机，开工时未运行，`vmrun start` 拉起），Windows 11 企业版评估版 LTSC，build 26100。
- 宿主：`s12.lan`（`10.0.0.12`），虚机为 `nat/vmnet8`，guest `192.168.244.130`，开发机经 `ssh -J liuzhuo@10.0.0.12` 访问。
- 浏览器：Edge `158.0.4370.61`（`--remote-debugging-port=9222` + `--app`，SSH 本地转发 19222 + CDP 驱动）。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / MIUI 13.0.8，WiFi ADB `10.0.0.30:5555`。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` 核对分支与改动保护 | 通过：`HEAD`=`origin/main`=`f5b4be4`；两处未提交改动保留 |
| 2 | 启动测试机并确认地址 | 通过：`vmrun list` 显示虚机运行，NAT 地址 `192.168.244.130`（leases 中 `WIN11TEST`），SSH 可达；直接访问 `10.0.0.119` 已不可达 |
| 3 | 开发机从 Releases 下载 `farm-windows-gui-amd64.exe`，`shasum -a 256` 与 Release digest 比对 | 通过：`9da03c9e…afa00` 一致 |
| 4 | scp 至测试机 `C:\Users\test\w11-1207\`，两侧 `Get-FileHash` 复核 | 通过：两侧同为 `9da03c9e…afa00` |
| 5 | 替换安装：停止 Farm（pid 3812/8124 为 12-05 启动的实例）、备份为 `Farm-2026.12.4-prev1207.exe.bak`、覆盖 `桌面\Farm.exe` | 通过：安装后 `version=2026.12.4`，摘要与上传包一致 |
| 6 | 交互会话计划任务 `W11Launch1207` 启动桌面端（`LogonType Interactive`、`-WindowStyle Hidden`） | 通过：`/api/version/health` → `v2026.12.4`，`/api/version/status` `state=idle`，`/api/webrtc/poc` 404，`GET /api/adb/lan` → `{"enabled":false,"port":5555}` |
| 7 | 设备发现 | 通过：`/api/devices` 返回 `10.0.0.30:5555` `state=device`、`auto_reconnect=true`、`active_kind=wifi`；`/api/automation/devices` 文本「设备 "Redmi" · serial "10.0.0.30:5555" · 在线」 |
| 8 | 页面渲染（设备列表 / 任务记录 / API） | 通过：三页正常渲染（截图 02、08、09）；`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`（16,129 B）、`/api/automation/devices`、`/api/version/status`、`/api/adb/lan` 均 200，`/api/webrtc/poc` 404 |
| 9 | 局域网 ADB 开关：设置 → 通用设置 → 设备与电源，CDP 真实鼠标点击两次 | 通过：`#lan-adb role=switch`，`aria-checked` `false→true→false`，每次与 `GET /api/adb/lan` 同步（`{"enabled":true…}` → `{"enabled":false…}`），无 `[role=alert]` 错误（截图 03、04） |
| 10 | 镜像页 WS 出画 | 通过：`/player?serial=…` canvas `976x2176`；在设备侧滚动设置列表后两张画面差异 12,832 像素（阈值 >16 的差异像素，bbox 15,6-292,679），说明帧在流动（截图 05） |
| 11 | 镜像区点击下传（CDP 鼠标，设备坐标 540,2035「显示」） | 通过：`mCurrentFocus` 由 `com.android.settings.MiuiSettings` 变为 `com.android.settings.SubSettings`（截图 06）。坐标以 `uiautomator dump` 的 bounds `[208,2006][294,2064]` 为准 |
| 12 | WebRTC 出画（页面上下文 `RTCPeerConnection`） | 通过：offer 200，`codec=h264`、`976x2176`、`m=video 9 UDP/TLS/RTP/SAVPF 102`、candidate `192.168.244.130:50030`（落在 `50000-50099`）；answer 200 `{"ok":true}`，`connectionState=connected`；`inbound-rtp framesDecoded 19→28`、`bytesReceived` 339 KB→497 KB、探针 `readyState=4`、`currentTime` 4.89→8.90（截图 07） |
| 13 | 自动化 observe | 通过：`GET /api/automation/observe?serial=…&formats=ref,ocr&diff=false&settle_ms=300` → 200，返回「显示」页元素与 `@X,Y` 坐标 |
| 14 | 自动化 act：`keyevent back` → `check 显示` | 通过：`keyevent` 已完成 1/1，焦点回到 `MiuiSettings`；`check 显示` 命中 1/1，`tree:uiautomator` |
| 15 | 自动化参数校验：未知 serial | 通过：404，`device_unavailable: serial "bad" is unknown or offline; read /api/automation/devices` |
| 16 | 侧边栏「重启 ADB 服务」（`POST /api/adb/restart`） | 通过：`{"ok":true}` 200，耗时 3 s；随后 12 次 ×8 s 轮询（96 s）设备全程 `state=device`；adb 主机密钥指纹不变（`sha256=24f2aa39bc92608e`）；scrcpy 会话约 6 s 恢复，`[ws] server 就绪 codec=h264 976x2176` |
| 17 | 收尾还原 | 通过：设备回桌面并锁屏（`mWakefulness=Asleep`、`mScreenState=OFF`），`stay_on_while_plugged_in=0`、`screen_off_timeout=60000` 未被改动；关闭 Edge；桌面端继续运行（pid 1320/10708，端口 1989）（截图 10） |

## 结论

- `v2026.12.4` 正式版在 Windows 11（build 26100）打包路径上：替换安装、交互会话启动、版本/状态接口、设备发现、页面渲染、局域网 ADB 开关、WS 出画、触控下传、WebRTC 出画、自动化 observe/act、ADB 重启后保持授权，全部通过；与 12-05 相比无功能回退。
- 本轮无源码改动，属同包复测；未发现新增缺陷，不新建 issue、不追加评论。

## 观察项与未执行

- **CDP 输入被丢弃（环境问题，非产品缺陷）**：本机 Chromium 的原生遮挡检测（`CalculateNativeWinOcclusion`）把 Edge 窗口判为不可见，`document.visibilityState=hidden`，`Input.dispatchMouseEvent` 完全不投递（页面收不到任何 `mousedown`）；追加 `--disable-features=CalculateNativeWinOcclusion` 后变为 `visible`、事件正常。已写入避坑指南。
- **不要从 SSH 会话直接拉起 Edge**：SSH 登录的 PowerShell 在 session 0，`Start-Process msedge` 起的窗口没有桌面、CDP 虽可用但页面不绘制且进程随会话退出；Edge 必须经 `LogonType Interactive` 计划任务在登录会话启动（本轮 `W11Edge5`）。
- **点击坐标以 uiautomator bounds 为准**：设置列表滚动后同一行 y 变化很大，先 `uiautomator dump` 取 bounds 再换算设备坐标，避免误判「触控下传失效」。
- WS 首张画面与第二张差异为 0（切换瞬间未产生新帧），第三张起差异明显；不据此判定不出帧。
- 未执行：USB 设备插入 → `tcpip 5555` 真机链路（虚机无 USB 直通设备）、应用内更新（guest 内 GitHub 不可达）、beta 通道隔离与 8081 实例、长时间稳定性、多设备群控、设备旋转下的小窗适配（相关改动仍在工作区未提交）。

## 测试机侧产物

- 脚本：`C:\Users\test\w11-1207\` 下 `discover.ps1`、`install.ps1`、`launch.ps1`、`regtask.ps1`、`edge.ps1`、`edge2.ps1`、`edge3.ps1`、`edge4.ps1`、`edge5.ps1`、`run-edge.ps1`、`run-edge4.ps1`、`bringfront.ps1`、`run-front.ps1`、`shot.ps1`、`run-shot.ps1`、`logs.ps1`、`verify.ps1`。
- 备份：`桌面\Farm-2026.12.4-prev1207.exe.bak`（与当前包同摘要，12-05 安装的正式版）。
- 输出：`launch.txt`、`edge.txt`、`edge3.txt`、`edge4.txt`、`edge5.txt`、`front.txt`、`desktop-day.log`、`shot-*.png`。
- 计划任务：`W11Launch1207`、`W11Edge1207`、`W11Edge4`、`W11Edge5`、`W11Front1207`、`W11Shot1207`（均为 `Interactive` + `-WindowStyle Hidden`）。
- 开发机侧：`/tmp/w11-2026-12-07/` 下 `cdp.py`、`ui_home_settings.py`、`ui_settings3.py`、`ui_player_ws2.py`、`ui_tap2.py`、`webrtc.py`。

## 文件

- 步骤：`windows11_steps.md`（当前文件）
- 日志：`windows11_logs.txt`
- 报告：`windows11_report.html`
- 截图：`windows11_01-gui-boot.png`、`windows11_02-ui-home.png`、`windows11_03-settings-lanadb-on.png`、`windows11_04-settings-lanadb-off.png`、`windows11_05-player-ws.png`、`windows11_06-player-tap.png`、`windows11_07-player-webrtc.png`、`windows11_08-ui-tasks.png`、`windows11_09-ui-api.png`、`windows11_10-restored.png`
