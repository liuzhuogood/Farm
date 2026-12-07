# Mac mini 测试记录（2026-12-07）

## 范围

对照 `main` `b411d2e`（= `origin/main`）：

| 提交 | 提交时间 | 内容 |
| --- | --- | --- |
| `f5b4be4` | 12-06 10:05 | test(s12)：v2026.12.4 同包替换安装复测，仅文档 |
| `b411d2e` | 12-07 00:31 | test(windows11)：v2026.12.4 复测 + 避坑补充，仅文档 |

- 自上一轮 Mac mini 测试（`aa91051`，12-06 09:11）以来只有 2 个测试文档提交，无功能改动；`VERSION` 仍为 `v2026.12.4`，`docs/versions/v2026.12.4-feature/tasks.md` 全部 `- [x]`，`releases/latest` 仍指向 `v2026.12.4`。本轮定位为**同包替换安装回归**。
- 工作区未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`（小窗旋转适配，11-27 修改）不在发布包内，本轮未改动、未暂存、未提交。
- 测试机：本机即 Mac mini（macOS 26.7.1，arm64，hostname `ipv6.mini.5slive.com`），本地 Aqua 会话；UI 用 headless Chrome 158 + CDP（9222）。
- 设备：`emulator-5554`（Android 14 / sdk 34，本机 AVD `Pixel_7a`）、`10.0.0.30:5555` Redmi（Android 12 / sdk 31，网络 ADB）。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.12.4-macos-arm64-gui.dmg`（Release `v2026.12.4`） | 21,159,007 | `cb7780fa26323aa2fc5f77bdf635e4f6a03065578e87fb08116aee356aad2e6d`（与 Release digest 一致） |

