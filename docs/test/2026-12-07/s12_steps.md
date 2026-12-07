# S12 测试与 macOS 11 修复验证（2026-12-07）

按 `docs/workflows/test_macIntel.md` 对 S12（Mac Intel / macOS 11.7.6）做当日测试，随后按用户要求直接修复 #4 并在同一台 x86 机器上实测验证。

- 代码基线：`main` = `origin/main` = `4b30d88`（`git pull --ff-only` 报 Already up to date）
- 工作区：`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`（小窗旋转适配，其他任务）保持未改动、未暂存
- 与上一轮 S12 测试（`f5b4be4`，12-06）之间只有 3 个测试文档提交（`f5b4be4..4b30d88` 排除 docs 后无源码改动），`releases/latest` 仍为 `v2026.12.4`
- 设备：S12，MacBookPro11,3 / Intel Core i7-4850HQ / macOS 11.7.6 (20G1231) / x86_64；Android：Redmi M2004J7AC（Android 12 / MIUI），局域网 ADB `10.0.0.30:5555`

## 阶段一：v2026.12.4 正式包同包复测（不通过）

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 从 Release 下载 `farm-v2026.12.4-macos-amd64-gui.dmg`（22,707,648 B） | SHA-256 `a9803d3b…28dc3d4`，与 Release digest 一致；`scp` 到 S12 后复核一致 |
| 2 | 替换安装 `/Applications/Farm.app`（`hdiutil attach -mountpoint` → `rm -rf` → `cp -R` → `xattr -dr` → `detach`，rc 全 0） | bundle `2026.12.4`，`LSMinimumSystemVersion=10.13` |
| 3 | `caffeinate -u -t 3` + `open -a /Applications/Farm.app` | rc=0，但 12 秒内 6 次轮询无 Farm 进程、1989 未监听、`/api/desktop/health` http=000、无 `desktop-endpoint.json` |
| 4 | 崩溃报告 `farm_2026-12-07-100203` / `farm-gui_2026-12-07-100203` | `farm`：EXC_CRASH (SIGABRT)、`Termination Reason: DYLD, [0x4] Symbol missing`、缺 `_SecTrustCopyCertificateChain`（built for Mac OS X 12.0）；`farm-gui`：SIGABRT，panic 落在 `tao::…::did_finish_launching` |
| 5 | CLI 对照 `farm --no-gui` | dyld 缺符号，`exit=134` |

**结论：第 11 次复现 [#4](https://github.com/liuzhuogood/Farm/issues/4)，根因与 11-27 起各轮一致**：`Info.plist` 声明 10.13，包内 `farm` 的 `LC_BUILD_VERSION minos` 为 12.0，且引用了 macOS 12 才有的 `SecTrustCopyCertificateChain`。

## 阶段二：修复后在本机 x86 实测（通过）

修复内容见 `docs/versions/v2026.12.5-fix/version.md`：构建期把标准库 darwin 证书链实现换回 Go 1.24 的旧 API，并把 Mach-O `minos` 改写为 11.0。

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 构建 darwin amd64/arm64 服务：`node scripts/go-build.mjs` | 两个架构产物 `minos=11.0`、`SecTrustCopyCertificateChain` 引用 0 处、旧 API 3 处 |
| 2 | 替换 S12 安装包内服务（保留原件为 `farm-2026.12.4-orig`），`codesign --force --deep -s -` 后 `open -a` | `farm-gui`(56626) + `farm`(56628) 常驻，1989 LISTEN，`desktop-endpoint.json` 生成 |
| 3 | `GET /api/desktop/health`（带 `desktop-ready-<pid>.json` 令牌）/ `/api/version/health` | `{"status":"ready"}` / `{"version":"v2026.12.4"}` |
| 4 | HTTPS + 系统证书链：`POST /api/dependencies/install`（内置 ADB，下载 platform-tools）+ `GET /api/version/check` | 依赖下载解压成功（ADB 1.0.41），版本检查 200（`current=latest=v2026.12.4`）；两项都经 patched x509 完成 TLS 校验 |
| 5 | 依赖来源切换 `PUT /api/dependencies/config`（schema=2，`adb.source=builtin`） | 204；`GET /api/dependencies` → `adb installed=true`、`Android Debug Bridge version 1.0.41` |
| 6 | 网络设备：`POST /api/devices` `10.0.0.30:5555` | 初连 `unauthorized`（新 adbkey），复制已授权的 `~/.android/adbkey*` 后 `POST /api/adb/restart` → `{"ok":true}`，设备稳定 `device`（M2004J7AC） |
| 7 | 自动化 `GET /api/automation/observe`、`POST /api/automation/act`（纯文本 `adb shell monkey -p com.android.settings 1`） | observe 200（1080×2400，SystemUI）；act 200 已完成 1/1，随后 observe 为 `com.android.settings` |
| 8 | WS 投屏（`/player?serial=…` + Chrome CDP） | 日志 `[ws] server 就绪 codec=h264 448x1024`；`keyevent 224` 唤醒 + 两次滑动后两张截图差异 24,670 像素（bbox 8,0-871,748） |
| 9 | WebRTC 出画（页面内 `RTCPeerConnection`，服务端 offer） | offer H264 448×1024（设备 profile 64000a 不被接受，SDP 声明 42e01f）、answer ok、`connected`；`framesDecoded` 0→75、`bytesReceived` 0→239,401、`frameWidth/Height` 448×1024 |
| 10 | `GET /api/adb/lan` / `POST /api/adb/restart` | `{"enabled":false,"port":5555}` / `{"ok":true}`，重启后设备持续 `device` |

截图：`s12-fixed-home.png`（App 主窗口 + 自带播放窗 + 任务面板）、`s12-fixed-player-ws.png`（浏览器播放页投屏画面）；阶段一证据：`s12-evidence.png`、`s12-crash-log.png`。

## 结论

- 修复有效：同一份 `v2026.12.4` 包只替换包内服务后，App 在 macOS 11.7.6 上从“启动即崩溃”变为完整可用；启动、健康检查、HTTPS（系统证书链）、内置 ADB、设备发现、自动化 observe/act、WS 投屏、WebRTC 出画全部通过。
- 本次修复不影响协议与前端，不涉及 WebRTC/投屏逻辑；受影响面集中在 darwin 构建与系统证书校验路径，均已在 S12 实测覆盖。
- 未验证：由 CI 新构建的正式 DMG（尚未发版）、arm64 Mac（无 macOS 11 arm64 设备）、USB→局域网 ADB 转换、应用内更新、MCP、macOS 10.13–10.15。

## 观察项

- 内置 ADB 安装完成后来源仍是 `system`，需要把 `adb.source` 切到 `builtin` 才生效；首次测试若只调用安装接口，会继续看到“未在 PATH 中找到 adb”，不要据此判定安装失败。
- 新机器的 `~/.android/adbkey` 是新生成的，手机端会显示 `unauthorized`；复制已授权主机的密钥并 `POST /api/adb/restart` 即恢复。
- 设备屏幕熄灭时播放页显示“设备屏幕已熄灭（双击画面可点亮）”，两帧零差异不代表没出帧，先 `input keyevent 224` 唤醒再测。
- 本机 `open -a "Google Chrome" "file:///…"` 会把 URL 当相对路径（报 `/Users/liuzhuo/file:/…` 不存在），改传纯路径；`--headless=new --screenshot` 在本机 Chrome 138 上会挂住，取证仍用 `open` + `screencapture`。

## 文件

- 步骤：`s12_steps.md`（当前文件）
- 日志：`s12-logs.txt`
- 报告：`s12_report.html`
