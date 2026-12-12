# Mac mini 测试记录（2026-12-12）

## 范围

`main` `122f591`（`git fetch`/`git pull --ff-only` 后与 `origin/main` 一致，工作区干净）。上一轮 Mac mini 测试为 2026-12-11（`b14d412`），此后 `main` 上只有测试文档提交：

| 提交 | 时间 | 内容 |
| --- | --- | --- |
| `4d2931b` | 12-11 00:15 | test(windows11)：`v2026.12.4` 同包复测通过，补 3 条避坑 |
| `b14d412` | 12-11 09:11 | test(macmini)：`v2026.12.4` 同包回归通过 |
| `122f591` | 12-11 10:11 | test(s12)：`v2026.12.4` 第 13 次复现 #4 |

- 结论：自上一轮 Mac mini 测试以来**没有任何运行时改动**；`VERSION` 仍为 `v2026.12.9`（`docs/versions/v2026.12.9-feature/tasks.md` 仅剩 2 项「发布」未完成），`releases/latest` 仍为 `v2026.12.4`（digest 未变）。本轮按工作流做 `v2026.12.4` 正式包同包替换安装回归 + 当前 `main` 构建产物的最低系统校验。
- 测试机：本机即 Mac mini（macOS 26.7.1 / `25G309`，arm64，Apple M4），本地 Aqua 会话；UI 用 headless Chrome `158.0.8127.108` + CDP（9222）真实 `Input.dispatchMouseEvent`；原生窗口用 `swift` 调 `CGWindowListCopyWindowInfo` 取窗口号后 `screencapture -x -o -l`。
- 设备：`emulator-5554`（Android 14 / sdk 34，AVD `Pixel_7a`，1080×2400）本轮重启后全程在线；Redmi `10.0.0.30:5555` 本轮转为 **已授权 `device`**（近三轮一直是 `unauthorized`），额外补了它的镜像出帧校验。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.12.4-macos-arm64-gui.dmg`（Release `v2026.12.4`，2026-12-04T16:05:01Z） | 21,159,007 | `cb7780fa26323aa2fc5f77bdf635e4f6a03065578e87fb08116aee356aad2e6d`（= Release digest） |

- `/Applications/Farm.app`：Bundle `2026.12.4`；`farm` `a1817bd7…f56242`、`farm-gui` `07a93d9d…539e91`，与 DMG 内逐字节一致；`codesign --verify --deep --strict` 通过（rc=0）。
- 启动 pid 7560（`farm-gui`）/ 7568（`farm`），服务端口 1989，`desktop-endpoint.json` 与 `desktop-ready-7560.json` 正常生成，2 s 内起服务。
- 当前 `main` 构建产物：`./farm`（`GOOS=darwin GOARCH=arm64 node scripts/go-build.mjs`），`minos 11.0`。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` + `git pull --ff-only`，核对分支、改动保护与上轮以来的提交 | 通过：`HEAD`=`origin/main`=`122f591`，工作区干净，无拉取；三个新提交全是测试文档与避坑条目，无运行时改动 |
| 2 | 从 Releases 下载 arm64 GUI DMG，`shasum -a 256` 比对 Release digest；`hdiutil attach -nobrowse -readonly -mountpoint` 确认挂载点内 `Farm.app`（Bundle `2026.12.4`） | 通过：`cb7780fa…2e6d` 一致，大小为 21,159,007，挂载点 `/private/tmp/mm-1212/mnt` |
| 3 | 替换 `/Applications/Farm.app`：退出旧进程 → `rm -rf` → `cp -R` → `xattr -dr com.apple.quarantine` → `hdiutil detach` | 通过：残留进程 0；两个二进制摘要与 DMG 内一致；`codesign` rc=0；detach rc=0 |
| 4 | 启动桌面端：`caffeinate -u -t 3` + `open -a` | 通过：`farm-gui` 7560 / `farm` 7568 常驻，1989 LISTEN，`desktop-endpoint.json` 生成（2 s） |
| 5 | 版本与更新：`/api/version/health`、`/api/version/status`、`/api/version/check` | 通过：`v2026.12.4`；`state=idle`；`current=latest=v2026.12.4`、`has_update=false`、`channel=stable`、`update_method=app` |
| 6 | 令牌鉴权：`/api/desktop/health`、`/api/desktop/config` 无令牌 / 带令牌（`desktop-ready-7560.json` 的 64 位 token） | 通过：无令牌 `401`、带令牌 `200`（`{"status":"ready"}`、`{"port":1989,"effective":1989,"env_port":0,"is_overridden":false}`） |
| 7 | 免令牌路由核对：`/api/devices`、`/api/adb/lan`、`/api/automation/devices` | 通过：均 `200`，与代码中本机直连免令牌一致 |
| 8 | 路由矩阵：10 条 | 通过：`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`、`/api/automation/devices`、`/api/dependencies` 均 `200`；`/api/webrtc/poc` `404`（PoC 默认关闭） |
| 9 | 视觉回归（1440×900）：设备列表、任务记录、API、AI 集成、通用设置、依赖、关于 | 通过：7 页标题与正文断言成立，`scrollWidth === innerWidth === 1440`（截图 01/07/08/09/10/11/12） |
| 10 | 局域网 ADB 转换：`#lan-adb`（`role=switch`）CDP 真实点击两次 | 通过：`data-state` `unchecked → checked → unchecked`，`GET /api/adb/lan` 同步 `enabled:true → false`（截图 02/03/04） |
| 11 | 局域网 ADB 非法入参 4 例：`{}`、`"true"`、`{"enabled":true,"extra":1}`、`[true]` | 通过：全部 `400 enabled 必须为布尔值` |
| 12 | 局域网 ADB 持久化：`PUT true` → 读库 → `PUT false` | 通过：`system_configs.lan_adb` 由 `{"enabled":true}` → `{"enabled":false}`，与接口一致 |
| 13 | **WS 投屏**：CDP 点击设备卡片打开浮动小窗，轮询 canvas `getBoundingClientRect()` 两次不变后取值 | 通过：canvas 像素 `920×2048`、CSS `360×801`（后续会话窗口为 `347×772`），画面正常（截图 05） |
| 14 | **WS 出帧**：设备侧秒表计时中，3 s 两帧像素差异 | 通过：`changed=21672/1884160`，bbox `(180,177)-(818,1179)`（秒表数字刷新）；计时中 `uiautomator dump` 报 `could not get idle state`，符合避坑指南已知现象（截图 06） |
| 15 | **镜像点击下传**：按 `canvas` 归一化坐标点设备 (107,2300)「Alarms」 | 通过：设备切到闹钟列表，浮窗同步显示 `Mon-Fri 8:30 / Sun Sat 9:00`；`pointer_location` 叠加层读数 `X:537 Y:1362 Prs:1.0` 复核注入坐标正确（截图 14） |
| 16 | **WebRTC**：页面内 `POST /api/webrtc/offer` → `setRemoteDescription` → `createAnswer` → `POST /api/webrtc/answer` → 轮询 `getStats` | 通过：offer `h264 920×2048`、answer `200 {"ok":true}`、`ice=connected`；15 s `framesDecoded=76 / 326,049 B`，20 s `framesDecoded=221 / 828,146 B`，codec `video/H264` |
| 17 | **WebRTC 画面取证**：把远端流挂到页面 `video` | 通过：`readyState=4`、`920×2048`、未暂停、`currentTime=7.6`，截图 13 显示设备秒表界面 |
| 18 | **固定媒体端口**：会话存活期 `lsof -nP -iUDP -a -p 7568` | 通过：28 个 UDP socket，24 个落在 `50000-50099`；段外仅 mDNS `5353`、`50432`、`55030` |
| 19 | **WebRTC 收尾**：`DELETE /api/webrtc/session?id=` | 通过：`204`，删除后该进程 UDP socket 归 0（媒体端口已释放） |
| 20 | **自动化 observe**：`GET /api/automation/observe?serial=emulator-5554` | 通过：`1080x2400`、Deskclock 闹钟列表、20 个元素（含两个 `switch`） |
| 21 | **自动化 act**：`check Mon-Fri`、`tap @916,564`（8:30 开关）、再 `tap` 恢复 | 通过：`check` 命中 1/1（`tree:uiautomator`，`task_1c1012b7…`）；`tap` 1/1（`task_314199a7…`）后设备 `checked=true`，恢复后全页 `checked=true` 计数 0 |
| 22 | 自动化负例：未知 serial、缺 `title`、`keyevent 224` | 通过：未知 serial `404 device_unavailable`；缺 `title` `400 missing_title: "title query parameter is required"`；`keyevent 224` `400 invalid_params: "invalid keyevent name \"224\""` |
| 23 | 任务收口接口：空 body、`POST /api/automation/tasks` + `…/{id}/finish?serial=…` | 通过：空 body `400 invalid_params: "request must contain an operation"`；正例 `POST tasks` `201`（`task_b0b11713…`）→ `finish` `200`，`state=done`、`summary` 写入（`GET` 复核一致） |
| 24 | **ADB 重启**：`POST /api/adb/restart`，12 次 ×8 s 轮询 | 通过：`200 {"ok":true}`（3.06 s）；`emulator-5554` 与 `10.0.0.30:5555` 全程 `device` |
| 25 | ADB 重启后 WS 复测：重开浮窗，秒表计时中 3 s 两帧差异 | 通过：`changed=21846/1884160`，帧在流动（截图 15） |
| 26 | 原生窗口：窗口 id 952，`screencapture -x -o -l 952` | 通过：1280×820 单窗截图，两张设备卡片（Redmi 已锁屏 / 模拟器 Deskclock）、底部操作栏、侧栏渲染正常（截图 16） |
| 27 | **Redmi 镜像**（本轮设备转已授权，补测）：点击 Redmi 卡片开浮窗并取帧 | 通过：canvas `976×2176`，非黑像素占比 99.4%，画面为 MIUI 桌面（截图 17）；设备锁屏，未做点击下传 |
| 28 | 构建工具：`node --test scripts/go-macos11.test.mjs` | 通过：6 tests / 6 pass / 0 fail |
| 29 | 最低系统校验：`node scripts/verification/macos-min-system.mjs` 对正式包与当前 `main` 产物 | 正式包 `farm` `minos=12.0` **断言失败**（已知 #4，未修好）；`farm-gui` `minos=11.0` PASS；当前 `main` 构建 `farm` `minos=11.0` PASS |
| 30 | 收尾：停秒表、停动画后回闹钟页；核对设备与配置 | 通过：`accelerometer_rotation=1`、`user_rotation=0`；局域网 ADB 为关闭；`v2026.12.4` 继续运行（pid 7560/7568） |

