# Mac mini 测试记录（2026-12-10）

## 范围

`main` `bedddc2`（`git pull --ff-only` 后与 `origin/main` 一致，工作区干净）。上一轮 Mac mini 测试为 2026-12-09（`ff5b640`），此后提交：

| 提交 | 时间 | 内容 |
| --- | --- | --- |
| `542218f` | 12-09 10:09 | test(s12)：v2026.12.4 第 13 次复现 #4，仅测试文档 |
| `6ac6a7d` | 12-09 21:43 | **fix(player)**：小窗按画面面积适配旋转，横屏不再压成一条（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`） |
| `a9f6a5c` | 12-09 21:58 | **feat(mobile)**：手机端适配 v2026.12.9，`VERSION` 升至 `v2026.12.9` |
| `c01b374` | 12-09 22:00 | docs(mobile)：补充生产构建验证截图 |
| `bedddc2` | 12-10 00:14 | test(windows11)：同包替换复测，仅测试文档 |

- `VERSION` = `v2026.12.9`；`docs/versions/v2026.12.9-feature/tasks.md` 仅剩 2 项「发布」未完成（打标签触发 CI、正式包真机复测），`releases/latest` 仍为 `v2026.12.4`（2026-12-04T16:05Z，digest 未变）。
- 说明：`6ac6a7d`、`a9f6a5c` 都是 **未发布内容**，`v2026.12.4` 包内嵌的前端 `dist` 与桌面壳不含这两处改动。本轮因此分两段执行：①`v2026.12.4` 正式包同包替换安装回归；②用 `scripts/start-desktop.mjs` 构建当前 `main` 的桌面开发版（`v2026.12.9`），验证 `6ac6a7d` 的小窗旋转适配。测试结束后恢复 `/Applications/Farm.app`（`v2026.12.4`）运行。
- 测试机：本机即 Mac mini（macOS 26.7.1，arm64，Apple M4），本地 Aqua 会话；UI 用 headless Chrome `158.0.8127.108` + CDP（9222），鼠标为 CDP `Input.dispatchMouseEvent` 真实事件；原生窗口用 `swift` 调 `CGWindowListCopyWindowInfo` 取窗口号后 `screencapture -x -o -l` 取图。
- 设备：`emulator-5554`（Android 14 / sdk 34，AVD `Pixel_7a`）全程在线；`10.0.0.30:5555` Redmi 本次 TCP 可达（`ping` 0% 丢包、`nc` 5555 通），但设备侧 `unauthorized`，见「观察项」。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.12.4-macos-arm64-gui.dmg`（Release `v2026.12.4`） | 21,159,007 | `cb7780fa26323aa2fc5f77bdf635e4f6a03065578e87fb08116aee356aad2e6d`（= Release digest） |

