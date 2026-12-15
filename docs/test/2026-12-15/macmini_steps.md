# Mac mini 测试记录（2026-12-15）

## 范围

`main` `74ac52d`（`git fetch` 后与 `origin/main` 一致，无新提交；`VERSION` 仍为 `v2026.12.9`）。上一轮已提交的 Mac mini 测试为 2026-12-12（`b66968e`），此后 `main` 上只有测试文档提交：

| 提交 | 时间 | 内容 |
| --- | --- | --- |
| `b9e546a` | 12-14 10:17 | test(s12)：`v2026.12.4` 第 16 次复现 #4，当日构建回归通过并补 WebRTC 出画验证 |
| `74ac52d` | 12-15 00:34 | test(windows11)：`v2026.12.4` 同包复测通过，投屏/WebRTC/自动化无回退 |

- 结论：自上一轮 Mac mini 测试以来**没有任何运行时改动**；`releases/latest` 仍为 `v2026.12.4`（digest 未变）。本轮按工作流做 `v2026.12.4` 正式包替换安装回归 + 当前 `main` 构建产物的最低系统校验。
- 工作区保护：本地在研改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue` 与 `docs/test/2026-12-14/` 下前一日遗留的未跟踪测试文件均未改动、未纳入本轮提交。
- 测试机：本机即 Mac mini（macOS 26.7.1 / `25G309`，arm64，Apple M4）；UI 用 headless Chrome `158.0.8127.108` + CDP（9222）；原生窗口用 `swift` 调 `CGWindowListCopyWindowInfo` 取窗口号后 `screencapture -x -o -l`。
- 设备：`emulator-5554`（Android 14 / sdk 34，1080×2400）全程在线；Redmi `10.0.0.30:5555` 启动后短暂 `offline`，按避坑指南重启 adb server 后恢复并在本轮全程 `device`。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.12.4-macos-arm64-gui.dmg`（Release `v2026.12.4`，2026-12-04T16:05:01Z） | 21,159,007 | `cb7780fa26323aa2fc5f77bdf635e4f6a03065578e87fb08116aee356aad2e6d`（= Release digest） |