## 观察项与未完成

- **模拟器启动后输入全失效（环境项，已修复）**：本轮开始时 `adb shell input tap` 与投屏点击都不生效，`dumpsys window` 里 `mCurrentFocus=null`、`dumpsys activity` 无 resumed activity，秒表停在旧读数；`adb -s emulator-5554 emu kill` 后按原参数重启模拟器即恢复（输入、镜像点击全部正常）。该 AVD 在健康状态下 `mCurrentFocus` 同样是 `null`，不能用它判断输入是否生效。
- **已知 #4 仍在正式包内（第 14 次复现）**：`scripts/verification/macos-min-system.mjs` 对 `v2026.12.4` 的 `farm` 断言失败（`minos=12.0` 高于声明的 11.0），`farm-gui` 为 `11.0`；当前 `main` 用 `node scripts/go-build.mjs` 构建得 `minos=11.0` 且校验 PASS。arm64 本机运行不受影响，需重新出包收口。
- **新增观察：包内 `LSMinimumSystemVersion=10.13`** 与构建声明的最低系统 11.0 不一致（`plutil -extract` 读取）。`macos-min-system.mjs` 的 `.app` 分支不可达（传 `.app` 目录会走 `findApps` 找嵌套 `.app`，报「未找到可校验的 .app 或二进制」），本轮改为直接校验包内两个二进制；该 plist 不一致因此未被脚本覆盖到，是否随 #4 一并修正待确认。
- **Redmi 转为已授权**：`10.0.0.30:5555` 本轮全程 `device`（12-09 为 `Host is down`、12-10/12-11 为 `unauthorized`），ADB 重启后仍在线，镜像可出帧；设备处于锁屏，未做点击下传与真机 ADB 命令注入。
- **JS 端控件帧**已确认会随点击下发（`WebSocket.send` 抓到两条 32 字节 `INJECT_TOUCH_EVENT`，action `0`/`1`），本轮点击落点用 `pointer_location` 叠加层复核为设备 (537,1362)，与目标按钮一致。
- 未覆盖：USB→局域网 ADB 转换真机路径（本轮无 USB 设备）、多并发观看端端口容量、应用内更新、S5 Docker 实例、Windows / macOS 11 解码路径、OCR 服务。

## 结论

- `v2026.12.4` 正式包在 Mac mini arm64 上同包替换安装、启动、版本与更新检查、令牌鉴权、路由矩阵、7 页渲染、局域网 ADB 开关与持久化、WS 投屏出帧、镜像点击下传、WebRTC 出画（getStats + 画面 + 固定端口 + 会话释放）、自动化 observe/act 与任务收口、ADB 重启与重启后投屏、原生窗口全部通过，**未发现产品侧新缺陷**，无新建 issue。
- 唯一失败项是既有 #4（正式包 `farm` `minos=12.0`）在本轮的复现；另发现包内 `LSMinimumSystemVersion=10.13` 与 11.0 声明不一致，需在发布流程重新出包时一并确认。
- 上轮以来无运行时改动，本轮结果与 12-11 一致（WS/WebRTC/自动化均无回退）。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-ui-home.png` … `macmini_17-redmi-mirror.png`（17 张）
