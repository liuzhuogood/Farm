# Windows 11 测试记录（2026-12-05）

## 范围

上一轮 Windows 11 测试为 2026-12-02（`main` `44995a8`，证据 `docs/test/2026-12-02/`）。本轮基线 `main` `f7f6c9d`（与 `origin/main` 一致），期间的变动：

- `2ea62e4` feat(ADB@局域网)：新增「局域网 ADB 转换」开关（`GET/PUT /api/adb/lan`，`system_configs.key=lan_adb`），WebRTC 媒体 UDP 端口固定 `50000-50099`。
- `7ae500c` / `f7f6c9d` 发布 v2026.12.4：beta.1 与正式版打包、Actions（含 docker、PyPI）全绿、S5 部署实测。
- 工作区另有未提交改动（`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，小窗旋转适配），属其他任务，本轮不动、不纳入判定。

本轮验证重点：新功能在 Windows 打包路径下的表现、[#5](https://github.com/liuzhuogood/Farm/issues/5)（SDP profile 被拒）在包内是否已修复、ADB 重启加固回归。

测试包：

| 时间 | 包 | SHA-256（Release digest 一致） |
| --- | --- | --- |
| 00:07 | `v2026.12.4-beta.1`（开始时最新发布） | `081c93bf…bd5649f8` |
| 00:15 | `v2026.12.4`（00:05 发布的正式版，`releases/latest`） | `9da03c9e…3ac01afa00` |

- 测试机：`WIN11TEST`（VMware 虚机），Windows 11 企业版 LTSC 2024，build 26100。
- 宿主：`s12.lan`（macOS 11.7.6 / Fusion 13.5.2，`10.0.0.12`）；宿主 `en7`（雷雳以太网）仍缺失，虚机沿用 `nat/vmnet8`，guest `192.168.244.130`，开发机经 `ssh -J liuzhuo@10.0.0.12` 访问。
- 浏览器：Edge `158.0.4370.45`（`--remote-debugging-port=9222` + `--app`，SSH 本地转发 + CDP 驱动）。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / MIUI 13.0.8，WiFi ADB（`<ip>:5555`）。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch` 核对分支与改动保护 | 通过：`HEAD`=`origin/main`=`f7f6c9d`；两处未提交改动保留未提交 |
| 2 | 开发机从 Releases 下载 `v2026.12.4-beta.1` 的 `farm-windows-gui-amd64.exe`，scp 至测试机，两侧 SHA-256 复核 | 通过：`081c93bf…bd5649f8` 两侧一致 |
| 3 | 替换安装（旧包备份为 `Farm-prev.exe`），交互会话计划任务启动 | 通过：`/api/version/health` → `v2026.12.4-beta.1`，`status=idle`，`/api/webrtc/poc` 404 |
| 4 | 00:05 正式版 `v2026.12.4` 发布（`releases/latest`，Actions 全绿）→ 下载、复核、替换安装、重启 | 通过：`9da03c9e…3ac01afa00` 两侧一致，`/api/version/health` → `v2026.12.4` |
| 5 | `GET /api/adb/lan` 默认值 | 通过：`{"enabled":false,"port":5555}` |
| 6 | `PUT /api/adb/lan` 开/关/再开 | 通过：返回同步变化（`true` → `false` → `true`） |
| 7 | 非法请求体校验（字符串、缺字段、未知字段、双 JSON 对象） | 通过：4 种均 `400` |
| 8 | 重启应用后读取开关 | 通过：仍为 `true`，持久化到 `system_configs`（`lan_adb`） |
| 9 | Edge 打开 设置 → 通用设置 → 设备与电源 | 通过：可见「局域网 ADB 转换」开关与说明，`aria-checked` 与 API 一致（`true`） |
| 10 | 页面点击开关关/开各一次 | 通过：`aria-checked` 与 `GET /api/adb/lan` 同步（`false`→`true`），无错误提示；最终置为关闭 |
| 11 | 小窗/镜像页 WS 出画 | 通过：canvas `976x2176`，画面与设备一致 |
| 12 | 镜像区点击（设备坐标 540,2035「显示」） | 通过：设备 `mCurrentFocus` 由 `MainSettings` 变为 `SubSettings`（显示页） |
| 13 | WebRTC offer/answer（Edge 158 页面上下文） | 通过：offer `200`，`m=video 9 UDP/TLS/RTP/SAVPF 102`，`profile-level-id=42e01f`；answer `m=video 9`，`{"ok":true}`，`state=connected` |
| 14 | WebRTC 媒体端口范围 | 通过：offer candidate `192.168.244.130:50099`（落在 50000-50099），Windows `netstat` 显示 `UDP 192.168.244.130:50099` 由 Farm 进程监听 |
| 15 | WebRTC 实际出画 | 通过：`inbound-rtp` `framesDecoded=73`、`bytesReceived≈1.26 MB`，探针 `video` `readyState=4`、`976x2176`、`currentTime` 19.3 s→27.8 s |
| 16 | 侧边栏「重启 ADB 服务」 | 通过：adb server 重启（scrcpy 会话断开），约 5 s 内设备恢复 `state=device`，密钥指纹不变（`sha256=24f2aa39…`），未失授权 |
| 17 | 还原设备与收尾 | 通过：设备回桌面并锁屏（`mWakefulness=Asleep`），`screen_off_timeout=60000`、`stay_on=0` 未被改动；关闭 Edge |

