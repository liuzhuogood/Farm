# Mac mini 测试记录（2026-12-09）

## 范围

`main` `8bda1cf`（= `origin/main`，`git fetch` 后无新提交）；自上一轮 Mac mini 测试（`7247ed3`，12-08 09:18）以来只有 1 个提交，仅测试文档，无运行时改动：

| 提交 | 时间 | 内容 |
| --- | --- | --- |
| `8bda1cf` | 12-08 10:08 | test(s12)：v2026.12.4 第 12 次复现 #4，仅 `docs/test/2026-12-08/` 与避坑指南 |

- `VERSION` = `v2026.12.4`，`releases/latest` = `v2026.12.4`（无新包，digest 与 12-08 相同）；`docs/versions/v2026.12.5-fix` 记录高于 `VERSION`，正式发布未开始。
- 工作区未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`（小窗旋转适配）不在发布包内，本轮未改动、未暂存。
- 本轮定位：**同包替换安装回归**（安装 / 启动 / 接口 / UI / WS 投屏 / 镜像点击 / WebRTC / 媒体端口 / 自动化 / ADB 重启 / 原生窗口）。
- 测试机：本机即 Mac mini（macOS 26.7.1，arm64，`Mac16,10`），本地 Aqua 会话；UI 用 headless Chrome 158 + CDP（9222），鼠标为 CDP `Input.dispatchMouseEvent` 真实事件。
- 设备：`emulator-5554`（Android 14 / sdk 34，AVD `Pixel_7a`）全程在线；`10.0.0.30:5555` Redmi 主机不可达（`ping` 丢包、`nc` `Host is down`），未覆盖该机。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.12.4-macos-arm64-gui.dmg`（Release `v2026.12.4`） | 21,159,007 | `cb7780fa26323aa2fc5f77bdf635e4f6a03065578e87fb08116aee356aad2e6d`（= Release digest） |

- `/Applications/Farm.app`：Bundle `2026.12.4`，`farm-gui` `07a93d9d…9e91`、`farm` `a1817bd7…6242`，与 DMG 内一致；`codesign --verify --deep --strict` 通过；`LSMinimumSystemVersion=10.13`（该包不含 12-07 的 minos 11.0 修复）。
- 启动 pid 27855/27857 → 持久化复测重启后 28963/28965；服务端口 1989。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch`：本地 `main` 与 `origin/main` 同为 `8bda1cf`；核对上一轮之后仅 1 个测试文档提交 | 通过 |
| 2 | 从 Releases 下载 arm64 GUI DMG，`shasum -a 256` = Release digest；`hdiutil attach -mountpoint` 确认含 `Farm.app`（Bundle `2026.12.4`），替换 `/Applications/Farm.app`，二进制摘要与 DMG 内一致，detach 正常 | 通过 |
| 3 | 启动桌面端：`/api/version/health` → `v2026.12.4`；`/api/version/status` → `state=idle` | 通过 |
| 4 | 令牌鉴权：`/api/desktop/health`、`/api/desktop/config` 无令牌 401、带令牌 200；`/api/devices`、`/api/adb/lan` 本机直连免令牌（与代码一致，非缺陷） | 通过 |
| 5 | 路由矩阵：`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`、`/api/automation/devices` 均 200；`/api/webrtc/poc` 404 | 通过 |
| 6 | 视觉回归：设备列表、通用设置、任务记录（含今日 2 条任务）、API、AI 集成页渲染正常（截图 01/02/03/07/08/09） | 通过 |
| 7 | 局域网 ADB 转换：`#lan-adb` `role=switch`，CDP 真实点击两次，`data-state` `unchecked→checked→unchecked`，`GET /api/adb/lan` 每次同步；非法入参 4 例均 400 | 通过 |
| 8 | 持久化：`PUT true` → `system_configs.lan_adb={"enabled":true}`；退出并重启桌面端（新 pid 28963/28965）仍为 `true`；收尾 `PUT false` 落库 | 通过 |
| 9 | **WS 投屏**：CDP 点击设备卡片打开浮动小窗，canvas 稳定后 360×801（流 920×2048）；设备秒表计时中 3 s 两帧差异 `changed=20811/1884160`，bbox `(469,327,811,474)` | 通过 |
| 10 | **镜像点击下传**：页面 (576,834) → 设备 (108,2320)「Alarms」标签，设备切到闹钟列表，`observe` 出现 `Alarm Monday to Friday…`（截图 11） | 通过 |
| 11 | **WebRTC 出画（getStats）**：offer `codec=h264 920×2048` → answer 200 → `connected`；`framesDecoded 0→83`、`bytesReceived=471,944`；`DELETE /api/webrtc/session` 204 | 通过 |
| 12 | **WebRTC 出画（画面取证）**：把远端流挂到页面 `video`，约 12 s 后 `framesDecoded=11`、`bytes=82,444`、`readyState=4`、`920×2048`，截图 06 显示秒表画面 | 通过 |
| 13 | **固定媒体端口**：会话存活期 `lsof -nP -iUDP -a -p 27857` 25 个 UDP socket，21 个在 `50000-50099`，段外仅 mDNS `5353`×2 与 2 个非媒体 socket | 通过 |
| 14 | **自动化接口**：`observe` 200（1080×2400，Deskclock 13 元素）；`act` 正文 `check Alarms` → 200（`task_11d4122c…`，命中 1/1，`tree:uiautomator`）；缺 `title` → 400 `missing_title` | 通过 |
| 15 | **ADB 重启**：`POST /api/adb/restart` → `{"ok":true}`（3.05 s），12 次 8 s 轮询（96 s）模拟器全程 `device`；`adbkey.pub` sha256 前缀 `040a877a…` | 通过 |
| 16 | 原生窗口（窗口 id 759，1280×820 单窗截图）：设备卡片、遥测、底部操作栏正常（截图 10） | 通过 |
| 17 | 12-07 构建工具：`node --test scripts/go-macos11.test.mjs` 6/6 通过；`macos-min-system.mjs <含 .app 的目录>` 报 `LSMinimumSystemVersion=10.13 与 11.0 不一致`、包内 `farm` 报 `minos=12.0 高于 11.0`（旧包，预期）；直接传 `.app` 仍报「未找到可校验的 .app 或二进制」（issue #7 复现） | 通过（含已知缺陷） |
| 18 | 收尾：关闭 headless Chrome；「局域网 ADB 转换」为关闭；桌面端 `v2026.12.4` 继续运行（pid 28963/28965，端口 1989） | 通过 |

