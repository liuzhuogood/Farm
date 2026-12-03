# Mac mini 测试记录（2026-12-03）

## 范围

对照 `main` `502002f`（12-02 10:04 上次 Mac mini 测试之后），只有 4 个 test/docs 记录提交（S12、Windows 11、Mac mini 记录与避坑指南），**无代码功能变更**；最新 Release（含 prerelease）仍是 `v2026.11.25-beta.1`（2026-11-24），资产 sha256 与 11-27~12-02 记录一致，不包含 `1f6aab8` 的 SDP profile 归一化修复。

- 因此本次做打包路径全流程回归：替换安装、启动、接口、设备发现、WS 投屏、`latest-frame`、UI 列表/浮动小窗/镜像点击/任务记录/API 页、自动化 tap+check、WebRTC 出画。
- 测试机：本机即 Mac mini `10.0.0.11`（macOS 26.7.1，arm64），本地图形会话；Chrome `158.0.8127.88`（headless + CDP，独立 `--user-data-dir`）。
- 设备：`10.0.0.30:5555` Redmi（Android 12 / sdk 31，`M2004J7AC`，WS 首测 `448x1024`、后为 `976x2176`，SPS profile `64000a`）、`emulator-5554`（Android 14 / sdk 34，`460x1024`，前台 Deskclock）。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.11.25-beta.1-macos-arm64-gui.dmg`（Release `v2026.11.25-beta.1`） | 21,132,033 | `a6a6871f2d9a29946afc88bf153fded37ad251cd32a8eb0272b9ed1e429c371a`，与 Release 及 11-27~12-02 记录一致 |

- 替换目标 `/Applications/Farm.app`：Bundle `2026.11.25-beta.1`，`Contents/MacOS/farm-gui` SHA-256 `7939de29…b63ac7`（与 11-29~12-02 装包一致），内嵌 `Contents/MacOS/farm` 27,026,992 B。
- 服务端口 1989（`/api/desktop/config` → `{"port":1989,"effective":1989,"is_overridden":false}`），令牌取 `desktop-ready-2694.json`（`pid` 2698）。
- 工作区另有未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`（11-27 23:34 起），不在任何已发布包内，本次未改动、未覆盖；只跑了该改动的 `cargo test` 单元测试。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` 核对：`main` 与 `origin/main` 一致（`502002f`）；12-02 10:04 之后仅 4 个 test/docs 提交，最新 Release 仍为 beta.1 | 通过 |
| 2 | 下载 DMG 核对摘要（与 Release 及历史记录一致），退出旧版后 `hdiutil attach -mountpoint /tmp/mnt-farm-test` 替换 `/Applications/Farm.app` | 通过 |
| 3 | 启动桌面端：`/api/version/health` → `v2026.11.25-beta.1`；`/api/desktop/config` → 端口 1989 未覆盖 | 通过 |
| 4 | `/api/webrtc/poc` → `404`，PoC 调试页默认关闭 | 通过 |
| 5 | `/api/devices`：Redmi `10.0.0.30:5555`（wifi）与 `emulator-5554`（usb）均 `device` | 通过 |
| 6 | WS 投屏 `/ws?serial=emulator-5554`：`meta codec=h264 460x1024 audio=aac`，6 s 内 271 二进制帧 + 4 文本帧；`/ws?serial=10.0.0.30:5555`：`448x1024`，248 帧 + 4 文本帧 | 通过 |
| 7 | `/api/devices/<serial>/latest-frame` → 两机均 `200 image/png`（15.6 KB / 3.52 MB，1080x2400） | 通过 |
| 8 | `POST /api/automation/act`（`emulator-5554`）：首次两次因模拟器 `mWakefulness=Asleep` 失败（`check` 报 `fetch ui xml: invalid UI XML`）；`input keyevent 224` 唤醒后 `adb monkey` + 2×`tap` + 2×`check` + `sleep`，8/8 行完成，`check Alarms`、`check Timers` 均命中（`tree:uiautomator`） | 通过（唤醒后） |
| 9 | Chrome 设备列表：两张设备卡片遥测与底部操作栏渲染正常，`document.title=Farm - 设备列表` | 通过 |
| 10 | 点 Redmi 卡片（395,400）→ 内嵌浮动小窗出画（镜像 canvas 448x1024，338×773）；在镜像画面点设备端「USB 用于 → 取消」 | 通过（`observe` 从 Settings 变为 `Home (com.miui.home)`，可见节点 56 个） |
| 11 | 任务记录页：本次「1203b-计时钟触控回归 8 步 12/03 09:04:30 18 秒 已完成」与历史任务渲染正常（含本轮两次失败记录） | 通过 |
| 12 | API 页面：服务地址、`/fram.skill`、`/api-docs.html`、`/api/openapi.json` 与常用调用渲染正常；各入口均 `200` | 通过 |
| 13 | **打包路径 WebRTC**（1989）：`POST /api/webrtc/offer`（Redmi）→ `profile-level-id=64000a`（旧代码未归一化），Chrome 协商 `ice/conn=connected`、`readyState=4`，两次复核分别 `448x1024`（解码 6→30 帧）与 `976x2176`（解码 6→26 帧），丢包 0，canvas 非黑 93.4% / 86.7% | 通过 |
| 14 | 工作区未提交改动（不在包内）：`cargo test --locked links::tests` → 5 个用例全通过（编译 3.92 s） | 通过（仅单测） |
| 15 | 收尾：`DELETE /api/webrtc/session` → `204`（服务端 `发送=51 丢弃=0`）；Redmi `screen_off_timeout` 还原 60000、`svc power stayon false`；模拟器设置未改动；beta.1 桌面端保持运行 | 通过 |

## 结论

- `v2026.11.25-beta.1` 在 Mac mini arm64 上替换安装、启动、设备发现、WS H.264 投屏、`latest-frame`、UI 浮动小窗与镜像点击下传、任务记录、API 页面、自动化 tap+check 全部通过。
- 包内 WebRTC 通道在 macOS Chrome 158 上持续可协商出画（`448x1024` 与 `976x2176` 两种编码尺寸均验证，丢包 0，非黑 86.7%~93.4%）；包内服务仍直写设备 profile `64000a`，与 11-29~12-02 结论一致，`#5` 仍只在 Windows 11 + Edge 上跟踪。
- 本次无代码变更，产品结论与 12-02 一致；beta 验收仍差 `v2026.11.25-beta.2` 的打包路径复测。