> 步骤 13–15 同时印证 [#5](https://github.com/liuzhuogood/Farm/issues/5) 在打包路径已修复：设备 SPS 为 `profile=64000a`，服务端回落 `42e01f` 后 Edge 接受，不再出现 `m=video 0` 与 `codec is not supported by remote`。

## 结论

- 打包路径整体通过：替换安装（两侧摘要与 Release digest 一致）、交互会话启动、版本与状态接口、设备发现、WS 出画、镜像点击下传、WebRTC 出画、ADB 重启后设备保持授权。
- 新功能在 Windows 包内可用：「局域网 ADB 转换」接口读写、非法体校验、持久化、页面开关与 API 同步；WebRTC 媒体端口固定在 `50000-50099`，实测占用 `50099`。
- [#5](https://github.com/liuzhuogood/Farm/issues/5) 在 `v2026.12.4` 打包路径不再复现，该问题可收口（本轮只验证 Windows 打包路径，是否关闭由维护者决定）。
- 本轮无新增缺陷，不新建 issue、不追加评论。

## 观察项与未执行

- **USB 转换真机路径未在本轮验证**：Windows 测试虚机无 USB 直通设备，只能验证接口、持久化与页面开关；`adb tcpip 5555` 真机路径已在 S5 用 3 台 USB 设备实测通过（见 `docs/versions/v2026.12.4-feature/tasks.md`）。
- **升级提示**：装 beta.1 时页面出现「发现新版本 v2026.12.4」（恰为正式版发布后）；`/api/version/check` 返回 `has_update=true`、`can_upgrade=false`（desktop 更新走 App 通道，资产匹配到 CLI exe）。换成正式版后 `current=latest`，属预期。
- 观看页在 WebRTC 会话期间日志每约 5 s 出现一次 `[rtc] 已请求关键帧（RESET_VIDEO）`，画面与统计正常，未判定为缺陷，留作后续观察。
- 未执行：应用内更新（虚机内 GitHub 下载不可达）、beta 通道隔离与 8081 实例、长时间稳定性、多设备群控、设备旋转下的小窗适配（相关改动仍在工作区未提交）。

## 测试机侧产物

- 脚本：`C:\Users\test\w11-1205\` 下 `install.ps1`、`install2.ps1`、`launch.ps1`、`api1.ps1`、`edge.ps1`、`home.ps1`、`final.ps1`、`logs1.ps1`、`logs2.ps1` 及对应 `run-*.ps1`。
- 备份：`Farm-prev.exe`（v2026.11.25-beta.1）、`Farm-beta1.exe`（v2026.12.4-beta.1）。
- 输出：`install.txt`、`install2.txt`、`launch.txt`、`api1.txt`、`edge.txt`、`home.txt`、`final.txt`。
- 计划任务：`W11Launch`、`W11Edge`、`W11Home`、`W11Final`（`LogonType Interactive`、`-WindowStyle Hidden`，脚本在登录会话内执行）。
- 开发机侧：`/tmp/w11-2026-12-05/` 下 `cdp.py`（CDP 客户端）、`ui_settings2.py`、`ui_stable.py`、`ui_adbrestart2.py`。

## 文件

- 步骤：`windows11_steps.md`（当前文件）
- 日志：`windows11_logs.txt`
- 报告：`windows11_report.html`
- 截图：`windows11_01-gui-boot.png`、`windows11_02-ui-home.png`、`windows11_03-settings-lanadb-on.png`、`windows11_04-settings-lanadb-off.png`、`windows11_05-player-ws.png`、`windows11_06-player-tap.png`、`windows11_07-player-webrtc.png`、`windows11_08-adb-restart.png`、`windows11_09-adb-restarted.png`、`windows11_10-restored.png`。截图内设备 serial 已打码。