- `/Applications/Farm.app`：Bundle `2026.12.4`，`Contents/MacOS/farm-gui` sha256 `07a93d9d…39e91`、`Contents/MacOS/farm` sha256 `a1817bd7…56242`，与 DMG 内一致。
- 服务端口 1989（GUI 拉起 `farm --no-gui --listen 127.0.0.1:1989`），首次启动 pid 34441/34444，重启后 35030/35032。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch`/`git pull --ff-only`：本地 `main` 与 `origin/main` 同为 `b411d2e`；核对上一轮之后的 2 个提交均为测试文档 | 通过 |
| 2 | 从 Release 下载 arm64 GUI DMG，sha256 与 Release digest 一致；`hdiutil attach -mountpoint /tmp/farm-test-2026-12-07/mnt` 校验含 `Farm.app`（Bundle `2026.12.4`），替换 `/Applications/Farm.app`，detach 正常 | 通过 |
| 3 | 启动桌面端：`/api/version/health` → `v2026.12.4`；`/api/version/status` → `state=idle`；日志 `[webrtc] WebRTC 视频通道已启用（H.264 直通，ICE-Lite，无 STUN/TURN，媒体 UDP 50000-50099）` | 通过 |
| 4 | 设备发现：首启 `10.0.0.30:5555` 为 `offline`（日志 `No route to host`），按避坑指南 `adb kill-server && adb start-server` 后恢复；`/api/devices` 两台 `device`，`/api/automation/devices` 输出两台在线 | 通过 |
| 5 | `GET /api/adb/lan` → `{"enabled":false,"port":5555}`；UI 开关 CDP 点击两次，`data-state` `unchecked→checked→unchecked`，`GET /api/adb/lan` 每次同步 | 通过 |
| 6 | 参数校验：`PUT {}`、`PUT {"enabled":"yes"}`、`PUT {"enabled":true,"x":1}`、`PUT [1,2]` 均 400 `enabled 必须为布尔值` | 通过 |
| 7 | 持久化：`PUT true` → `system_configs.lan_adb={"enabled":true}`；退出并重启桌面端（pid 35030/35032）后 `GET /api/adb/lan` 仍为 `true`；收尾 `PUT false` 落库 `{"enabled":false}` | 通过 |
| 8 | 视觉回归：设备列表、通用设置、任务记录、API、AI 集成页渲染正常（截图 01/02/03/07/08/09） | 通过 |
| 9 | 路由矩阵：`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`、`/api/automation/devices`、`/api/version/status` 均 200；`/api/webrtc/poc` 404（PoC 默认关闭） | 通过 |
| 10 | **WS 投屏**：点开模拟器浮动小窗，日志 `[ws] server 就绪 codec=h264 920x2048`；秒表计时后 3 s 两张截图画面区差异 3,491 像素（bbox 183,128-319,188） | 通过 |
| 11 | **镜像点击下传**：页面坐标 (680,884) → 设备 (180,2320)「Alarms」标签，设备切到闹钟列表，`observe` 返回 `Alarms` 页（截图 11） | 通过 |
| 12 | **WebRTC 出画**：`POST /api/webrtc/offer`（920×2048 h264）→ 浏览器 answer 200 → `connected`，`framesDecoded=53`、`bytesReceived=276,905`、`readyState=4`、`videoWidth=920`；服务端 `[webrtc] 开始推流`、桥接结束 `发送=103 丢弃=71`；`DELETE /api/webrtc/session` 204（截图 06） | 通过 |
| 13 | **固定媒体端口**：会话存活期 `lsof -nP -iUDP -a -p 34444` 共 25 个 UDP socket，其中 21 个落在 `50000-50099`，段外为 mDNS `5353`×2 与 51903/57517 | 通过 |
| 14 | **自动化接口**：秒表运行中 `observe` 502 `invalid UI XML`（已知踩坑），停表后 200 返回 1080×2400 页面；`POST /api/automation/act?serial=…&title=…` 正文 `check Stopwatch` → 200 命中（`tree:uiautomator`）；缺 `title` 时 400 `missing_title` | 通过 |
| 15 | `POST /api/adb/restart` → `{"ok":true}`（0.6 s），随后 12 次 8 s 轮询（96 s）两台设备全程 `device`；adb 主机密钥指纹不变（`56d556f6`） | 通过 |
| 16 | 原生窗口（窗口 id 658，1280×820 单窗截图）：设备列表两张卡片、遥测、底部操作栏正常（截图 10） | 通过 |
| 17 | 收尾：关闭 headless Chrome；「局域网 ADB 转换」保持关闭；桌面端 `v2026.12.4` 继续运行（pid 35030/35032，端口 1989），两台设备在线 | 通过 |

## 结论

- `v2026.12.4` 正式版在 Mac mini arm64 上同包替换安装、启动、接口、设备发现、UI 页面、镜像点击下传、WS 投屏、WebRTC 出画、固定媒体端口、自动化 observe/act、ADB 重启全部通过；12-06 之后无功能改动，本轮未发现新缺陷，不新建 issue。
- 本轮 3 处与上一轮不同的观察：首启网络设备掉线仍复现（本机 adb server 状态，恢复后正常）；重启桌面端后 Redmi 未掉线（上一轮掉线）；`observe` 在动画界面报 502 仍复现（设备侧 `uiautomator` 无法取到空闲态）。

## 观察项与未完成

- **媒体 UDP 端口只在会话存活期存在**：会话关闭或未发起 offer 时 `lsof -iUDP -p <pid>` 看不到 `50000-50099` socket，需在 offer 之后按会话取证；已写入避坑指南。
- 未覆盖：USB 设备插入 → `tcpip 5555` → 拔插重转 → 失败冷却（本机无 USB 通道设备，由 S5 真机与 `go test ./internal/device/` 覆盖）、多并发观看端端口容量、应用内更新、S5 Docker 实例、Windows 解码路径；`links.rs`、`FloatingPlayer.vue` 未提交改动不在包内。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-ui-home.png`、`macmini_02-settings-lanadb-on.png`、`macmini_03-settings-lanadb-off.png`、`macmini_04-ui-float-emulator.png`、`macmini_05-ui-float-emulator-ws.png`、`macmini_06-webrtc-emulator.png`、`macmini_07-ui-tasks.png`、`macmini_08-ui-api.png`、`macmini_09-ui-ai.png`、`macmini_10-native-app.png`、`macmini_11-ui-float-tap.png`