## 事故与恢复（测试机侧，非产品缺陷）

- 09:06 我在测试机执行 `adb keygen ~/.android/adbkey`，覆盖了模拟器已授权的密钥，导致随后的 `/api/adb/restart` 复测 96 s 全部 `unauthorized`。
- 用 emulator console（`~/.emulator_console_auth_token`）的 `screenrecord screenshot` 取到「Allow USB debugging?」弹窗，再用 `event mouse <x> <y> 0 1` / `0` 勾选 "Always allow from this computer" 并点击 Allow，`adb kill-server && adb start-server` 后恢复 `device`；09:09 重新执行 ADB 重启测试全程在线（见步骤 15）。已回写避坑指南。

## 观察项与未完成

- **WebRTC config 包超时一次**：09:04 首次 offer 时日志 `未在超时内取到 config 包，SDP 使用默认 profile-level-id`、`未取到 SPS`（此前 WS 镜像会话已消费 config 包），SDP 中无 `sprop-parameter-sets`，仍 `framesDecoded 0→83` 正常出画；09:13 复测拿到 `设备 SPS profile=42c02a`。与 12-08 观察一致，未新建 issue。
- **动画期间自动化感知失败**：秒表运行中 `observe`/`act` 报 `fetch ui xml: invalid UI XML`（`automation.error` 记录 elapsed 11.1 s）；停表并 Reset 后恢复 200。属避坑指南既有行为，不计为缺陷。
- 未覆盖：Redmi（`10.0.0.30` 不可达）无线 ADB 用例、USB→局域网 ADB 转换真机路径、多并发观看端端口容量、应用内更新、S5 Docker 实例、Windows / macOS 11 解码路径（S12 由 `docs/test/2026-12-08/s12_steps.md` 覆盖）；`links.rs`、`FloatingPlayer.vue` 未提交改动不在包内，小窗旋转适配未验证。

## 结论

- `v2026.12.4` 正式版在 Mac mini arm64 上同包替换安装、启动、令牌鉴权、接口矩阵、五个页面、WS 投屏、镜像点击下传、WebRTC 出画（getStats + 画面）、固定媒体端口、自动化 observe/act、ADB 重启、原生窗口全部通过；12-08 之后无运行时改动，本轮未发现产品新缺陷，未新建 issue。
- 已知工具缺陷 issue #7（`macos-min-system.mjs` 直接传 `.app` 报未找到）仍复现，已有记录不重复提交。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-ui-home.png`、`macmini_02-settings-lanadb-on.png`、`macmini_03-settings-lanadb-off.png`、`macmini_04-ui-float-open.png`、`macmini_05-ui-float-ws-stopwatch.png`、`macmini_06-webrtc-video.png`、`macmini_07-ui-tasks.png`、`macmini_08-ui-api.png`、`macmini_09-ui-ai.png`、`macmini_10-native-app.png`、`macmini_11-ui-float-tap-alarms.png`、`macmini_12-emulator-adb-auth.png`
