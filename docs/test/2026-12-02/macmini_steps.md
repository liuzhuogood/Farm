# Mac mini 测试记录（2026-12-02）

## 范围

对照 `main` `e126ce9`（12-02 01:10），11-30 09:13 上次 Mac mini 测试之后只有 `e126ce9` 一个 Windows 11 测试记录提交（`docs/test`、`docs/environments`、避坑指南），**无代码功能变更**；最新 Release（含 prerelease）仍是 `v2026.11.25-beta.1`（2026-11-24），资产 sha256 与 11-27~11-30 记录完全一致，不包含 `1f6aab8` 的 SDP profile 归一化修复。

- 因此本次做打包路径全流程回归：替换安装、启动、接口、设备发现、WS 投屏、`latest-frame`、UI 列表/镜像点击/任务记录/API 页、自动化 tap+check、WebRTC 出画。
- 测试机：本机即 Mac mini `10.0.0.11`（macOS 26.7.1，arm64），本地图形会话；Chrome `158.0.8127.88`。
- 设备：`10.0.0.30:5555` Redmi（Android 12 / sdk 31，`M2004J7AC`，WS `448x1024`，SPS profile `64000a`）、`emulator-5554`（Android 14 / sdk 34，`460x1024`，前台 Deskclock）。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.11.25-beta.1-macos-arm64-gui.dmg`（Release `v2026.11.25-beta.1`） | 21,132,033 | `a6a6871f2d9a29946afc88bf153fded37ad251cd32a8eb0272b9ed1e429c371a`，与 Release 及 11-27~11-30 记录一致 |

- 替换目标 `/Applications/Farm.app`：Bundle `2026.11.25-beta.1`，`Contents/MacOS/farm-gui` SHA-256 `7939de29…b63ac7`（与 11-29/11-30 装包一致），内嵌 `Contents/MacOS/farm` 27,026,992 B。
- 服务端口 1989（`/api/desktop/config` → `{"port":1989,"effective":1989,"is_overridden":false}`），令牌取 `desktop-ready-50449.json`（`pid` 50457）。
- 工作区另有未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，不在任何已发布包内，本次未改动、未覆盖。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` 核对：`main` 与 `origin/main` 一致（`e126ce9`）；11-30 09:13 之后仅一次测试记录提交，最新 Release 仍为 beta.1 | 通过 |
| 2 | 下载 DMG 核对摘要（与 Release 及历史记录一致），退出旧版后 `hdiutil attach -mountpoint /tmp/mnt-farm-test` 替换 `/Applications/Farm.app` | 通过 |
| 3 | 启动桌面端：`/api/version/health` → `v2026.11.25-beta.1`；`/api/desktop/config` → 端口 1989 未覆盖 | 通过 |
| 4 | `/api/webrtc/poc` → `404`，PoC 调试页默认关闭 | 通过 |
| 5 | `/api/devices`：Redmi `10.0.0.30:5555`（wifi）与 `emulator-5554`（usb）均 `device` | 通过 |
| 6 | WS 投屏 `/ws?serial=emulator-5554`：`meta codec=h264 460x1024 audio=aac`，6 s 内 270 二进制帧 + 心跳；`/ws?serial=10.0.0.30:5555`：`448x1024`，271 帧 + 心跳 | 通过 |
| 7 | `/api/devices/<serial>/latest-frame` → 两机均 `200 image/png`（104 KB / 3.52 MB，1080x2400） | 通过 |
| 8 | `POST /api/automation/act`（`emulator-5554`）：`adb monkey` + 2×`tap` + 2×`check` + `sleep`，8/8 行完成，`check Alarms`、`check Timers` 均命中（`tree:uiautomator`） | 通过 |
| 9 | `/api/automation/observe?serial=10.0.0.30:5555` → `app: Settings`、1080x2400、条目「我的设备 MIUI 13.0.8」 | 通过 |
| 10 | Chrome 打开本机服务界面：设备卡片遥测与底部操作栏渲染正常，`document.title=Farm - 设备列表` | 通过 |
| 11 | 点开 Redmi 卡片 → 小窗 + 详情镜像面板出画；在镜像画面用 CDP `mouseMoved`+按下抬起点击设备坐标 `(540,867)` | 通过（设备切到 SubSettings「我的设备」，observe 读出 MIUI 13.0.8 / 设备名称 不愧的Redmi 10X） |
| 12 | 任务记录页：本次「计时钟触控回归 google·自动化·8 步 12/02 09:04:06 17 秒 已完成」与历史任务状态、耗时渲染正常 | 通过 |
| 13 | API 页面：服务地址、`/fram.skill`、`/api-docs.html`、`/api/openapi.json` 与常用调用渲染正常 | 通过 |
| 14 | **打包路径 WebRTC**（1989）：`POST /api/webrtc/offer`（Redmi）→ `profile-level-id=64000a`（旧代码未归一化）；Chrome 协商 `ice/conn=connected`、`readyState=4`、`976x2176`、`framesDecoded` 21→61、丢包 0、canvas 取帧非黑 99.5% | 通过（`#5` 未在 macOS Chrome 复现，见观察项） |
| 15 | 收尾：`DELETE /api/webrtc/session` → `204`（服务端 `发送=109 丢弃=0`），退出 Chrome 调试实例，保留 beta.1 桌面端运行；Redmi `screen_off_timeout` 还原 60000、`svc power stayon false` | 通过 |