- `/Applications/Farm.app`：Bundle `2026.12.4`；`farm` `a1817bd7…f56242`、`farm-gui` `07a93d9d…539e91`，与 DMG 内逐字节一致；`codesign --verify --deep --strict` 通过（rc=0）。
- 启动 pid 49656（`farm-gui`）/ 49683（`farm`），服务端口 1989，`desktop-endpoint.json` 与 `desktop-ready-49656.json` 正常生成，4 s 内起服务。
- 当前 `main` 构建产物：`/tmp/mm-1215/farm-main`（`GOOS=darwin GOARCH=arm64 node scripts/go-build.mjs -o …`），`minos 11.0`。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` 核对分支、改动保护与上轮以来的提交 | 通过：`HEAD`=`origin/main`=`74ac52d`；无远程新提交；运行时改动 0，本地在研改动与 12-14 遗留文件保持原样 |
| 2 | 从 Releases 下载 arm64 GUI DMG，`shasum -a 256` 比对 Release digest；`hdiutil attach -nobrowse -readonly -mountpoint` 确认挂载点内 `Farm.app`（Bundle `2026.12.4`） | 通过：`cb7780fa…2e6d` 一致，21,159,007 字节，挂载点 `/private/tmp/mm-1215/mnt` |
| 3 | 替换 `/Applications/Farm.app`：退出旧进程 → `rm -rf` → `cp -R` → `xattr -dr com.apple.quarantine` → `hdiutil detach` | 通过：残留进程 0；两个二进制摘要与 DMG 内一致；`codesign` rc=0；detach rc=0 |
| 4 | 启动桌面端：`caffeinate -u -t 3` + `open -a` | 通过：`farm-gui` 49656 / `farm` 49683 常驻，1989 LISTEN，`desktop-endpoint.json` 与 ready 文件生成（4 s） |
| 5 | 版本与更新：`/api/version/health`、`/api/version/status`、`/api/version/check` | 通过：`v2026.12.4`；`state=idle`；`current=latest=v2026.12.4`、`has_update=false`、`channel=stable`、`update_method=app` |
| 6 | 令牌鉴权：`/api/desktop/health`、`/api/desktop/config` 无令牌 / 带令牌 | 通过：无令牌 `401`、带令牌 `200`（`{"status":"ready"}`、`{"port":1989,"effective":1989,"env_port":0,"is_overridden":false}`） |
| 7 | 免令牌路由核对：`/api/devices`、`/api/adb/lan`、`/api/automation/devices`、`/api/dependencies` | 通过：均 `200`，与代码中本机直连免令牌一致 |
| 8 | 路由矩阵：10 条 | 通过：`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`、`/api/automation/devices`、`/api/dependencies` 均 `200`；`/api/webrtc/poc` `404`（PoC 默认关闭） |
| 9 | 视觉回归（1440×900）：设备列表、任务记录、API、AI 集成、通用设置、依赖、关于、文件、大屏 | 通过：9 页标题与正文断言成立，`scrollWidth === innerWidth === 1440`（截图 01/07–12/18/19） |
| 10 | 局域网 ADB 转换：`#lan-adb`（`role=switch`）CDP 真实点击两次 | 通过：`data-state` `unchecked → checked → unchecked`，`GET /api/adb/lan` 同步 `enabled:true → false`（截图 02/03/04） |
| 11 | 局域网 ADB 非法入参 4 例：`{}`、`"true"`、`{"enabled":true,"extra":1}`、`[true]` | 通过：全部 `400 enabled 必须为布尔值` |
| 12 | 局域网 ADB 持久化：`PUT true` → 读库 → `PUT false` | 通过：`system_configs.lan_adb` 由 `{"enabled":true}` → `{"enabled":false}`，与接口一致 |
| 13 | Redmi 重连：启动后 `10.0.0.30:5555` 为 `offline` | 通过：`nc -vz 10.0.0.30 5555` 可连但 `adb connect` 报 `No route to host`；按避坑指南 `adb kill-server && adb start-server` 后 connect 成功 |
| 14 | **WS 投屏**：CDP 按 serial 在 DOM 定位 `emulator-5554` 卡片并点击打开浮动小窗，轮询 canvas `getBoundingClientRect()` 两次不变后取值 | 通过：canvas 像素 `920×2048`、CSS `360×801`；画面正常（截图 05） |
| 15 | **WS 出帧**：设备侧秒表计时中，3 s 两帧像素差异（CSS 区域 360×801） | 通过：`changed=3807/288360`，`uiautomator` 复核秒表 00:49.73 → 00:52.80（截图 06） |
| 16 | **镜像点击下传**：按 canvas 归一化坐标点设备 (107,2300)「Alarms」 | 通过：设备从 Stopwatch 切到闹钟列表（Mon-Fri 8:30 / Sun Sat 9:00），浮窗同步显示（截图 14）；`pointer_location` 已开启但 Android 14 只显示 `P:0/1` 工具栏、无 X/Y 读数，以页面切换取证；截图后已还原 `pointer_location=0` |
| 17 | **WebRTC（静态页）**：页面内 `POST /api/webrtc/offer` → `setRemoteDescription` → `createAnswer` → `POST /api/webrtc/answer` → 轮询 `getStats` | 观察项：设备停在静态闹钟页时 offer 200 / answer 200 / `ice=connected`，但 76 s 内服务端持续「等待首个关键帧」（发送=0 丢弃=225），观看端无 `inbound-rtp`；切回秒表动画后重测恢复 |
| 18 | **WebRTC（秒表动画）**：同上流程 | 通过：offer `h264 920×2048`、answer `200 {"ok":true}`；5 s `framesDecoded=103 / 465,949 B`，final `227 / 947,775 B`、codec `video/H264`；日志 09:11:33 开始推流（截图 13） |
| 19 | **WebRTC 画面取证**：把远端流挂到页面 `video` | 通过：`readyState=4`、`920×2048`、未暂停、`currentTime=7.69`，截图 13 显示设备秒表界面 |
| 20 | **固定媒体端口**：会话存活期 `lsof -nP -iUDP -a -p 49683` | 通过：27 个 UDP socket，23 个落在 `50000-50099`；段外仅 mDNS `5353`×2、`58763`、`62006` |
| 21 | **WebRTC 收尾**：`DELETE /api/webrtc/session?id=` | 通过：`204`，删除后该进程 UDP socket 归 0（媒体端口已释放） |
| 22 | **自动化 observe**：`GET /api/automation/observe?serial=emulator-5554` | 通过：`1080×2400`、Deskclock 闹钟列表、20 个元素（纯文本格式） |
| 23 | **自动化 act**：`check Mon-Fri`、`tap @916,564`（8:30 开关）、再 `tap` 恢复 | 通过：`check` 命中 1/1（`tree:uiautomator`，`task_52454e72…`）；`tap` 后设备 `checked="true"` 计数 1，恢复后计数 0（`task_2aabe517…`、`task_12d4dbae…`） |
| 24 | 自动化负例：未知 serial、缺 `title`、`keyevent 224` | 通过：未知 serial `404 device_unavailable`；缺 `title` `400 missing_title: "title query parameter is required"`；`keyevent 224` `400 invalid_params: "invalid keyevent name \"224\""` |
| 25 | 任务收口接口：`POST /api/automation/tasks` + 空 body / 正例 `finish` | 通过：创建 `201`（`task_d25b0ebc…`）；空 body `400 invalid_request: EOF`；正例 `finish 200`，`state=done`、`summary` 写入（`GET` 复核一致） |
| 26 | **ADB 重启**：`POST /api/adb/restart`，12 次 ×5 s 轮询 | 通过：`200 {"ok":true}`（0.58 s）；`10.0.0.30:5555` 与 `emulator-5554` 全程 `device` |
| 27 | ADB 重启后 WS 复测：重开浮窗，秒表计时中 3 s 两帧差异 | 通过：`changed=2862/288360`，帧在流动（截图 15） |
| 28 | 原生窗口：窗口 id 1655，`screencapture -x -o -l 1655` | 通过：1280×820 单窗截图，两张设备卡片、底部操作栏、侧栏渲染正常（截图 16） |
| 29 | **Redmi 镜像**：点击 Redmi 卡片开浮窗并取帧 | 通过：canvas `976×2176` / CSS `350×780`，非黑像素占比 95.8%，画面为 MIUI 桌面并带系统「USB 用于」弹窗（截图 17）；设备锁屏，未做点击下传 |
| 30 | 构建工具：`node --test scripts/go-macos11.test.mjs` | 通过：6 tests / 6 pass / 0 fail |
| 31 | 最低系统校验：`node scripts/verification/macos-min-system.mjs` 对正式包与当前 `main` 产物 | 正式包 `farm` `minos=12.0` **断言失败**（已知 #4，第 17 次复现）；`farm-gui` `minos=11.0` PASS；当前 `main` 构建 `farm` `minos=11.0` PASS |
| 32 | 收尾：停秒表、停动画后回闹钟页；核对设备与配置 | 通过：`pointer_location=0`、`accelerometer_rotation=1`、`user_rotation=0`；局域网 ADB 为关闭；`v2026.12.4` 继续运行（pid 49656/49683） |

