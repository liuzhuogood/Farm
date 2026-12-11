# Mac mini 测试记录（2026-12-11）

## 范围

`main` `4d2931b`（`git fetch`/`git pull --ff-only` 后与 `origin/main` 一致，工作区干净）。上一轮 Mac mini 测试为 2026-12-10（`9c3bc78`），此后只有一个提交：

| 提交 | 时间 | 内容 |
| --- | --- | --- |
| `4d2931b` | 12-11 00:15 | test(windows11)：`v2026.12.4` 同包复测通过，测试文档 16 图 + 报告 + 日志 + 避坑指南 3 条 |

- 结论：自上一轮 Mac mini 测试以来**没有任何运行时改动**，`VERSION` 仍为 `v2026.12.9`（`docs/versions/v2026.12.9-feature/tasks.md` 仅剩 2 项「发布」未完成），`releases/latest` 仍为 `v2026.12.4`（digest 未变）。本轮按工作流做 `v2026.12.4` 正式包同包替换安装回归 + 当前 `main` 构建产物的最低系统校验。
- 测试机：本机即 Mac mini（macOS 26.7.1 / `25G309`，arm64，Apple M4），本地 Aqua 会话；UI 用 headless Chrome `158.0.8127.108` + CDP（9222）真实 `Input.dispatchMouseEvent`；原生窗口用 `swift` 调 `CGWindowListCopyWindowInfo` 取窗口号后 `screencapture -x -o -l`。
- 设备：`emulator-5554`（Android 14 / sdk 34，AVD `Pixel_7a`）全程在线；Redmi `10.0.0.30:5555` 全程 `unauthorized`（测试环境项，见观察项）。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.12.4-macos-arm64-gui.dmg`（Release `v2026.12.4`，2026-12-04T16:05:01Z） | 21,159,007 | `cb7780fa26323aa2fc5f77bdf635e4f6a03065578e87fb08116aee356aad2e6d`（= Release digest） |

- `/Applications/Farm.app`：Bundle `2026.12.4`；`farm` `a1817bd7…f56242`、`farm-gui` `07a93d9d…539e91`，与 DMG 内逐字节一致；`codesign --verify --deep --strict` 通过（rc=0）。
- 启动 pid 98249（`farm-gui`）/ 98257（`farm`），服务端口 1989，`desktop-endpoint.json` 与 `desktop-ready-98249.json` 正常生成。
- 当前 `main` 构建产物：`/tmp/mm-1211/farm-arm64-main`，`minos 11.0`，sha256 `c24a03e5…653eb99`。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` + `git pull --ff-only`，核对分支、改动保护与上轮以来的提交 | 通过：`HEAD`=`origin/main`=`4d2931b`，工作区干净，无拉取；唯一新提交只改测试文档与避坑指南，无运行时改动 |
| 2 | 从 Releases 下载 arm64 GUI DMG，`shasum -a 256` 比对 Release digest；`hdiutil attach -nobrowse -readonly -mountpoint` 确认挂载点内 `Farm.app`（Bundle `2026.12.4`） | 通过：`cb7780fa…2e6d` 一致，大小为 21,159,007 |
| 3 | 替换 `/Applications/Farm.app`：退出旧进程 → `rm -rf` → `cp -R` → `xattr -dr com.apple.quarantine` → `hdiutil detach` | 通过：残留进程 0；两个二进制摘要与 DMG 内一致；`codesign` rc=0；detach 正常 |
| 4 | 启动桌面端：`caffeinate -u -t 3` + `open -a`，4 s 内起服务 | 通过：`farm-gui` 98249 / `farm` 98257 常驻，1989 LISTEN，`desktop-endpoint.json` 生成 |
| 5 | 版本与更新：`/api/version/health`、`/api/version/status`、`/api/version/check` | 通过：`v2026.12.4`；`state=idle`；`current=latest=v2026.12.4`、`has_update=false`、`channel=stable`、`update_method=app` |
| 6 | 令牌鉴权：`/api/desktop/health`、`/api/desktop/config` 无令牌 / 带令牌（`desktop-ready-98249.json` 的 64 位 token） | 通过：无令牌 `401`、带令牌 `200`（`{"status":"ready"}`、`{"port":1989,"effective":1989,"env_port":0,"is_overridden":false}`） |
| 7 | 免令牌路由核对：`/api/devices`、`/api/adb/lan`、`/api/automation/devices` | 通过：均 `200`，与代码中本机直连免令牌一致 |
| 8 | 路由矩阵：10 条 | 通过：`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`、`/api/automation/devices`、`/api/dependencies` 均 `200`；`/api/webrtc/poc` `404`（PoC 默认关闭） |
| 9 | 视觉回归（1440×900）：设备列表、任务记录、API、AI 集成、通用设置、依赖、关于 | 通过：7 页标题与正文断言成立，`scrollWidth === innerWidth === 1440`（截图 01/07/08/09/10/11/12） |
| 10 | 局域网 ADB 转换：`#lan-adb`（`role=switch`）CDP 真实点击两次 | 通过：`data-state` `unchecked → checked → unchecked`，`GET /api/adb/lan` 同步 `enabled:true → false`（截图 02/03/04） |
| 11 | 局域网 ADB 非法入参 4 例：`{}`、`"true"`、`{"enabled":true,"extra":1}`、`[true]` | 通过：全部 `400 enabled 必须为布尔值` |
| 12 | 局域网 ADB 持久化：`PUT true` → 读库 → `PUT false` | 通过：`system_configs.lan_adb` 由 `{"enabled":true}` → `{"enabled":false}`，与接口一致 |
| 13 | **WS 投屏**：CDP 点击设备卡片打开浮动小窗，等 canvas 稳定 | 通过：canvas 像素 `920×2048`、CSS `360×801`，连续两次采样一致（截图 05） |
| 14 | **WS 出帧**：设备侧启动秒表，3 s 两帧像素差异 | 通过：`changed=3780/1884160`，bbox `(469,327)-(556,474)`（秒表数字刷新）；秒表运行中 `uiautomator dump` 报 `could not get idle state`，符合避坑指南已知现象（截图 06） |
| 15 | **镜像点击下传**：页面 (576,834) → 设备 (108,2320)「Alarms」 | 通过：设备切到闹钟列表，浮窗同步显示 `Mon-Fri 8:30 / Sun Sat 9:00`（截图 14） |
| 16 | **WebRTC**：页面内 `POST /api/webrtc/offer` → `setRemoteDescription` → `createAnswer` → `POST /api/webrtc/answer` → 轮询 `getStats` | 通过：offer `h264 920×2048`、answer `200`、`connected`；前 4 次采样仅 `pairBytes` 747，第 36.1 s `framesDecoded=11`、`bytesReceived=79,324`、`pairBytes=83,152` |
| 17 | **WebRTC 画面取证**：把远端流挂到页面 `video` | 通过：`readyState=4`、`920×2048`、未暂停，截图 13 显示设备秒表界面 |
| 18 | **固定媒体端口**：会话存活期 `lsof -nP -iUDP -a -p 98257` | 通过：26 个 UDP socket，22 个落在 `50000-50099`；段外仅 mDNS `5353`、`52607`、`57527` |
| 19 | **WebRTC 收尾**：`DELETE /api/webrtc/session?id=` | 通过：`204` |
| 20 | **自动化 observe**：`GET /api/automation/observe?serial=emulator-5554` | 通过：`1080x2400`、Deskclock 闹钟列表、20 个元素（含两个 `switch`） |
| 21 | **自动化 act**：`check Mon-Fri`、`tap @916,564`（8:30 开关）、再 `tap` 恢复 | 通过：`check` 命中 1/1（`tree:uiautomator`，`task_bed7ff31…`）；`tap` 1/1（`task_3c9f56d0…`）后设备开关 `checked=false → true`，恢复后回到 `false` |
| 22 | 自动化负例：未知 serial、缺 `title`、`keyevent 224` | 通过：未知 serial `404 device_unavailable`；缺 `title` `400 missing_title: "title query parameter is required"`；`keyevent 224` 失败并提示按键名非法（避坑指南已记录） |
| 23 | 任务收口接口：空 body、`POST /api/automation/tasks` + `…/{id}/finish?serial=…` | 通过：空 body `400 invalid_request: EOF`（同时把该任务收口为失败，与避坑指南一致）；正例 `POST tasks` `201` → `finish` `200`，`state=done`、`summary` 写入 |
| 24 | **ADB 重启**：`POST /api/adb/restart`，12 次 ×8 s 轮询 | 通过：`200 {"ok":true}`；`emulator-5554` 全程 `device`；`10.0.0.30:5555` 保持 `unauthorized`（观察项） |
| 25 | ADB 重启后 WS 复测：重开浮窗，秒表计时中 3 s 两帧差异 | 通过：`changed=18922/1884160`，bbox `(464,327)-(811,474)`，帧在流动（截图 15） |
| 26 | 原生窗口：窗口 id 886，`screencapture -x -o -l 886` | 通过：1280×820 单窗截图，设备卡片、底部操作栏、侧栏渲染正常（截图 16） |
| 27 | 构建工具：`node --test scripts/go-macos11.test.mjs` | 通过：6 tests / 6 pass / 0 fail |
| 28 | 最低系统校验：`node scripts/verification/macos-min-system.mjs` 对正式包与当前 `main` 产物 | 正式包 `farm` `minos=12.0` **断言失败**（已知 #4，未修好）；当前 `main` 用 `GOOS=darwin GOARCH=arm64 node scripts/go-build.mjs` 构建（3 s）得 `minos=11.0`，校验 `PASS` |
| 29 | 收尾：退出浮窗、设备恢复闹钟页与自动旋转（`user_rotation=0`、`accelerometer_rotation=1`） | 通过：`v2026.12.4` 继续运行（pid 98249/98257），局域网 ADB 为关闭 |

