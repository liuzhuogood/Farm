# Mac mini 测试记录（2026-12-05）

## 范围

对照 `main` `a351a3a`（12-04 09:30 上次 Mac mini 测试提交）之后的变动：

| 提交 | 提交时间 | 内容 |
| --- | --- | --- |
| `f5c00f6` | 12-04 10:08 | test(s12) 记录，仅文档 |
| `2ea62e4` | 12-04 17:57 | **feat(ADB@局域网)**：新增「局域网 ADB 转换」开关（设置 → 通用设置 → 设备与电源，`GET/PUT /api/adb/lan`），USB 在线设备每轮 `adb devices` 刷新执行一次 `adb tcpip 5555`；WebRTC 媒体 UDP 端口固定 `50000-50099`；新增 `scripts/deploy/docker-compose.yml` |
| `7ae500c` / `f7f6c9d` / `7baa9fc` | 12-04 23:20 ~ 12-05 00:29 | 版本号同步、发布登记、Windows 11 测试记录，仅文档 |

- 功能性变动只有 `2ea62e4`，本轮重点实测打包路径上的「局域网 ADB 转换」开关与固定媒体端口，其余做回归。
- 发布侧：本次装正式版 `v2026.12.4`（`releases/latest` 已指向它）。
- 测试机：本机即 Mac mini（macOS 26.7.1，arm64，Apple M4，hostname `ipv6.mini.5slive.com`），本地 Aqua 会话；Chrome 158.0.8127.91 headless + CDP。
- 设备：`emulator-5554`（Android 14 / sdk 34，本机 AVD `Pixel_7a`，非 USB 通道）、`10.0.0.30:5555` Redmi（Android 12 / sdk 31，网络 ADB）。**本机没有 USB 通道的 Android 设备**，因此 `adb tcpip 5555` 的实际转换由 S5 真机（`tasks.md` 已登记）覆盖，本轮只验证开关与「无 USB 设备时不做任何转换」的打包路径行为。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.12.4-macos-arm64-gui.dmg`（Release `v2026.12.4`） | 21,159,007 | `cb7780fa26323aa2fc5f77bdf635e4f6a03065578e87fb08116aee356aad2e6d`（与 Release digest 一致） |

- `/Applications/Farm.app`：Bundle `2026.12.4`，`Contents/MacOS/farm-gui` sha256 `07a93d9d…39e91`（27,094,016 B）、`Contents/MacOS/farm` sha256 `a1817bd7…56242`。
- 服务端口 1989（GUI 拉起 `farm --no-gui --listen 127.0.0.1:1989`，`desktop-ready-98378.json`，服务 pid 98572）。
- 工作区另有未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，不在发布包内，本轮未改动、未覆盖。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch`/`git pull --ff-only`：本地 `main` 与 `origin/main` 同为 `7baa9fc`，无需更新；核对 12-04 09:30 之后 5 个提交，功能变动仅 `2ea62e4` | 通过 |
| 2 | 从 Release 下载 arm64 GUI DMG，sha256 与 Release digest `cb7780fa…a2e6d` 一致；`osascript quit` 退出旧版 v2026.11.25 后 `hdiutil attach -mountpoint /tmp/farm-test-2026-12-05/mnt` 校验内含 `Farm.app`（Bundle `2026.12.4`），替换 `/Applications/Farm.app`，detach 正常 | 通过 |
| 3 | 启动桌面端：`/api/version/health` → `v2026.12.4`；`/api/desktop/*` 端口 1989；日志新增 `[webrtc] WebRTC 视频通道已启用（H.264 直通，ICE-Lite，无 STUN/TURN，媒体 UDP 50000-50099）` | 通过 |
| 4 | **新接口**：`GET /api/adb/lan` → `{"enabled":false,"port":5555}`（默认关闭）；`PUT {"enabled":true}` → `true`，日志 `[LanADB] 局域网 ADB 转换已设为 true`；`PUT {"enabled":false}` → `false` 并记录日志 | 通过 |
| 5 | **参数校验**：`PUT {}` → 400 `enabled 必须为布尔值`；`PUT {"enabled":"yes"}` → 400；`PUT {"enabled":true,"x":1}`（未知字段）→ 400 | 通过 |
| 6 | **持久化**：`PUT true` 后退出并重启桌面端，`GET /api/adb/lan` 仍为 `true`，`system_configs` 表 `lan_adb` 行同步写入；收尾还原为 `false` 后同样落库 `{"enabled":false}` | 通过 |
| 7 | **无 USB 设备时的转换行为**：开启开关并观察 15 s，日志中 `已转换为局域网 ADB` / `转换失败` / `已在监听` 计数均为 0（模拟器 `adb devices -l` 无 `usb:` 字段、Redmi 为网络 ADB，均不进入转换），两台设备保持 `device` | 通过 |
| 8 | **UI 开关**：设置 → 通用设置 → 设备与电源可见「局域网 ADB 转换 / USB 设备接入后自动执行 adb tcpip 5555」，重启后开关状态与接口一致（ON）；CDP 点击 ON→OFF→ON→OFF，每次 `data-state` 与 `GET /api/adb/lan` 同步变化，服务端逐条记录 `已设为 true/false` | 通过 |
| 9 | **固定媒体端口**：`POST /api/webrtc/offer` + 浏览器 answer 建立会话后，`lsof -nP -iUDP -a -p 98572` 的 18 个 ICE 媒体 socket 全部落在 `50000-50099`（50005/50012/50039…50098），段外只有 mDNS `5353` 与两个非媒体 UDP socket | 通过 |
| 10 | **WebRTC 出画（打包路径）**：`connected / readyState=4 / 920×2048 / framesDecoded 0→11→25（另一轮 65）/ bytesReceived 204,687 / canvas 非黑 100%`，服务端 `[webrtc] 开始推流`、桥接结束 `发送=171 丢弃=0` | 通过 |
| 11 | **WS 投屏回归**：设备列表点开模拟器浮动小窗，`[ws] 客户端连接 / server 就绪 codec=h264 920x2048`、`[VisionFrames] 首帧上传`；间隔 3 s 两张截图像素不同（画面在动） | 通过 |
| 12 | 原生窗口（窗口 id 截图）两张设备卡片、遥测、底部操作栏正常；浏览器设备列表、任务记录页、API 页渲染正常 | 通过 |
| 13 | 接口探测：`/`、`/tasks`、`/api`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`、`/api/automation/devices` 均 200；`/api/webrtc/poc` 仍 404（PoC 默认关闭，符合预期） | 通过 |
| 14 | `POST /api/adb/restart` → 200（0.58 s），两台设备重启后仍 `device`，12 次 8 s 轮询全程在线，adb 主机密钥指纹不变 | 通过 |
| 15 | 补充单测：`go test ./internal/lanadb/ ./internal/device/ ./internal/devicertc/` → 三个包 `ok` | 通过 |
| 16 | 收尾：`DELETE /api/webrtc/session` → 204；关闭 headless Chrome；「局域网 ADB 转换」还原为关闭（默认值）；桌面端 `v2026.12.4` 继续运行（pid 98570/98572，端口 1989） | 通过 |

## 结论

- `v2026.12.4` 正式版在 Mac mini arm64 上替换安装、启动、接口、设备发现、WS 投屏、WebRTC 出画、任务记录、API 页全部通过，`2ea62e4` 的两项能力在打包路径上都成立。
- 「局域网 ADB 转换」开关的接口、参数校验、持久化、UI 双向切换与日志记录全部符合设计；本机无 USB 设备时不做任何 `adb tcpip` 动作（"失败冷却重试" 分支因此未在本轮触发，由 `go test ./internal/device/` 与 S5 真机实测覆盖）。
- WebRTC 媒体 UDP 端口确实被限制在 `50000-50099`：18 个 ICE socket 全部在段内，说明按段放行入站 UDP 的部署约定可用。

## 观察项与未完成

- **WebRTC 首帧需要等待**：`answer` 成功后前 16~20 s `framesDecoded=0`、`video.readyState=0`，期间服务端每 4 s 一次 `[rtc] 已请求关键帧（RESET_VIDEO）`（首轮 8 次），随后 `framesDecoded 11→25`、非黑 100%。与 #6（无镜像会话零 RTP）不是同一现象：本轮全程有模拟器镜像小窗，只是首帧延迟偏长；判读时不要以「刚连接 10 s 零帧」作为不出画的结论。
- **替换安装/重启 ADB 后网络设备出现 `No route to host`**：`POST /api/adb/restart` 之后 Redmi 的自动重连连续报 `adb connect 未成功 … No route to host`（`nc -vz 10.0.0.30 5555` 可连通）。按避坑指南执行 `adb kill-server && adb start-server` 后立即恢复 `connected to 10.0.0.30:5555`，随后再调 `POST /api/adb/restart` 12 次轮询 96 s 两台均保持 `device`。判定为本机 adb server 状态问题，不是 Farm 缺陷；已把「桌面端重启 ADB 也会进入该状态」写进避坑指南。
- **模拟器不是 USB 通道**：`adb devices -l` 里 `emulator-5554` 没有 `usb:` 字段，`internal/device` 的 `adbUSB` 判定为 false，所以它永远不会被转换，这也是本轮第 7 步「0 次转换」的原因。
- 未覆盖：USB 设备插入 → `tcpip 5555` → 拔插重转 → 失败冷却 30 s 的完整链路（本机无 USB 设备）、多路并发观看端各占一个端口的容量验证、应用内更新、S5 Docker 实例、Windows 解码路径；`links.rs`、`FloatingPlayer.vue` 未提交改动不在包内。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-native-app.png`（原生窗口设备列表）、`macmini_02-settings-lanadb-on.png`（开关 ON，重启后从持久化恢复）、`macmini_03-settings-lanadb-off.png`（UI 点击后 OFF）、`macmini_04-ui-home.png`（浏览器设备列表）、`macmini_05-ui-float-emulator.png`（模拟器浮动小窗）、`macmini_06-webrtc-emulator.png`（WebRTC 出画 920×2048，绿框为观看端 video）、`macmini_07-ui-tasks.png`（任务记录页）、`macmini_08-ui-api.png`（API 页）
