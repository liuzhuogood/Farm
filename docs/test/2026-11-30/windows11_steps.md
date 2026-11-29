# Windows 11 测试记录（2026-11-30）

## 范围

对照上一轮 Windows 11 测试（`main` `15888f2`，11-29 00:25）到本轮（`main` `40a4462`，11-29 10:04）：

- 11-29 00:25 之后 `main` 只有测试与文档提交（`122f0b9`、`655d15f`、`090b1f1`、`40a4462`），**没有功能性改动**；远端与本地一致（`HEAD...origin/main` 0/0）。
- Releases 最新仍是 `v2026.11.25-beta.1`（2026-11-24），`farm-windows-gui-amd64.exe` digest `779c4065…6706f6`；`#5` 的 SDP profile 归一化修复（`1f6aab8`）仍只在源码，未进包。
- 工作区另有 11-27 的未提交改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`），属其他任务，本轮不动、不纳入判定。

因此本轮做一次打包路径全流程回归，并复核 [#5](https://github.com/liuzhuogood/Farm/issues/5) 在包内的现状：

1. 替换安装 `v2026.11.25-beta.1` → 启动 → ADB 发现 → WS 投屏 → 镜像点击/拖动 → 自动化接口 → 任务记录/设置页。
2. 包内直接调 `/api/webrtc/offer` 并在 Edge 158 页面里完成协商（包内 PoC 路由默认不挂载，用 CDP 在页面上下文执行等价脚本）。

- 测试机：`WIN11TEST`（10.0.0.119），Windows 11 企业版 LTSC 2024 build 26100，4 GB / 2 vCPU，VMware 桥接无 GPU 加速；Edge `158.0.4370.33`。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / MIUI 13.0.8，WiFi ADB（serial `10.0.0.30:5555`），视频流 `448x1024` H.264，SPS `profile=64000a`。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-windows-gui-amd64.exe`（Release `v2026.11.25-beta.1`） | 44,710,400 | `779c4065…6706f6`，与 Release digest 一致 |

