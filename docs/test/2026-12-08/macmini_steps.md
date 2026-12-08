# Mac mini 测试记录（2026-12-08）

## 范围

对照 `main` `dc7843b`（= `origin/main`，`git pull` 后无新增）：

| 提交 | 提交时间 | 内容 |
| --- | --- | --- |
| `dc7843b` | 12-08 00:16 | test(windows11)：v2026.12.4 同包复测，仅文档 |
| `f9d3490` | 12-07 23:50 | docs(test@s12)：修正反例路径，仅文档 |
| `379a71d` | 12-07 10:45 | fix(桌面@macOS11)：Go 构建入口与 minos 11.0 补丁（构建脚本，不在 v2026.12.4 包内） |

- 自上一轮 Mac mini 测试（`4b30d88`，12-07 09:08）以来无运行时功能改动；`VERSION` 仍为 `v2026.12.4`，`releases/latest` 指向 `v2026.12.4`；`docs/versions/v2026.12.5-fix` 记录高于 `VERSION`，正式发布与 S12 复测仍未完成。本轮定位为**同包替换安装回归 + 12-07 构建工具实测**。
- 工作区未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`（小窗旋转适配）不在发布包内，本轮未改动、未暂存、未提交。
- 测试机：本机即 Mac mini（macOS 26.7.1，arm64，`Mac16,10`），本地 Aqua 会话；UI 用 headless Chrome 158 + CDP（9222）。
- 设备：`emulator-5554`（Android 14 / sdk 34，本机 AVD `Pixel_7a`）；`10.0.0.30:5555` Redmi 主机不可达（`ping`/`nc`/`adb connect` 全部超时），本轮未覆盖该机。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.12.4-macos-arm64-gui.dmg`（Release `v2026.12.4`） | 21,159,007 | `cb7780fa26323aa2fc5f77bdf635e4f6a03065578e87fb08116aee356aad2e6d`（与 Release digest 一致） |