## 观察项与未完成

- **Redmi 无线 ADB 未覆盖**：`10.0.0.30:5555` 全程 `unauthorized`（12-10 同、12-09 为 `Host is down`），属设备侧调试授权状态，不计为 Farm 回归；`/api/adb/restart` 期间该机状态保持不变。
- **已知 #4 仍在正式包内**：`scripts/verification/macos-min-system.mjs` 对 `v2026.12.4` 的 `farm` 断言失败（`minos=12.0` 高于声明的 11.0），与 12-08 S12 记录一致；当前 `main` 构建产物 `minos=11.0` 且不引用 `SecTrustCopyCertificateChain`，说明修复路径有效但尚未进包。arm64 本机运行不受影响。
- **任务记录多一条失败项**：`Macmini回归：任务收口`（`task_98cb0292…`）是本轮第 23 步「空 body」负例触发的失败收口，属预期行为，不是产品缺陷。
- **未重复项**：`6ac6a7d` 小窗旋转适配已于 12-10 用源码构建 `v2026.12.9` 验证通过，本轮无运行时改动，未重建开发版；`a9f6a5c` 手机端适配已于 12-09 用生产 `go build` 产物验证，本轮未重复。
- 未覆盖：USB→局域网 ADB 转换真机路径、多并发观看端端口容量、应用内更新、S5 Docker 实例、Windows / macOS 11 解码路径、OCR 服务（本轮 observe 只用默认文本树）。

## 结论

- `v2026.12.4` 正式包在 Mac mini arm64 上同包替换安装、启动、版本与更新检查、令牌鉴权、路由矩阵、7 页渲染、局域网 ADB 开关与持久化、WS 投屏出帧、镜像点击下传、WebRTC 出画（getStats + 画面 + 固定端口）、自动化 observe/act 与任务收口、ADB 重启与重启后投屏、原生窗口全部通过，**未发现产品侧新缺陷**，无新建 issue。
- 唯一失败项是既有 #4（正式包 `minos=12.0`）在本轮的复现，`main` 构建已 `minos=11.0`；该项需在发布流程中重新出包才能收口。
- 上轮以来无运行时改动，本轮同包结果与 12-10 一致（WS/WebRTC/自动化均无回退）。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-ui-home.png` … `macmini_17-ui-tasks-done.png`（17 张）