## 观察项与未完成

- **设备休眠会让自动化 `check` 报 `fetch ui xml: invalid UI XML`**：模拟器 `mWakefulness=Asleep` 时前后两次任务失败（任务记录页保留为失败），`input keyevent 224` 唤醒后同一脚本 8/8 通过；已把该规则写入 `docs/测试避坑指南.md`。
- **Redmi 弹「USB 用于」权限弹窗**：连接期间 MIUI 重新弹出 USB 用途选择框，用镜像画面点击「取消」关闭并验证点击下传；属设备侧行为，不判定为缺陷。
- **H.264 编码尺寸会随会话变化**：同一台 Redmi 在 09:03~09:07 为 `448x1024`（小窗会话），09:08 起重建为 `976x2176`，WS 与 WebRTC 两条路径都能出画；历史记录里固定的 `448x1024` 不是唯一值，不判定为缺陷。
- **OCR 服务未启动**：`observe` 日志显示 Indra/macOCR/PaddleOCR（8032/8031/8000）均拒绝连接，本次按既有降级行为只用 Accessibility 树（`tree:uiautomator`），不影响本次用例。
- **小窗显示应用图标占位**：设备卡片/小窗在详情镜像活动时显示应用图标 splash，详情面板内是实时画面，与 11-27~12-02 表现一致，未判定为缺陷。
- 未覆盖：应用内更新、beta 服务实例 8081 的通道隔离与切换（该实例仍未提供）、Windows Media Foundation 解码路径、长稳与多设备群控；`links.rs`、`FloatingPlayer.vue` 的未提交改动不在包内，只做了单元测试，打包路径与真实旋转行为未验证。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-native-app.png`（Farm 原生窗口设备列表）、`macmini_02-ui-home.png`（浏览器设备列表）、`macmini_03-ui-float-redmi.png`（点卡片后浮动小窗出画）、`macmini_04-ui-float-tap.png`（镜像点击关闭 USB 弹窗后回到桌面）、`macmini_05-ui-tasks.png`（任务记录页）、`macmini_06-ui-api.png`（API 页面）、`macmini_07-webrtc-package-redmi.png`（打包路径 WebRTC 出画 976x2176）