- `/Applications/Farm.app`：Bundle `2026.12.4`，`farm` `a1817bd7…6242`、`farm-gui` `07a93d9d…9e91`，与 DMG 内一致；`codesign --verify --deep --strict` 通过。
- 启动 pid 73444/73449（首启）→ 77568/77570（旋转验证后恢复启动），服务端口 1989。
- 开发版构建产物：`desktop/target/release/bundle/macos/Farm.app`，`/api/version/health` = `v2026.12.9`，`cargo` 增量编译 17.19 s，整体 `start-desktop.mjs` 33.0 s。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git pull --ff-only` 核对分支与改动保护 | 通过：`HEAD`=`origin/main`=`bedddc2`，工作区干净，无需拉取；核对上轮以来 5 个提交（2 个为运行时改动，3 个文档） |
| 2 | 从 Releases 下载 arm64 GUI DMG，`shasum -a 256` = Release digest；`hdiutil attach -mountpoint` 确认含 `Farm.app`（Bundle `2026.12.4`） | 通过：`cb7780fa…2e6d` 一致，挂载点内确为 `Farm.app` |
| 3 | 替换 `/Applications/Farm.app`：退出旧进程 → 覆盖 → 摘要比对 → 签名校验 → detach | 通过：两个二进制摘要与 DMG 内一致，`codesign` 通过，detach 正常 |
| 4 | 启动桌面端：`/api/version/health`、`/api/version/status`、`/api/version/check` | 通过：`v2026.12.4`；`state=idle`；`current=latest=v2026.12.4`、`has_update=false`、`channel=stable`、`update_method=app` |
| 5 | 令牌鉴权：`/api/desktop/health`、`/api/desktop/config` 无令牌 / 带令牌 | 通过：无令牌 `401`、带令牌 `200`（`{"status":"ready"}`、`{"port":1989,…}`）；`/api/devices`、`/api/adb/lan`、`/api/automation/*` 本机直连免令牌，与代码一致 |
| 6 | 路由矩阵：10 条路由 | 通过：`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`、`/api-docs.html`、`/fram.skill`、`/api/automation/devices`、`/api/dependencies` 均 `200`，`/api/webrtc/poc` `404` |
| 7 | 视觉回归（1440×900）：设备列表、任务记录、API、AI 集成、通用设置、依赖、关于 | 通过：7 页标题/内容断言成立，`scrollWidth === innerWidth === 1440`（截图 01/07/08/09/14/15） |
| 8 | 局域网 ADB 转换：`#lan-adb` `role=switch`，CDP 真实点击两次 | 通过：`data-state` `unchecked→checked→unchecked`，`GET /api/adb/lan` 同步 `enabled:true→false`；非法入参 4 例（`{}`、字符串、多余字段、数组）均 `400 enabled 必须为布尔值`（截图 02/03） |
| 9 | 局域网 ADB 持久化：`PUT true` → 读库 → `PUT false` | 通过：`system_configs.lan_adb` 由 `{"enabled":true}` → `{"enabled":false}` 与接口一致 |
| 10 | **WS 投屏**：CDP 点击设备卡片打开浮动小窗，等 canvas 尺寸稳定 | 通过：canvas `360×801`（流 `920×2048`），4 个 canvas 尺寸连续两次采样一致（截图 04） |
| 11 | **WS 出帧**：秒表计时中 3 s 两帧像素差异 | 通过：`changed=20315/1884160`，bbox `(467,327)-(811,474)`（截图 05） |
| 12 | **镜像点击下传**：页面 (576,834) → 设备 (108,2320)「Alarms」 | 通过：设备切到闹钟列表，浮窗画面同步显示 `Mon-Fri 8:30 / Sun Sat 9:00`（截图 11） |
| 13 | **WebRTC getStats**：页面内 offer → answer → 轮询 `getStats` | 通过：offer `codec=h264 920×2048` → answer `200` → `connected`；`inbound-rtp` 前 13 次采样 `framesDecoded=0`、`pairBytes` 1.1–1.9 KB，第 39 s 起 `framesDecoded 11`、`bytesReceived=72,551`；`DELETE /api/webrtc/session` `204` |
| 14 | **WebRTC 画面取证**：把远端流挂到页面 `video` | 通过：约 15 s 后 `framesDecoded=11`、`bytes=91,736`、`readyState=4`、`920×2048`，截图 06 显示设备闹钟界面 |
| 15 | **固定媒体端口**：会话存活期 `lsof -nP -iUDP -a -p 73449` | 通过：28 个 UDP socket，24 个落在 `50000-50099`，段外仅 mDNS `5353`×2、`53164` 与 `50172` 会话 socket |
| 16 | **自动化 observe/act**：`observe`、`act` 正文 `check Mon-Fri`、`tap @960,455`、未知 serial、缺 `title` | 通过：`observe` 200（1080×2400，13 元素，Deskclock 闹钟列表）；`check Mon-Fri` 命中 1/1（`tree:uiautomator`，任务 `task_0a297516…`）；`tap` 1/1（`task_8207fc14…`）；未知 serial `404 device_unavailable`；缺 `title` `400 missing_title` |
| 17 | **ADB 重启**：`POST /api/adb/restart` | 通过：`200`（3.09 s），12 次 ×8 s 轮询（96 s）`emulator-5554` 全程 `device`；`10.0.0.30:5555` 保持 `unauthorized`（见观察项） |
| 18 | ADB 重启后 WS 复测：重开镜像页，秒表计时中两帧差异 | 通过：`changed=13127/1884160`，bbox `(464,327)-(815,474)`，帧在流动 |
| 19 | 原生窗口（窗口 id 828，1280×820 单窗截图） | 通过：设备卡片、遥测、底部操作栏渲染正常（截图 10）；首张全白，`caffeinate -u -t 3` 唤醒后重拍正常 |
| 20 | 12-07 构建工具：`node --test scripts/go-macos11.test.mjs` | 通过：6 tests / 6 pass / 0 fail |
| 21 | **小窗旋转适配（`6ac6a7d`，源码构建 v2026.12.9）**：停正式包、`node scripts/start-desktop.mjs` 构建并启动开发版；`cliclick` 点击设备卡片打开原生小窗；`user_rotation` 0→1→0 | 通过：小窗 `365×812` → `812×365` → `365×812`，两次面积均为 296,380（横屏不再压成 361×161 细条），画面比例与 `2048×920` 一致、无拉伸（截图 12/13/16） |
| 22 | 收尾：退出开发版 → 重启 `/Applications/Farm.app` | 通过：`v2026.12.4` 继续运行（pid 77568/77570，端口 1989）；「局域网 ADB 转换」为关闭；设备恢复竖屏（`user_rotation=0`、`accelerometer_rotation=1`） |

## 事故与恢复（测试机侧，非产品缺陷）

- 11 步之后设备进入 `uiautomator dump` 报 `ERROR: could not get idle state.`，Farm `observe`/`act` 随之 `502 fetch ui xml: invalid UI XML`；当时前台是静态闹钟列表，关闭动画（三个 `*_animation_scale=0`）也无效。
- 根因是 DeskClock 秒表在切换标签后仍在后台计时（视图持续刷新）。切到 Stopwatch 停表 + Reset 后仍偶发，再用 `input keyevent 26` ×2（熄屏/亮屏）+ 解锁清掉残留的 `animation-flags/insets_animation` leash，`uiautomator dump` 与 `observe` 恢复 200。
- 已回写避坑指南一条。

## 观察项与未完成

- **Redmi 无线 ADB 未覆盖**：`10.0.0.30` 本轮 TCP 可达（`ping` 0% 丢包、`nc -vz 5555` 通），但 `adb devices` 报 `unauthorized`（12-09 该机为 `Host is down`）。按避坑指南先 `adb kill-server && adb start-server` 后仍 `unauthorized`，需在设备侧确认「允许 USB 调试」授权（本机 `~/.android/adbkey` 12-09 被重生成过），属测试环境项，不计为 Farm 回归；`/api/adb/restart` 期间该机状态保持不变。
- **`v2026.12.9` 其余未发布内容**：`a9f6a5c` 手机端适配已在 2026-12-09 用 Chromium 设备模拟 + 生产 `go build` 产物验证（`docs/test/2026-12-09/mobile/`），本轮未重复；`v2026.12.4` 正式包内不含该改动，正式包真机复测仍待发布后执行（`tasks.md` 2 项未完成）。
- **构建脚本入参**：`scripts/` 下无 `macos-min-system.mjs`（12-09 记录的调用路径不存在），本轮只执行 `go-macos11.test.mjs` 6/6；#7 未再次复现验证。
- 未覆盖：USB→局域网 ADB 转换真机路径、多并发观看端端口容量、应用内更新、S5 Docker 实例、Windows / macOS 11 解码路径、OCR 服务（本轮 `observe` 只用 `formats=ref`）。

## 结论

- `v2026.12.4` 正式版在 Mac mini arm64 上同包替换安装、启动、版本与更新检查、令牌鉴权、路由矩阵、7 个页面渲染、局域网 ADB 开关与持久化、WS 投屏出帧、镜像点击下传、WebRTC 出画（getStats + 画面）、固定媒体端口、自动化 observe/act、ADB 重启与重启后投屏、原生窗口全部通过，未发现产品新缺陷。
- 昨日未验证的小窗旋转适配（`6ac6a7d`）在源码构建 `v2026.12.9` 上验证通过：竖屏 `365×812` 旋转横屏 `812×365`、面积守恒，恢复竖屏后回到 `365×812`，无压扁。
- 未新建 issue：本轮无产品侧失败项；Redmi `unauthorized` 为测试设备授权状态。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-ui-home.png` … `macmini_16-rotation-dev-native-home.png`（16 张）
