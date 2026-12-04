# Mac mini 测试记录（2026-12-04）

## 范围

对照 `main` `df81140`（12-03 09:12 上次 Mac mini 测试提交）之后的变动：

| 提交 | 时间 | 内容 |
| --- | --- | --- |
| `2f7b078` | 12-03 10:06 | test(s12) 记录，仅文档 |
| `51d5081` | 12-03 22:43 | **fix(设备)**：ADB 重启后全部设备失授权（`internal/device/adbidentity.go` 新增密钥身份指纹、`RestartADB` 等端口释放+重试+与轮询互斥+`context.WithoutCancel`、`main.go` 重启接口、`init: true`） |
| `53b71e0` | 12-03 23:17 | docs(发布@v2026.11.25) 记录，仅文档 |

- 功能性变动只有 `51d5081`（ADB 重启加固 + 主机密钥指纹），本轮重点实测该能力的打包路径行为，其余做回归。
- 发布侧：`v2026.11.25-beta.1`（11-24）之后新增 prerelease `v2026.11.25-beta.2`（12-03 22:58）与正式版 `v2026.11.25`（12-03 23:14），本次装正式版。
- 测试机：本机即 Mac mini（macOS 26.7.1，arm64，Apple M4，hostname `ipv6.mini.5slive.com`），本地 Aqua 会话；Chrome 158 headless + CDP。
- 设备：`10.0.0.30:5555` Redmi（Android 12 / sdk 31，`M2004J7AC`，网络 ADB）、`emulator-5554`（Android 14 / sdk 34，USB）；两台测试前均 `device`（已授权）。

## 资产

| 用途 | 文件 | 大小 | SHA-256 |
| --- | --- | --- | --- |
| 打包路径 | `farm-v2026.11.25-macos-arm64-gui.dmg`（Release `v2026.11.25`） | 21,144,681 | `970d274c1312543d341c7642f613d010f20c31685b0869da157059d2e4a3819d`（与 Release digest 一致） |