## 观察项与未完成

- **WebRTC 在静态画面下等不到关键帧（新增观察）**：设备停在闹钟列表不动时，会话 `connected` 但 76 s 内服务端持续「等待首个关键帧」、`发送=0 丢弃=225`，观看端无 `inbound-rtp`；设备切回秒表动画后同一参数 1 s 内首帧到位、`framesDecoded` 5 s 内到 103。与既有避坑指南「无画面活动/未开镜像小窗会零 RTP」一致，属取帧源无新帧，不判定为 WebRTC 回归。
- **CDP `Emulation.setDeviceMetricsOverride` 按会话生效（新增避坑）**：断开重连后页面回落到 headless 默认视口 756×469，浮窗 canvas 缩成 192×428；每段 CDP 脚本开头都需重新设置 1440×900 并等 canvas 尺寸稳定。
- **已知 #4 仍在正式包内（第 17 次复现）**：`scripts/verification/macos-min-system.mjs` 对 `v2026.12.4` 的 `farm` 断言失败（`minos=12.0` 高于声明的 11.0），`farm-gui` 为 `11.0`；当前 `main` 用 `node scripts/go-build.mjs` 构建得 `minos=11.0` 且校验 PASS。arm64 本机运行不受影响，需重新出包收口。
- **包内 `LSMinimumSystemVersion=10.13`** 与构建声明的最低系统 11.0 仍不一致（`plutil -extract` 读取），与上轮记录一致。
- **Redmi 本轮恢复在线**：启动后短暂 `offline`（`adb connect` 报 `No route to host`），按避坑指南重启本机 adb server 后恢复；镜像截图带系统「USB 用于」弹窗，设备仍为锁屏/未解锁状态，未做点击下传与真机 ADB 命令注入。
- **空 body 收口**返回 `400 invalid_request: EOF`（12-12 记录为 `invalid_params: "request must contain an operation"`），仍为 400。
- 未覆盖：USB→局域网 ADB 转换真机路径（本轮无 USB 设备）、多并发观看端端口容量、应用内更新、S5 Docker 实例、Windows / macOS 11 解码路径、OCR 服务。

## 结论

- `v2026.12.4` 正式包在 Mac mini arm64 上替换安装、启动、版本与更新检查、令牌鉴权、路由矩阵、9 页渲染、局域网 ADB 开关与持久化、WS 投屏出帧、镜像点击下传、WebRTC 出画（getStats + 画面 + 固定端口 + 会话释放）、自动化 observe/act 与任务收口、ADB 重启与重启后投屏、原生窗口、Redmi 镜像全部通过，**未发现产品侧新缺陷**，无新建 issue。
- 唯一失败项是既有 #4（正式包 `farm` `minos=12.0`）在本轮的复现；包内 `LSMinimumSystemVersion=10.13` 与 11.0 声明不一致仍待随重新出包一并确认。
- 上轮以来无运行时改动，本轮结果与 12-12 一致（WS/WebRTC/自动化均无回退）。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-ui-home.png` … `macmini_19-ui-dashboard.png`（19 张）
