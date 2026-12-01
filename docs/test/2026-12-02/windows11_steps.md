# Windows 11 测试记录（2026-12-02）

## 范围

对照上一轮 Windows 11 测试（`main` `5127d10`，11-30 00:18）到本轮（`main` `44995a8`，11-30 10:08）：

- 11-30 00:18 之后 `main` 只有测试/文档提交（`c84d779`、`44995a8`），**12-01 全天无提交、无功能性改动**；远端与本地一致（`HEAD...origin/main` 0/0）。
- Releases 最新仍是 `v2026.11.25-beta.1`（2026-11-24），`farm-windows-gui-amd64.exe` digest `779c4065…6706f6`；`#5` 的 SDP profile 归一化修复（`1f6aab8`）仍只在源码，未进包。
- 工作区另有未提交改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，小窗旋转适配），属其他任务，本轮不动、不纳入打包路径判定。

因此本轮做一次打包路径全流程回归，并复核 [#5](https://github.com/liuzhuogood/Farm/issues/5) 在包内的现状：

1. 替换安装 `v2026.11.25-beta.1` → 启动 → ADB 发现 → WS 投屏 → 镜像点击/拖动 → 自动化接口 → 任务记录/设置分组。
2. 包内调 `/api/webrtc/offer` + `/api/webrtc/answer`，在 Edge 158 页面上下文完成协商。

- 测试机：`WIN11TEST`（虚机），Windows 11 企业版 LTSC 2024 build 26100.9974，4 vCPU / 4 GB，VMware Fusion 桥接不可用（见下），本轮临时改用 vmnet8 NAT，guest `192.168.244.130`。
- 宿主：`s12.lan`（MacBookPro11,3 / macOS 11.7.6 / Fusion 13.5.2），`10.0.0.12`（Wi-Fi）。
- 浏览器：Edge `158.0.4370.45`（`--remote-debugging-port=9222` + `--app`）。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / MIUI 13.0.8，WiFi ADB，视频流 `448x1024` H.264，SPS `profile=64000a`。

## 环境处置（网络）

宿主的雷雳以太网（`en7`）本轮不存在，vmnet2 的桥接映射（`add_bridge_mapping en7 2`）没有出口：虚机启动后 VMware Tools 为 running，但 `getGuestIPAddress` 取不到地址，guest 也不出现在局域网。

- 备份原 vmx 到宿主机 `~/win11-test-vmx-bridged-backup.vmx`。
- 把 `ethernet0` 从 `custom/vmnet2/bsdName=en7` 改为 `nat/vmnet8` 并删除 `ethernet0.bsdName`；vmnet8 DHCP 分配 `192.168.244.130`。
- 开发机侧统一走 `ssh -J liuzhuo@10.0.0.12 test@192.168.244.130`，接口/DCP 用本地转发（`-L 21989:127.0.0.1:1989`、`-L 19222:127.0.0.1:9222`）。
- 雷雳网卡接回后按备份 vmx 还原即可回到桥接 + `10.0.0.119`。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` 核对：11-30 10:08 至今 `main` 无功能提交；Releases 最新仍为 `v2026.11.25-beta.1` | 通过（结论：无新变更、无新包） |
| 2 | 启动虚机；桥接无出口 → 改 vmnet8 NAT，guest 取得 `192.168.244.130` | 通过（处置见上节） |
| 3 | 从 Releases 下载 `farm-windows-gui-amd64.exe`，比对 digest `779c4065…6706f6`；scp 传输后测试机侧复核 SHA-256 | 通过（两侧摘要一致） |
| 4 | 替换安装：备份同号包 → 覆盖 `Desktop\Farm.exe`，核对摘要 | 通过（安装后 SHA-256 与 Release 一致） |
| 5 | 交互会话启动桌面端（计划任务 `W11Launch`）：`/api/version/health`、`/api/version/status`、`/api/webrtc/poc` | 通过：`v2026.11.25-beta.1`、`idle`、PoC 404（与包内实现一致） |
| 6 | 设备发现：`/api/devices` | 通过：Redmi `state=device`、`auto_reconnect=true`、`active_kind=wifi`（启动后约 1 分钟重连，首次查询为空属正常） |
| 7 | 唤醒/解锁、`am start com.android.settings/.Settings`、`/api/automation/observe` | 通过：`screenOn=true`、`screenLocked=false`，observe 返回 34 项界面树 |
| 8 | Edge（`--app` + CDP 9222 + SSH 隧道）打开 `127.0.0.1:1989`：设备列表渲染 | 通过 |
| 9 | 点击设备卡片打开小窗：WS H.264 出画（canvas 448×1024） | 通过（`startSession 就绪耗时=961ms`，跳过 jar push） |
| 10 | 镜像区点击（设备坐标 540,2035「显示」）：`dumpsys activity` → `com.android.settings/.SubSettings` | 通过 |
| 11 | 镜像区拖动（540,1900 → 540,900）：设备页面滚到「字体设置 / 色彩风格」段落 | 通过 |
| 12 | 任务记录页、设置分组页 | 通过：列表（2 条历史任务）与分组（通用设置/服务/依赖/反馈/关于）渲染正常 |
| 13 | 包内 WebRTC：`POST /api/webrtc/offer` → Edge 协商 → `POST /api/webrtc/answer` | **不通过（已知 [#5](https://github.com/liuzhuogood/Farm/issues/5)）**：offer 声明 `profile-level-id=64000a`，answer 视频 m-line 置 0，服务端 400 `codec is not supported by remote` |
| 14 | 还原设备设置并复核 `screen_off_timeout` / `stayon`，收尾锁屏 | 通过：`60000` / `mStayOn=false`，`screenOn=false`、`screenLocked=true` |

截图 `02`–`05` 在 01:03 重拍一次（首轮小窗证据里对 serial 的遮挡位置压到了设备画面内文字），行为与首轮一致，点击后设备仍在 `.SubSettings`。截图内 serial 已打码。

## 结论

- 打包路径回归通过：替换安装（摘要与 Release 一致）、交互会话启动、`/api/version/health` = `v2026.11.25-beta.1`、`status=idle`、PoC 路由 404、ADB 发现、WS 投屏出画、镜像点击与拖动下传、自动化 observe 正常、任务记录与设置分组渲染正常、设备设置还原复核通过。
- [#5](https://github.com/liuzhuogood/Farm/issues/5) 在打包路径**仍复现**（第 4 天、同一资产）：offer `profile-level-id=64000a`，Edge 158 拒收（answer `m=video 0`），服务端 400 `unable to start track, codec is not supported by remote`，无 `inbound-rtp`。修复只在 `main` 源码（`1f6aab8`），需发新 beta 才能覆盖打包路径。
- 本轮无新增缺陷，不新建 issue；按「同一问题不新建」只给 #5 追加证据。

## 观察项与未完成

- **宿主桥接失效**：`en7`（雷雳以太网）不在，vmnet2 桥接无出口；本轮改 NAT 完成测试（已回写避坑指南，并登记到环境资产）。
- **OCR 依赖不可用**：observe 日志显示 Indra（127.0.0.1:8032）、macOCR（10.0.0.11:8000，本轮经 NAT 可达性更差）、PaddleOCR（127.0.0.1:8031）均拒连，退回 Accessibility 树；与 11-27~11-30 一致，属测试机环境限制。
- **companion 无障碍服务未启用**：observe 走 `uiautomator` 回退（`[UIXML] elapsed_ms≈3.0s`），与历史一致。
- 未执行：应用内更新（虚机内更新地址不可达）、beta 通道隔离与 8081 实例（缺 beta 实例）、长时间稳定性、多设备群控、Windows Media Foundation 解码路径（无可用 WebRTC 会话）。
- 未复测设备旋转下的小窗适配（`desktop/src/links.rs` 改动仍未提交，属其他任务）。

## 测试机侧产物

- 脚本：`C:\Users\test\install.ps1`、`C:\Users\test\w11\launch.ps1`、`edge.ps1`、`final.ps1`、`logs.ps1`、`run-launch.ps1`、`run-edge.ps1`、`run-final.ps1`；输出 `C:\Users\test\w11-install.txt`、`C:\Users\test\w11\launch.txt`、`edge.txt`、`final.txt`、`desktop-log-tail.txt`。
- 计划任务：`W11Launch`、`W11Edge`、`W11Final`（`LogonType Interactive`、`-WindowStyle Hidden`，脚本在登录会话内执行）。
- 开发机侧：`/tmp/w11-2026-12-02/cdp.py`（CDP 客户端）、`prep.py`、`webrtc.py`、`reshoot.py`；本轮结束后删除了本地隧道进程。

## 文件

- 步骤：`windows11_steps.md`（当前文件）
- 日志：`windows11_logs.txt`
- 报告：`windows11_report.html`
- 截图：`windows11_01-gui-boot.png`（桌面端启动，设备尚未连上）、`windows11_02-ui-home.png`（设备列表，卡片已出画）、`windows11_03-ui-ws-mirror.png`（WS 小窗投屏）、`windows11_04-mirror-tap.png`（镜像点击后设备进入「显示」页）、`windows11_05-mirror-drag.png`（镜像拖动后页面滚动）、`windows11_06-ui-tasks.png`（任务记录页）、`windows11_07-ui-settings-group.png`（设置分组）、`windows11_08-webrtc-offer.png`（WebRTC 协商失败时的页面）、`windows11_09-restored.png`（还原后设备已锁定）。截图内设备 serial 已打码。