- `/Applications/Farm.app`：Bundle `2026.12.4`，`farm-gui` sha256 `07a93d9d…39e91`、`farm` sha256 `a1817bd7…56242`，与 DMG 内一致。
- 服务端口 1989，首次启动 pid 99383/99411；重启后 2623/2625。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch`/`git pull --ff-only`：本地 `main` 与 `origin/main` 同为 `dc7843b`；核对上一轮之后 3 个提交（2 个测试文档 + 12-07 构建脚本修复） | 通过 |
| 2 | 从 Release 下载 arm64 GUI DMG，sha256 与 Release digest 一致；`hdiutil attach -mountpoint` 校验含 `Farm.app`（Bundle `2026.12.4`），替换 `/Applications/Farm.app`，detach 正常 | 通过 |
| 3 | 启动桌面端：`/api/version/health` → `v2026.12.4`；`/api/version/status` → `state=idle`；日志 `[webrtc] … 媒体 UDP 50000-50099` | 通过 |
| 4 | 设备发现：模拟器 `device`；`10.0.0.30:5555` 为 `offline`，`ping` 报 `Host is down`、`nc`/`adb connect` 超时，判定设备侧离线，未用该机继续 | 观察 |
| 5 | 视觉回归：设备列表、通用设置、任务记录、API、AI 集成页渲染正常（截图 01/02/03/07/08/09） | 通过 |
| 6 | `GET /api/adb/lan` → `{"enabled":false,"port":5555}`；UI 开关 CDP 点击两次，`data-state` `unchecked→checked→unchecked`，接口每次同步 | 通过 |
| 7 | 参数校验：`PUT {}`、`{"enabled":"yes"}`、`{"enabled":true,"x":1}`、`[1,2]` 均 400 `enabled 必须为布尔值` | 通过 |
| 8 | 持久化：`PUT true` → `system_configs.lan_adb={"enabled":true}`；退出并重启桌面端（pid 2623/2625）后仍为 `true`；收尾 `PUT false` 落库 | 通过 |
| 9 | 路由矩阵：`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`、`/api/automation/devices`、`/api/version/status` 均 200；`/api/webrtc/poc` 404（PoC 默认关闭） | 通过 |
| 10 | **WS 投屏**：点开模拟器浮动小窗，日志 `[ws] server 就绪 codec=h264 920x2048`；秒表计时后 3 s 两张截图画面区差异 4,268 像素（画面区相对 bbox 71,22-318,768） | 通过 |
| 11 | **镜像点击下传**：页面坐标 (656,884) → 设备 (108,2320)「Alarms」标签，设备切到闹钟列表，`observe` 差异出现 `Alarm Monday to Friday…`（截图 11） | 通过 |
| 12 | **WebRTC 出画**：`POST /api/webrtc/offer`（920×2048 h264，SDP 含 `sprop-parameter-sets`）→ answer 200 → `connected`；`framesDecoded 0→11`（约 10 s）、`bytesReceived=72,453`、`readyState=4`；服务端 `发送=91 丢弃=0`；`DELETE /api/webrtc/session` 204（截图 06） | 通过 |
| 13 | **重复/重开镜像会话**：同一镜像会话再 offer → frames 0→11（约 15 s 首帧）；重开镜像小窗后 offer → frames 139；静态桌面画面 offer → frames 51→559，均正常出画 | 通过 |
| 14 | **固定媒体端口**：会话存活期 `lsof -nP -iUDP -a -p 99411` 共 27 个 UDP socket，24 个落在 `50000-50099`，段外为 mDNS `5353`×2 与 53682 | 通过 |
| 15 | **自动化接口**：`observe` 200（1080×2400，Deskclock，20 元素）；`POST /api/automation/act?serial=…&title=macmini回归` 正文 `check Alarms` → 200 命中（`tree:uiautomator`）；缺 `title` → 400 `missing_title` | 通过 |
| 16 | `POST /api/adb/restart` → `{"ok":true}`（0.585 s），随后 12 次 8 s 轮询（96 s）模拟器全程 `device`；adb 主机密钥指纹 sha256 前缀 `56d556f6…` 与上一轮一致 | 通过 |
| 17 | 原生窗口（窗口 id 693，1280×820 单窗截图）：设备卡片、遥测、底部操作栏正常（截图 10） | 通过 |
| 18 | **12-07 构建工具**：`node --test scripts/go-macos11.test.mjs` 6/6 通过；`node scripts/go-build.mjs -o farm-arm64 .` 产出 `minos=11.0`，`macos-min-system.mjs` PASS（无 `SecTrustCopyCertificateChain`） | 通过 |
| 19 | **校验脚本入参**：传包含 `.app` 的目录 → 按预期报 `v2026.12.4` 包 `LSMinimumSystemVersion=10.13 与构建目标 11.0 不一致`（该包尚未含 12-07 修复）；直接传 `.app` → 报「未找到可校验的 .app 或二进制」，已登记 issue #7 | 不通过（工具缺陷） |
| 20 | 收尾：关闭 headless Chrome；「局域网 ADB 转换」还原为关闭；桌面端 `v2026.12.4` 继续运行（pid 2623/2625，端口 1989） | 通过 |

## 结论

- `v2026.12.4` 正式版在 Mac mini arm64 上同包替换安装、启动、接口、设备发现、UI 页面、镜像点击下传、WS 投屏、WebRTC 出画、固定媒体端口、自动化 observe/act、ADB 重启全部通过；12-07 之后无运行时功能改动，本轮未发现产品新缺陷。
- 12-07 的 macOS 11 构建修复在本机 arm64 上有效：新构建入口产出 `minos=11.0` 且校验 PASS；`v2026.12.4` 包仍为旧构建（`LSMinimumSystemVersion=10.13`、minos 12.0），待 `v2026.12.5` 正式发布后用正式 DMG 复测。
- 校验脚本一处入参缺陷：`macos-min-system.mjs` 直接传 `.app` 报「未找到可校验的 .app 或二进制」（分支顺序导致 `.app` 走目录递归），已按流程登记 issue #7。

## 观察项与未完成

- **Redmi 不可达**：`10.0.0.30` 主机 `Host is down`，无线 ADB 与设备侧页面测试本轮无法执行；模拟器覆盖了投屏/WebRTC/自动化主路径。
- **一次 WebRTC 会话零出帧**：09:09:57 在镜像小窗空闲约 1 分钟后首次 offer，日志 `未在超时内取到 config 包`、`等待首个关键帧，暂丢弃 delta`，`发送=0 丢弃=273`，观看端全程 `framesDecoded=0`；随后的 5 次 offer（含同一镜像会话、重开镜像、静态桌面画面）均正常出画，未复现，暂记为观察项，未新建 issue。
- 未覆盖：USB 设备插入 → `tcpip 5555` → 拔插重转、多并发观看端端口容量、应用内更新、S5 Docker 实例、Windows 解码路径、macOS 11 实机（S12 由 `docs/test/2026-12-07/s12_steps.md` 覆盖）；`links.rs`、`FloatingPlayer.vue` 未提交改动不在包内。
- 本轮新增避坑一条：CDP 里浮动小窗 canvas 尺寸要等打开动画结束（约 1 s 内为 193×429，稳定后 360×801），用旧尺寸换算点击坐标会点到卡片预览。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-ui-home.png`、`macmini_02-settings-lanadb-on.png`、`macmini_03-settings-lanadb-off.png`、`macmini_04-ui-float-emulator.png`、`macmini_05-ui-float-emulator-ws.png`、`macmini_06-webrtc-emulator.png`、`macmini_07-ui-tasks.png`、`macmini_08-ui-api.png`、`macmini_09-ui-ai.png`、`macmini_10-native-app.png`、`macmini_11-ui-float-tap.png`
