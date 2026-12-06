# Mac mini 测试记录（2026-12-06）

## 范围

对照 `main` `37cb458`（12-05 09:14 上次 Mac mini 测试提交）之后的变动：

| 提交 | 提交时间 | 内容 |
| --- | --- | --- |
| `24c93d3` | 12-05 10:06 | test(s12)：v2026.12.4 正式版复测记录，仅文档 |

- 期间没有功能性改动，`VERSION` 仍为 `v2026.12.4`，最新版本记录 `docs/versions/v2026.12.4-feature` 任务全部 `- [x]`，`releases/latest` 仍指向 `v2026.12.4`。本轮定位为**正式版打包路径回归**，并补测昨日未覆盖的自动化 `observe`/`act` 路径。
- 发布侧：本次装正式版 `v2026.12.4`（复用 Release 资产并重新核验摘要）。
- 测试机：本机即 Mac mini（macOS 26.7.1，arm64，hostname `ipv6.mini.5slive.com`），本地 Aqua 会话；Chrome headless + CDP（端口 9222）。
- 设备：`emulator-5554`（Android 14 / sdk 34，本机 AVD `Pixel_7a`）、`10.0.0.30:5555` Redmi（Android 12 / sdk 31，网络 ADB）。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.12.4-macos-arm64-gui.dmg`（Release `v2026.12.4`） | 21,159,007 | `cb7780fa26323aa2fc5f77bdf635e4f6a03065578e87fb08116aee356aad2e6d`（与 Release digest 一致） |

- `/Applications/Farm.app`：Bundle `2026.12.4`，`Contents/MacOS/farm-gui` sha256 `07a93d9d…39e91`、`Contents/MacOS/farm` sha256 `a1817bd7…56242`，与 12-05 安装的同一资产一致。
- 服务端口 1989（GUI 拉起 `farm --no-gui --listen 127.0.0.1:1989`），重启后 pid 44068 / 44412。
- 工作区未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue` 不在发布包内，本轮未改动、未暂存、未提交。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch`/`git pull --ff-only`：本地 `main` 与 `origin/main` 同为 `24c93d3`，无需更新；核对 12-05 09:14 之后只有 1 个测试文档提交，无功能变动 | 通过 |
| 2 | 从 Release 下载 arm64 GUI DMG，sha256 与 Release digest 一致；`osascript quit` 退出旧进程后 `hdiutil attach -mountpoint /tmp/farm-test-2026-12-06/mnt` 校验含 `Farm.app`（Bundle `2026.12.4`），替换 `/Applications/Farm.app`，detach 正常 | 通过 |
| 3 | 启动桌面端：`/api/version/health` → `v2026.12.4`；`/api/version/status` → `state=idle`；桌面端端口 1989（`desktop-endpoint.json`）；日志 `[webrtc] WebRTC 视频通道已启用（H.264 直通，ICE-Lite，无 STUN/TURN，媒体 UDP 50000-50099）` | 通过 |
| 4 | 设备发现：`/api/devices` 两台 `device`（Redmi `10.0.0.30:5555`、`emulator-5554`）；`/api/automation/devices` 输出两台在线 | 通过 |
| 5 | `GET /api/adb/lan` → `{"enabled":false,"port":5555}`；`PUT {"enabled":true}` → `true`，日志 `[LanADB] 局域网 ADB 转换已设为 true` | 通过 |
| 6 | 参数校验：`PUT {}`、`PUT {"enabled":"yes"}`、`PUT {"enabled":true,"x":1}`、`PUT [1,2]` 均 400 `enabled 必须为布尔值` | 通过 |
| 7 | 持久化：`PUT true` 后退出并重启桌面端（pid 44412），`GET /api/adb/lan` 仍为 `true`，`system_configs` 表 `lan_adb` 为 `{"enabled":true}`；收尾 `PUT false` 后落库 `{"enabled":false}` | 通过 |
| 8 | UI 开关：设置 → 通用设置 → 设备与电源可见「局域网 ADB 转换 / USB 设备接入后自动执行 adb tcpip 5555」；CDP 点击两次，`[role=switch]` 的 `data-state` 依次 `unchecked→checked→unchecked`，每次 `GET /api/adb/lan` 同步变化（截图 02/03） | 通过 |
| 9 | 浏览器设备列表、任务记录、API、AI 集成页渲染正常（截图 01/07/08/09）；`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`、`/api/automation/devices`、`/api/version/status` 均 200，`/api/webrtc/poc` 仍 404（PoC 默认关闭） | 通过 |
| 10 | **WS 投屏**：点开模拟器浮动小窗，日志 `[ws] 客户端连接 / server 就绪 codec=h264 920x2048`；打开秒表计时后间隔 3 s 两张截图在画面区差异 3,094 像素（bbox 176,122-306,179）说明帧在流动（截图 04/05） | 通过 |
| 11 | **WebRTC 出画**：`POST /api/webrtc/offer`（920×2048 h264）+ 浏览器 answer → `connected`，约 10 s 后 `framesDecoded=61`、`bytesReceived=288,258`、`video.readyState=4`、canvas 非黑 100%，服务端 `[webrtc] 开始推流`、桥接结束 `发送=1073 丢弃=428`（截图 06） | 通过 |
| 12 | **固定媒体端口**：`lsof -nP -iUDP -a -p 44412` 共 27 个 UDP socket，其中 23 个落在 `50000-50099`，段外只有 mDNS `5353` 与两个非媒体 socket（61060/64093） | 通过 |
| 13 | **自动化接口**：`GET /api/automation/observe?serial=emulator-5554` → 200 返回 1080×2400 页面元素；`POST /api/automation/act?serial=…&title=…` 正文 `check Stopwatch` → 200 命中（`tree:uiautomator`）；缺 `title` 时 400 `missing_title`，符合接口约定 | 通过 |
| 14 | `POST /api/adb/restart` → 200（3.07 s），随后 12 次 8 s 轮询（96 s）两台设备全程 `device`；adb 主机密钥指纹不变（日志 sha256 前缀 `56d556f6`） | 通过 |
| 15 | 原生窗口（窗口 id 595 单窗截图）：设备列表两张卡片、遥测、底部操作栏正常（截图 10） | 通过 |
| 16 | 补充单测：`go test -count=1 ./internal/lanadb/ ./internal/device/ ./internal/devicertc/` 三个包 `ok`（2.1 s / 16.5 s / 2.8 s）；`go vet` 无输出 | 通过 |
| 17 | 收尾：`DELETE /api/webrtc/session?id=…` → 204；关闭 headless Chrome；「局域网 ADB 转换」保持默认关闭；桌面端 `v2026.12.4` 继续运行（pid 44068/44412，端口 1989） | 通过 |

## 结论

- `v2026.12.4` 正式版在 Mac mini arm64 上替换安装、启动、接口、设备发现、WS 投屏、WebRTC 出画、任务/API 页、自动化 observe/act、ADB 重启全部通过；12-05 之后没有功能改动，本轮未发现新缺陷。
- 局域网 ADB 开关的接口、参数校验、持久化（重启后仍为 `true`）与 UI 双向切换全部成立；固定媒体端口回归通过（23/23 媒体 socket 在 `50000-50099`）。

## 观察项与未完成

- **重启后网络设备再次掉线**：桌面端 `quit` + 重新 `open` 后，`10.0.0.30:5555` 变 `offline`，日志报 `adb connect 未成功 … No route to host`，而 `nc -vz 10.0.0.30 5555` 可连通。按避坑指南执行 `adb kill-server && adb start-server` 即恢复；判定为本机 adb server 状态问题，非 Farm 缺陷，已把「普通重启也会触发」并入避坑指南该条。
- **持续动画界面会让 observe 失败**：模拟器秒表运行期间 `uiautomator dump` 报 `ERROR: could not get idle state.`，`observe` 与 `check` 返回 502 `fetch ui xml: invalid UI XML`；停止秒表后立即 200。已写入避坑指南。
- **静态画面无法证明 WS 在出帧**：锁屏/静态页面 3 s 前后截图像素差异为 0，不能作为「没出帧」的结论，需先制造动画再比对；已写入避坑指南。
- 未覆盖：USB 设备插入 → `tcpip 5555` → 拔插重转 → 失败 30 s 冷却 的完整链路（本机无 USB 通道设备，由 S5 真机实测与 `go test ./internal/device/` 覆盖）、多并发观看端端口容量、应用内更新、S5 Docker 实例、Windows 解码路径；`links.rs`、`FloatingPlayer.vue` 未提交改动不在包内。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`（接口与轮询过程 + 当日桌面端日志）
- 报告：`macmini_report.html`
- 截图：`macmini_01-ui-home.png`、`macmini_02-settings-lanadb-on.png`、`macmini_03-settings-lanadb-off.png`、`macmini_04-ui-float-emulator.png`、`macmini_05-ui-float-emulator.png`、`macmini_06-webrtc-emulator.png`、`macmini_07-ui-tasks.png`、`macmini_08-ui-api.png`、`macmini_09-ui-ai.png`、`macmini_10-native-app.png`