- `/Applications/Farm.app`：Bundle `2026.11.25`，`Contents/MacOS/farm-gui` sha256 `0a177e28657a4501334928889649e279e32c3097f096f6317dd51e59afd462bf`（17,519,136 B）、内嵌 `farm` sha256 `ab4e7ed27457473d69a46f117fee72804a167b7e47cda82e02e421ab7e8f636a`（27,060,464 B）。
- 服务端口 1989（`/api/desktop/config` → `{"port":1989,"effective":1989,"is_overridden":false}`），令牌取 `desktop-ready-38724.json`（服务 pid 38766）。
- 工作区另有未提交改动 `desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`（11-27 起），不在发布包内，本轮未改动、未覆盖。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git fetch`：本地 `main` 与 `origin/main` 均为 `53b71e0`，无需 pull；核对 12-03 09:12 之后 3 个提交，功能变动仅 `51d5081` | 通过 |
| 2 | 从 Release 下载 arm64 GUI DMG，sha256 与 Release digest `970d274c…3819d` 一致；退出旧版（beta.1）后 `hdiutil attach -mountpoint /tmp/mnt-farm-test` 替换 `/Applications/Farm.app`，detach 正常 | 通过 |
| 3 | 启动桌面端：`/api/version/health` → `v2026.11.25`；`/api/desktop/config` → 1989 未覆盖；`/api/webrtc/poc` → `404`（PoC 默认关闭） | 通过 |
| 4 | **新能力：启动打印 adb 主机密钥指纹** → `[Device] adb 主机密钥 /Users/liuzhuo/.android/adbkey.pub 56d556f6…362a（sha256 前 16 位）`，与 `~/.android/adbkey.pub` 实际 SHA-256（`56d556f6…90b32b`）一致 | 通过 |
| 5 | `POST /api/adb/restart` 第 1 次 → `{"ok":true}` HTTP 200（0.58 s），日志 `adb server 已由并发请求启动（本次 start-server 回报失败但服务可用）`，密钥指纹不变；17 s 内 Redmi 自动重连回 `device` | 通过 |
| 6 | 并发 2 次重启 → 均 HTTP 200（3.07 s / 6.15 s，串行化生效），日志两条 `ADB 服务已重启`，密钥指纹一致；两机保持 `device` | 通过 |
| 7 | 客户端 100 ms 断开的重启（`curl --max-time 0.1`，rc=28）→ 服务端仍完成 `ADB 服务已重启`（`context.WithoutCancel` 生效），5037 端口在监听，两机保持 `device` | 通过 |
| 8 | 第 3 次重启（浏览器停在设备列表）→ HTTP 200；`adb devices` 与 `/api/devices` 两台均 `device`，密钥 mtime/内容均未变化 | 通过 |
| 9 | 缺失密钥告警路径：另起独立实例（`ANDROID_USER_HOME=/tmp/.../empty-keys`，端口 1999，不影响 5037 现有 server）→ `[Device] 未找到 adb 主机密钥 …：下一次 adb server 启动会新建密钥，已授权设备需重新授权` | 通过 |
| 10 | `go test ./internal/device/` → `ok farm/internal/device 10.024s`（含新增重试、并发已启动、密钥指纹用例） | 通过 |
| 11 | 回归 `/api/devices` 两台 `device`；WS `/ws?serial=…`：模拟器 `460x1024` 6 s 268 帧，Redmi `976x2176` 6 s 305 帧；`latest-frame` 两者 `200 image/png`（1080×2400） | 通过 |
| 12 | 原生窗口 UI：两张设备卡片、遥测、底部操作栏正常（截图 01） | 通过 |
| 13 | Chrome 设备列表页渲染正常（截图 02）；点 Redmi 卡片 → 浮动小窗出画 `976×2176`（截图 03） | 通过 |
| 14 | 在镜像画面点设备端「USB 用于 → 取消」（页面 714,724）→ `observe` 从设置页变 `Home (com.miui.home)`、可见节点 56 个，点击下传生效（截图 04） | 通过 |
| 15 | 任务记录页（截图 05）与 API 页（截图 06）渲染正常；`/fram.skill`、`/api-docs.html`、`/api/openapi.json`、`/api/automation/devices` 均 200 | 通过 |
| 16 | 重启 ADB 后设备列表仍两台在线（截图 08 / 09），镜像小窗可重新点开出画 | 通过 |
| 17 | **WebRTC 打包路径**：有镜像会话时 `connected / readyState=4 / 976×2176 / framesDecoded 6→30→56 / packetsLost=0 / canvas 非黑 92.8%`（截图 07）；但无镜像会话时同一设备 connected 且零 RTP（见观察项与 #6） | 部分通过 |
| 18 | 收尾：Redmi `svc power stayon false`（`stay_on_while_plugged_in=0`）、`screen_off_timeout` 保持 60000；桌面端 `v2026.11.25` 继续运行（pid 38724/38766，端口 1989） | 通过 |

## 结论

- `v2026.11.25` 正式版在 Mac mini arm64 上替换安装、启动、接口、设备发现、WS 投屏、`latest-frame`、UI 浮动小窗、镜像点击下传、任务记录、API 页面全部通过。
- `51d5081` 的新能力在打包路径上实测有效：启动/重启都会打印 adb 主机密钥指纹（与 `adbkey.pub` 实际摘要一致）；4 种重启场景（单次、并发 2 次、客户端中断、浏览器在列表页时重启）全部返回 200 或明确成功路径，`adbkey` 的 mtime 与内容全程未变，两台设备始终 `device`，没有出现需要重新授权的情况；网络设备在重启后约 17 s 自动重连回 `device`。
- 缺少 adb 密钥时会明确告警「下一次启动会新建密钥、已授权设备需重新授权」，符合「身份变化可从日志发现」的设计。
- `v2026.11.25` 包内含 SDP profile 归一化（日志 `浏览器不接受设备 profile 64000a，SDP 声明 42e01f`），比 12-03 记录的 beta.1 行为更新。

## 观察项与未完成

- **WebRTC 无镜像会话时 connected 但零 RTP（已登记 #6）**：09:22:56 无镜像会话的会话 `发送=29`、观看端 `getStats()` 无 `inbound-rtp`、`candidate-pair.bytesReceived≈1.2 KB`（仅 STUN/RTCP）、`readyState=0`，全程无 `RESET_VIDEO`；09:23:31 先点开镜像小窗后立刻 `framesDecoded 34→56`。A/B 交替复现，已在 https://github.com/liuzhuogood/Farm/issues/6 登记（含脱敏截图与日志）。
- **重启 ADB 走「并发请求已启动」分支**：4 次重启中 3 次由 `start-server` 回报失败但端口已有可用 server 判定成功（遥测的 `adb -s … shell` 会在空档期自动拉起 server）；结果正确（200 + 设备不掉授权），仅日志文案与「本轮启动」直觉不符，不判定为缺陷。
- **重启 ADB 会结束已有投屏会话**：09:08:09 日志 `StreamKeeper 视频流底层连接结束，已清理保活租约`，设备卡片回落到「已锁定」占位；重新点开卡片即恢复出画，属 ADB 重启的预期副作用。
- **设备休眠会让 WebRTC 有轨无帧**：Redmi `screen_on=false` 期间 track 一直 `muted`、`framesDecoded=0`；`input keyevent 224` 唤醒并 `mScreenState=ON` 后恢复。该规则写入避坑指南。
- **CDP 校验脚本不要 `await video.play()`**：无帧时该 promise 不 settle，整条 `Runtime.evaluate` 会挂到 WebSocket 超时（本轮两次 180 s 超时），改 `video.play().catch(()=>{})` 后正常返回。已写入避坑指南。
- 未覆盖：应用内更新、S5 生产实例（Docker）4 次以上连续重启的长时间观察、Windows Media Foundation 解码路径、长稳与多设备群控；`links.rs`、`FloatingPlayer.vue` 未提交改动不在包内。

## 文件

- 步骤：`macmini_steps.md`（当前文件）
- 日志：`macmini_logs.txt`
- 报告：`macmini_report.html`
- 截图：`macmini_01-native-app.png`（原生窗口设备列表）、`macmini_02-ui-home.png`（浏览器设备列表）、`macmini_03-ui-float-redmi.png`（浮动小窗出画 976×2176）、`macmini_04-ui-float-tap.png`（镜像点击关闭 USB 弹窗后回到桌面）、`macmini_05-ui-tasks.png`（任务记录页）、`macmini_06-ui-api.png`（API 页面）、`macmini_07-webrtc-package-redmi.png`（打包路径 WebRTC 出画，framesDecoded=11 / readyState=4）、`macmini_08-adb-restart-online.png`（重启 ADB 后两台设备仍在线）、`macmini_09-native-after-adb-restart.png`（重启 ADB 后原生窗口）
