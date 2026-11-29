# Mac mini 测试记录（2026-11-29）

## 范围

对照 `main` `15888f2`（11-29 00:25），11-28 09:18 上次 Mac mini 测试之后只有 `49de693`、`15888f2` 两个测试记录提交（`docs/test`、`tasks.md`、避坑指南），**无代码功能变更**；最新 Release 仍是 `v2026.11.25-beta.1`（2026-11-24），不包含 `1f6aab8` 的 SDP profile 归一化修复。

- 因此本次做两条：① `v2026.11.25-beta.1` 打包路径替换安装与功能回归；② 补上昨日遗留的 **High profile 设备** WebRTC 场景（Redmi 本次恢复在线），同时用打包旧代码与 `main` 源码分别验证。
- 测试机：本机即 Mac mini `10.0.0.11`（macOS 26.7.1，arm64），本地图形会话；Chrome `158.0.8127.88`。
- 设备：`10.0.0.30:5555` Redmi（Android 12 / sdk 31，`M2004J7AC`，H.264 `448x1024`，SPS profile `64000a`）、`emulator-5554`（Android 14 / sdk 34，`460x1024`）。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.11.25-beta.1-macos-arm64-gui.dmg`（Release `v2026.11.25-beta.1`） | 21,132,033 | `a6a6871f2d9a29946afc88bf153fded37ad251cd32a8eb0272b9ed1e429c371a`，与 Release 及 11-27/11-28 记录一致 |
| 修复路径 | 本机 `go build -trimpath -ldflags="-s -w"`（go1.26.2 darwin/arm64） | 27,252,306 | `e88e1af0a79a2ec9e0e88b9ebb483e28449d247fb0121969aa07dd35f0c10bc1` |

- 替换目标 `/Applications/Farm.app`：Bundle `2026.11.25-beta.1`，`Contents/MacOS/farm-gui` SHA-256 `7939de29…b63ac7`，内嵌 `Contents/MacOS/farm` 27,026,992 B。
- 修复版部署 `/tmp/farm-fixed/farm`，`--no-gui --listen 127.0.0.1:18080 --data-dir /tmp/farm-fixed/data`，`FARM_WEBRTC_POC=1`、`FARM_ADB=<sdk>/adb`。
- 修复版二进制与 11-28 同名二进制摘要不同，是 Go 1.26 在 git 仓库内默认注入 VCS 信息所致（本次工作区有未提交改动 → `vcs.modified=true`），代码路径一致。
- 工作区另有未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，不在任何已发布包内，本次未改动、未覆盖。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git pull --ff-only`：`main` 与 `origin/main` 一致（`15888f2`）；核对 11-28 09:18 后仅两次测试记录提交，最新 Release 仍为 beta.1 | 通过 |
| 2 | 下载 DMG 核对摘要（与 Release 及历史记录一致），退出旧版后替换 `/Applications/Farm.app` | 通过 |
| 3 | 启动桌面端：`/api/version/health` → `v2026.11.25-beta.1`；`/api/desktop/config` → `{"port":1989,"effective":1989,"is_overridden":false}` | 通过 |
| 4 | `/api/webrtc/poc` → `404`，PoC 调试页默认关闭 | 通过 |
| 5 | `/api/devices`：Redmi `10.0.0.30:5555`（wifi）与 `emulator-5554`（usb）均 `device`；Redmi 由 11-27/11-28 的掉线恢复在线 | 通过 |
| 6 | WS 投屏 `/ws?serial=emulator-5554`：`meta codec=h264 460x1024 audio=aac`，6 s 内 294 二进制帧 + 心跳；`/ws?serial=10.0.0.30:5555`：`448x1024`，306 帧 + 心跳 | 通过 |
| 7 | `/api/devices/<serial>/latest-frame` → 两机均 `200 image/png`（1.39 MB / 3.53 MB，1080x2400） | 通过 |
| 8 | `POST /api/automation/act`（`emulator-5554`）：5×`tap` + `sleep` + `check 56`，7/7 行完成，`check` 命中 `56`（`tree:uiautomator`） | 通过 |
| 9 | `/api/automation/observe?serial=10.0.0.30:5555` → `app: Settings`、1080x2400、USB 对话框 7 项，新上线设备感知正常 | 通过 |
| 10 | Chrome 打开本机服务界面：设备卡片遥测与底部操作栏渲染正常；`document.title=Farm - 设备列表` | 通过 |
| 11 | 点开设备卡片 → 小窗镜像实时出画；在镜像画面用 CDP 派发 `mouseMoved`+按下抬起点击 `9 × 9 =`，设备端 `observe` 得到 `text "9×9"` / `text "81"` | 通过（UI 点击下传有效） |
| 12 | 任务记录页：本次 `reset`/`reset2`/`计算器触控回归` 与历史任务状态、耗时渲染正常 | 通过 |
| 13 | **打包路径 WebRTC**（1989）：`POST /api/webrtc/offer`（Redmi）→ `profile-level-id=64000a`（旧代码未归一化）；Chrome 协商 `ice/conn=connected`、`readyState=4`、`448x1024`、`framesDecoded=23`、丢包 0，canvas 取帧非黑 97.5% | 通过（`#5` 未在 macOS Chrome 复现，见观察项） |
| 14 | **源码修复路径**（18080）：offer `profile-level-id=42e01f`，`sprop-parameter-sets` 仍是设备真实值；日志 `浏览器不接受设备 profile 64000a，SDP 声明 42e01f`；Chrome `connected`、`448x1024`、`framesDecoded=33`、丢包 0，canvas 非黑 97.6% | 通过（High profile 场景闭环） |
| 15 | 收尾：停掉 18080 服务与 Chrome 调试实例，保留 beta.1 桌面端运行；Redmi `screen_off_timeout` 还原为 60000 | 通过 |

