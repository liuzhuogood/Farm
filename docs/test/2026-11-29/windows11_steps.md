# Windows 11 测试记录（2026-11-29）

## 范围

对照 `main` `49de693`（11-28 10:05）。11-28 00:00 之后 `main` 只有测试文档提交（`a6bfaa4`、`c6b6561`、`dc663cb`、`49de693`），没有功能性改动；最新 Release 仍是 `v2026.11.25-beta.1`（2026-11-24），11-27 的 SDP profile 归一化修复（`1f6aab8`）仍未进包。因此本次按打包路径做一轮完整回归，并复核 [#5](https://github.com/liuzhuogood/Farm/issues/5) 在包内的现状：

1. 替换安装 `v2026.11.25-beta.1` → 启动 → ADB 发现 → WS 投屏 → 镜像点击/拖动 → 自动化接口。
2. 包内直接调 `/api/webrtc/offer` 并在 Edge 158 页面里完成协商（包内 PoC 路由默认不挂载，改用 CDP 在页面上下文执行等价脚本）。

- 测试机：`WIN11TEST`（10.0.0.119），Windows 11 企业版 LTSC 2024 build 26100，4 GB / 2 vCPU，VMware 桥接无 GPU 加速；Edge `158.0.4370.33`。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / MIUI 13.0.8，WiFi ADB（serial `10.0.0.30:5555`），视频流 `448x1024` H.264。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-windows-gui-amd64.exe`（Release `v2026.11.25-beta.1`） | 44,710,400 | `779c4065…6706f6`，与 Release digest 一致 |

- 替换目标 `C:\Users\test\Desktop\Farm.exe`，同号包备份为 `Farm-2026.11.25-beta.1.exe.bak`。
- 工作区另有未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，与本次测试无关，未动。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` 核对：11-28 至今 `main` 无功能提交；Releases 最新仍为 `v2026.11.25-beta.1` | 通过（结论：无新变更、无新包） |
| 2 | 从 Releases 重新下载 `farm-windows-gui-amd64.exe`，比对 digest `779c4065…6706f6` | 通过 |
| 3 | 替换安装：备份同号包 → 覆盖 `Desktop\Farm.exe`，核对摘要 | 通过（安装后 SHA-256 与 Release 一致） |
| 4 | 交互会话启动桌面端（计划任务 `T3Launch`）：`/api/version/health`、`/api/version/status`、PoC 路由 | 通过：`v2026.11.25-beta.1`、`idle`、PoC 404（与包内实现一致） |
| 5 | GUI 截图确认原生窗口与设备卡片 | 通过（显示器恢复后重拍，见观察项） |
| 6 | `/api/devices`：ADB 发现、`transport_id=17`、`active_kind=wifi`、`auto_reconnect=true` | 通过 |
| 7 | 亮屏、解锁、`am start com.android.settings/.Settings`、`/api/automation/observe` | 通过：`screenOn=true`、`screenLocked=false`，observe 返回 34 项界面树（9.5 s） |
| 8 | Edge（`--app` + CDP 9222 + 本机 SSH 隧道）打开 `127.0.0.1:1989`：设备列表渲染 | 通过 |
| 9 | 点击设备卡片打开小窗：WS H.264 出画（canvas 448×1024） | 通过 |
| 10 | 镜像区点击（设备坐标约 179,875）：设备进入 `com.android.settings/.SubSettings`（显示页） | 通过 |
| 11 | 镜像区拖动（595,700 → 595,380）：设备页面滚动到「字体/系统」段落 | 通过 |
| 12 | 任务记录页、设置分组、页面 JS 异常收集（`window.__errs`） | 通过：列表/分组正常，无 JS 异常 |
| 13 | 包内 WebRTC：`POST /api/webrtc/offer` → Edge 协商 → `POST /api/webrtc/answer` | **不通过（已知 [#5](https://github.com/liuzhuogood/Farm/issues/5)）**：offer 声明 `profile-level-id=64000a`，answer 视频 m-line 置 0，服务端 400 `codec is not supported by remote` |
| 14 | 还原设备设置并复核 `screen_off_timeout` / `stayon` | 通过：`60000` / `mStayOn=false` |
| 15 | 收尾：恢复常规启动、原窗口截图 | 通过 |

## 结论

- 打包路径回归通过：替换安装（摘要与 Release 一致）、交互会话启动、`/api/version/health` = `v2026.11.25-beta.1`、`status=idle`、PoC 路由 404、ADB 发现、WS 投屏出画、镜像点击与拖动下传成功、自动化 observe 正常、任务记录与设置页无 JS 异常。
- [#5](https://github.com/liuzhuogood/Farm/issues/5) 在打包路径**仍复现**：包内服务把设备 SPS `64000a` 原样写进 SDP，Edge 158 拒收（answer `m=video 0`），服务端 400 `unable to start track, codec is not supported by remote`，无 `inbound-rtp`。修复只在 `main` 源码（`1f6aab8`），需发 `v2026.11.25-beta.2` 才能覆盖打包路径；已在 #5 追评今日证据，结论「仍复现」。
- 设备设置已还原并复核（`screen_off_timeout=60000`、`mStayOn=false`）。

## 观察项与未完成

- **控制台显示器休眠导致截屏空白**：Edge 关闭后控制台显示器休眠，截图得到纯白图；用 `SetThreadExecutionState(ES_DISPLAY_REQUIRED)` 唤醒后重拍正常（已回写避坑指南）。
- **OCR 依赖不可用**：observe 日志显示 Indra（127.0.0.1:8032）、macOCR（10.0.0.11:8000）、PaddleOCR（127.0.0.1:8031）三个端点均拒连，退回 Accessibility 树；与 11-27/28 一致，属测试机环境限制。
- **companion 无障碍服务未启用**：observe 走 `uiautomator` 回退，单次约 9.5 s，与历史一致。
- **静态画面 PLI 风暴**（11-28 记录）本次未复现：打包路径 WebRTC 协商即失败，没有建立推流会话。
- 未执行：应用内更新（虚机内更新地址不可达）、beta 通道隔离与 8081 实例（缺 beta 实例）、长时间稳定性、多设备群控、Windows Media Foundation 解码路径（无可用 WebRTC 会话）。
- **开发机侧 adb 状态**：`adb connect 10.0.0.30:5555` 报 `No route to host` 但 `nc -vz` 端口可达，`adb kill-server && adb start-server` 后恢复（已回写避坑指南）。

## 测试机侧产物

- 脚本：`C:\Users\test\t3_launch.ps1`、`t3_api.ps1`、`t3_edge.ps1`、`t3_restore.ps1`、`t3_shot.ps1`；输出 `t3_launch.txt`、`t3_api.txt`、`t3_restore.txt`、`t3_desktop_log_tail.txt`（安装脚本复用 t2 模板，输出仍写 `t2_install.txt`）。
- 计划任务：`T3Launch`、`T3Edge`、`T3Shot`（`LogonType Interactive`，脚本在登录会话内执行）。
- 浏览器验证：Edge `--remote-debugging-port=9222` + 本机 `ssh -L 19222:127.0.0.1:9222`，CDP 驱动点击/拖动/取值/截图。

## 文件

- 步骤：`windows11_steps.md`（当前文件）
- 日志：`windows11_logs.txt`
- 报告：`windows11_report.html`
- 截图：`windows11_01-gui-boot.png`（桌面端启动）、`windows11_02-ui-home.png`（设备列表）、`windows11_03-ui-ws-mirror.png`（WS 小窗投屏）、`windows11_04-mirror-tap.png`（镜像点击后设备进入显示页）、`windows11_05-mirror-drag.png`（镜像拖动后页面滚动）、`windows11_06-ui-tasks.png`（任务记录页）、`windows11_07-ui-settings-group.png`（设置分组展开）、`windows11_08-webrtc-offer.png`（包内 WebRTC 协商页面）、`windows11_09-restored.png`（收尾常规启动）。截图内设备 serial 已打码。