## 结论

- `v2026.11.25-beta.1` 在 Mac mini arm64 上替换安装、启动、设备发现（两机在线）、WS H.264 投屏、`latest-frame`、UI 镜像点击下传、自动化 tap+check、任务记录与 API 页面全部通过。
- 包内 WebRTC 通道在 macOS Chrome 158 上仍能协商出画（`976x2176`、解码 21→61 帧、丢包 0、非黑 99.5%）；包内服务仍直写设备 profile `64000a`，与 11-29/11-30 结论一致。
- `#5`（Edge answer 被拒）在 macOS Chrome 上**未复现**，继续在 Windows 11 + Edge 跟踪，不在本次 Mac 结论内扩大。
- 本次无代码变更，因此产品结论与 11-29/11-30 一致；beta 验收仍差 `v2026.11.25-beta.2` 的打包路径复测。

## 观察项与未完成

- **AVD 未预装 Calculator**：`Pixel_7a`（Android 14）里只有 Deskclock/Chrome，`com.google.android.calculator` 不存在，`monkey` 报 `No activities found`；本次触控回归改用 Deskclock 底部标签（`tap` + `check Alarms/Timers`），等价覆盖点击下传与文字校验，不据此判定计算器链路异常。
- **显示器休眠会让 `screencapture` 全黑**：Mac mini 长时间无操作后整屏截图是全黑；`caffeinate -u -t 3` 唤醒后再截，或 `screencapture -l <windowid>` 只截 Farm 窗口（窗口 id 用 Swift `CGWindowListCopyWindowInfo` 取）。已按此取证，原生窗口截图正常。
- **设备休眠会让投屏“假黑屏”**：Redmi `screen_off_timeout` 为 60 s，中途息屏后镜像/点击都落在锁屏上；测试前临时置 `600000` + `svc power stayon true`，收尾已还原（与 11-30 记录一致）。
- **小窗显示应用图标占位**：设备卡片/小窗在详情镜像活动时显示应用图标 splash，详情面板内是实时画面，与 11-27~11-30 表现一致，未判定为缺陷。
- 静态画面时周期性 `RESET_VIDEO`（09:08:29/33/39/43），与 11-28/11-29/11-30 记录一致，未判定为缺陷。
- 未覆盖：应用内更新、beta 服务实例 8081 的通道隔离与切换（该实例仍未提供）、Windows Media Foundation 解码路径、长稳与多设备群控；`links.rs`、`FloatingPlayer.vue` 的未提交改动不在包内，未验证。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-native-app.png`（Farm 原生窗口设备列表）、`macmini_02-ui-home.png`（浏览器设备列表）、`macmini_03-ui-mirror.png`（镜像面板出画）、`macmini_04-ui-mirror-tap.png`（镜像点击后进入「我的设备」）、`macmini_05-ui-tasks.png`（任务记录页）、`macmini_06-ui-api.png`（API 页面）、`macmini_07-webrtc-package-redmi.png`（打包路径 WebRTC 出画）