## 结论

- `v2026.11.25-beta.1` 在 Mac mini arm64 上替换安装、启动、设备发现（两机在线）、WS H.264 投屏、`latest-frame`、UI 镜像点击下传、自动化 `check` 全部通过，包内 WebRTC 通道在 macOS Chrome 158 上也能出画。
- 昨日遗留的 **High profile 场景已闭环**：设备 SPS `64000a`，源码修复路径声明 `42e01f` 并在 Chrome 158 正常解码（33 帧 / 448x1024 / 丢包 0）。
- `#5`（Edge answer 被拒）在 macOS Chrome 上**未复现**：打包旧代码（`64000a`）与源码修复（`42e01f`）都能协商出画；问题更像 Edge/Windows 侧的解码能力限制，需在 Windows 11 + Edge 上继续跟踪，不在本次 Mac 结论内扩大。

## 观察项与未完成

- **模拟器前台应用在 09:12 前后由 Calculator 变为 Settings**，非本次脚本动作（疑为其他会话或设备侧操作）；镜像点击与自动化的结论在此之前已取证，不影响判定。
- **静态画面的关键帧请求**：WebRTC 会话开着而设备画面静止时出现周期性 `RESET_VIDEO`，与 11-28 记录一致，未判定为缺陷。
- **未覆盖**：应用内更新、beta 服务实例 8081 的通道隔离与切换（该实例仍未提供）、Windows Media Foundation 解码路径、长稳与多设备群控；`links.rs`、`FloatingPlayer.vue` 的未提交改动不在包内，未验证。
- 包内仍含旧服务（早于 `1f6aab8`），发 `v2026.11.25-beta.2` 后需再跑一次安装包路径，beta 验收才闭环。

## 验证脚本与限制

- Chrome 侧通过 `--remote-debugging-port=9223 --remote-allow-origins=*` 独立 profile 驱动：`Input.dispatchMouseEvent` 需先 `mouseMoved` 再按下/抬起，否则点击可能按上一次坐标下发（已写入避坑指南）。
- 页面内校验 WebRTC 出画时，`video` 未挂到 DOM 时 `requestVideoFrameCallback` 不回调、帧计数恒 0；改用 `getStats().framesDecoded` 或把 video 挂到页面后再统计（已写入避坑指南）。
- 统计 WS 投屏帧数要按 `opcode` 判断（1=text / 2=binary），`websocket-client` 的 `recv_data` 对文本帧也返回 `bytes`，按类型统计会把 `meta`/心跳算成视频帧。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-native-app.png`（Farm 原生窗口设备列表）、`macmini_02-ui-home.png`（浏览器设备列表）、`macmini_03-ui-mirror.png`（小窗镜像出画）、`macmini_04-ui-mirror-81.png`（镜像点击 9×9=81）、`macmini_05-webrtc-package-redmi.png`（打包旧代码 High profile 出画）、`macmini_06-webrtc-fixed-redmi.png`（源码修复版出画）、`macmini_07-ui-tasks.png`（任务记录页）