- 测试机内直连 Release 失败（`curl: (35) schannel: failed to receive handshake`，TCP 443 可达、无代理），改在开发机从 Releases 下载 → `scp` 传输 → 测试机侧复核 SHA-256 一致（见日志第 1、2 节）。
- 替换目标 `C:\Users\test\Desktop\Farm.exe`，同号包备份为 `Farm-2026.11.25-beta.1-prev.exe.bak`。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` 核对：11-29 00:25 至今 `main` 无功能提交；Releases 最新仍为 `v2026.11.25-beta.1` | 通过（结论：无新变更、无新包） |
| 2 | 从 Releases 下载 `farm-windows-gui-amd64.exe`，比对 digest `779c4065…6706f6`；测试机侧复核 SHA-256 | 通过（虚拟机内直连 GitHub TLS 失败，改开发机下载 + scp，摘要一致） |
| 3 | 替换安装：备份同号包 → 覆盖 `Desktop\Farm.exe`，核对摘要 | 通过（安装后 SHA-256 与 Release 一致） |
| 4 | 交互会话启动桌面端（计划任务 `D1Launch`）：`/api/version/health`、`/api/version/status`、`/api/webrtc/poc`、`/api/devices` | 通过：`v2026.11.25-beta.1`、`idle`、PoC 404（与包内实现一致）、设备 `transport_id=20`、`active_kind=wifi`、`auto_reconnect=true` |
| 5 | GUI 截图确认原生窗口与设备卡片（设备当时已锁定） | 通过 |
| 6 | 亮屏、解锁、`am start com.android.settings/.Settings`、`/api/automation/observe` | 通过：`screenOn=true`、`screenLocked=false`，observe 返回 34 项界面树 |
| 7 | Edge（`--app` + CDP 9222 + 本机 SSH 隧道）打开 `127.0.0.1:1989`：设备列表渲染 | 通过 |
| 8 | 点击设备卡片打开小窗：WS H.264 出画（canvas 448×1024） | 通过（`startSession 就绪耗时=1.101s`，跳过 jar push） |
| 9 | 镜像区点击（设备坐标 540,2035「显示」）：`dumpsys activity` → `com.android.settings/.SubSettings` | 通过 |
| 10 | 镜像区拖动（540,1900 → 540,900）：设备页面滚到「字体设置 / 系统 / 自动旋转屏幕」段落 | 通过 |
| 11 | 任务记录页、设置分组页 | 通过：列表（2 条历史任务）与分组（通用设置/服务/依赖/反馈/关于）渲染正常 |
| 12 | 包内 WebRTC：`POST /api/webrtc/offer` → Edge 协商 → `POST /api/webrtc/answer` | **不通过（已知 [#5](https://github.com/liuzhuogood/Farm/issues/5)）**：offer 声明 `profile-level-id=64000a`，answer 视频 m-line 置 0，服务端 400 `codec is not supported by remote` |
| 13 | 还原设备设置并复核 `screen_off_timeout` / `stayon` | 通过：`60000` / `mStayOn=false` |
| 14 | 收尾：关闭残留 PowerShell 窗口，唤醒显示后截图 | 通过 |

## 结论

- 打包路径回归通过：替换安装（摘要与 Release 一致）、交互会话启动、`/api/version/health` = `v2026.11.25-beta.1`、`status=idle`、PoC 路由 404、ADB 发现、WS 投屏出画、镜像点击与拖动下传、自动化 observe 正常、任务记录与设置页渲染正常、设备设置还原复核通过。
- [#5](https://github.com/liuzhuogood/Farm/issues/5) 在打包路径**仍复现**（第 3 天，同一资产）：包内服务把设备 SPS `64000a` 原样写进 SDP，Edge 158 拒收（answer `m=video 0`），服务端 400 `unable to start track, codec is not supported by remote`，无 `inbound-rtp`。修复只在 `main` 源码（`1f6aab8`，已在 11-28 于本机 Edge 158 验证通过），需发 `v2026.11.25-beta.2` 才能覆盖打包路径。
- 本轮无新增缺陷，不新建 issue。

## 观察项与未完成

- **测试机内 GitHub TLS 不通**：`Invoke-WebRequest`/`curl` 直连 Release 均 `schannel: failed to receive handshake`（TCP 443 可达、WinHTTP 无代理）；本轮改开发机下载 + scp，并在测试机复核摘要（已回写避坑指南）。
- **OCR 依赖不可用**：observe 日志显示 Indra（127.0.0.1:8032）、macOCR（10.0.0.11:8000）、PaddleOCR（127.0.0.1:8031）三个端点均拒连，退回 Accessibility 树；与 11-27/28/29 一致，属测试机环境限制。
- **companion 无障碍服务未启用**：observe 走 `uiautomator` 回退（`[UIXML] elapsed_ms=3106`），单次约 3~10 s，与历史一致。
- **静态画面 PLI 风暴**（11-28 记录）本次未复现：打包路径 WebRTC 协商即失败，没有建立推流会话。
- 未执行：应用内更新（虚机内更新地址不可达）、beta 通道隔离与 8081 实例（缺 beta 实例）、长时间稳定性、多设备群控、Windows Media Foundation 解码路径（无可用 WebRTC 会话）。
- 本轮未复测设备旋转下的小窗适配（`desktop/src/links.rs` 相关改动仍在工作区未提交，属其他任务）。

## 测试机侧产物

- 脚本：`C:\Users\test\d1_install.ps1`、`d1_launch.ps1`、`d1_api.ps1`、`d1_edge.ps1`、`d1_restore.ps1`、`d1_logs.ps1`、`d1_final.ps1`、`d1_run_task.ps1`；输出 `d1_install.txt`、`d1_launch.txt`、`d1_api.txt`、`d1_restore.txt`、`d1_logs.txt`。
- 计划任务：`D1Launch`、`D1Edge`、`D1Restore`、`D1Final`（`LogonType Interactive`、`-WindowStyle Hidden`，脚本在登录会话内执行）。
- 浏览器验证：Edge `--remote-debugging-port=9222` + 本机 `ssh -L 19222:127.0.0.1:9222`（CDP 驱动点击/拖动/取值/截图），接口经 `ssh -L 21989:127.0.0.1:1989`。

## 文件

- 步骤：`windows11_steps.md`（当前文件）
- 日志：`windows11_logs.txt`
- 报告：`windows11_report.html`
- 截图：`windows11_01-gui-boot.png`（桌面端启动，设备已锁定）、`windows11_02-ui-home.png`（设备列表）、`windows11_03-ui-ws-mirror.png`（WS 小窗投屏）、`windows11_04-mirror-tap.png`（镜像点击后设备进入「显示」页）、`windows11_05-mirror-drag.png`（镜像拖动后页面滚动）、`windows11_06-ui-tasks.png`（任务记录页）、`windows11_07-ui-settings-group.png`（设置分组）、`windows11_08-restored.png`（收尾常规启动）。截图内设备 serial 已打码。
