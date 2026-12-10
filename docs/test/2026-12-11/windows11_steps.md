# Windows 11 测试记录（2026-12-11）

## 范围

上一轮 Windows 11 测试为 2026-12-10（`main` `bedddc2`，证据 `docs/test/2026-12-10/`）。本轮基线 `main` `9c3bc78`（`git pull --ff-only` 后与 `origin/main` 一致，工作区干净），期间新增提交仅 `9c3bc78`（Mac mini 测试记录，纯文档）。

当前 `VERSION` 为 `v2026.12.9`，`docs/versions/v2026.12.9-feature/tasks.md` 的「发布」段仍有 2 项未完成（打标签触发 CI、正式包手机浏览器复测）；发布侧 `releases/latest` 仍是 `v2026.12.4`（发布 2026-12-04T16:05Z，资产清单与 digest 与 12-10 一致）。Windows GUI 包由 CI 的 MSVC 工具链产出，开发机无法交叉编译，因此本轮按工作流做 `v2026.12.4` 正式版的**同包替换安装复测**，本轮无可测的功能变更。

测试包：`farm-windows-gui-amd64.exe` 44,775,936 字节，SHA-256 `9da03c9e7eac3bb6d1dcaf8eea43448c6de4fe5b9874caf55e0d1a3ac01afa00`（与 Release digest 一致）。

- 测试机：`WIN11TEST`（VMware 虚机，开工时已在运行，宿主 `10.0.0.12` 上 `vmrun list` 确认），Windows 11 企业版评估版 LTSC，build 26100（`cmd /c ver` → `10.0.26100.10248`），交互会话 `test`（console，`qwinsta` 显示 `console test 1 运行中`）。
- 网络：`10.0.0.119` 仍不可达，虚机网卡为 `nat/vmnet8`，guest `192.168.244.130`；开发机经 `ssh -J liuzhuo@10.0.0.12` 访问，HTTP 隧道 `-L 21989:127.0.0.1:1989`，CDP 隧道 `-L 19222:127.0.0.1:9222`。
- 浏览器：Edge（`--remote-debugging-port=9222 --remote-allow-origins=* --user-data-dir=C:\Users\test\edge-1211 --disable-features=CalculateNativeWinOcclusion --app=http://127.0.0.1:1989/`，由 `LogonType Interactive` 计划任务 `W11Edge1211` 在登录会话启动），视口 1034×770，`document.visibilityState=visible`。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / MIUI 13，WiFi ADB `10.0.0.30:5555`。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git pull --ff-only` 核对分支与改动保护 | 通过：`Already up to date`，`HEAD`=`origin/main`=`9c3bc78`，工作区干净 |
| 2 | 宿主 `vmrun list` 与 guest 地址确认 | 通过：虚机已在运行；`getGuestIPAddress` 直接返回 `192.168.244.130`，跳板 SSH 连通 |
| 3 | 开发机下载 `farm-windows-gui-amd64.exe`，`shasum -a 256` 与 Release digest 比对 | 通过：`9da03c9e…afa00` 一致，44,775,936 字节 |
| 4 | `scp` 至 `C:\Users\test\w11-1211\`，测试机 `Get-FileHash` 复核 | 通过：`9DA03C9E7EAC3BB6D1DCAF8EEA43448C6DE4FE5B9874CAF55E0D1A3AC01AFA00`，长度一致 |
| 5 | 替换安装：停止残留 Farm 进程（开工时 0 个）、备份旧包、覆盖 `桌面\Farm.exe` | 通过：安装后 44,775,936 字节、mtime `2026/12/11 0:01:17`；备份 `Farm-2026.12.4-prev1210.exe.bak`（mtime 12-10 0:03:09）摘要相同 |
| 6 | 交互会话计划任务 `W11Launch1211` 启动桌面端（`-ExecutionPolicy Bypass -WindowStyle Hidden`） | 通过：`LastTaskResult=267009`（运行中），Farm 7620 + runtime 2848，`127.0.0.1:1989` 监听，`desktop-ready-7620.json` 生成（url/token/pid） |
| 7 | 接口矩阵（Bearer 令牌取最新 `desktop-ready-*.json`） | 通过：`/api/version/health` → `v2026.12.4`；`/api/version/status` `state=idle`；`/api/desktop/health` `ready`；`/api/version/check` `current=latest=v2026.12.4`、`has_update=false`、`channel=stable`、`update_method=app`；`/api/webrtc/poc` 404；`/`、`/tasks`、`/api`、`/fram.skill`、`/api/openapi.json` 均 200 |
| 8 | 依赖与设备发现 | 通过：内置 ADB `36.0.2` 已安装（`…\Roaming\com.farm.desktop\dependencies\adb\adb.exe`）、scrcpy-server 4.0 随包内置、Python 未配置（`未在 PATH 中找到 python`）；`/api/devices` → `10.0.0.30:5555` `state=device`、`auto_reconnect=true`；`/api/automation/devices` 文本「设备 "Redmi" · 在线」；`/api/adb/lan` → `{"enabled":false,"port":5555}` |
| 9 | 设备预处理：唤醒、关闭 USB 调试弹窗、解锁、打开时钟秒表页 | 通过：`adb shell input keyevent KEYCODE_WAKEUP` 后 `mWakefulness=Awake`；`observe` 命中「允许 USB 调试吗？」（开发机 adbkey 指纹），`tap @295,2231`（取消）+ `keyevent MENU` + 两次上滑后回桌面；`monkey -p com.android.deskclock 1` 起时钟并切到秒表 |
| 10 | 页面渲染（设备列表） | 通过：`Farm - 设备列表`，设备卡片显示 `Deskclock`、`14°C / CPU 24° / 100%`、序列号 `10.0.0.30:5555`，视口 1034×770（截图 01） |
| 11 | 局域网 ADB 开关：设置 → 通用设置，CDP 真实鼠标点击两次 | 通过：`#lan-adb role=switch`，`aria-checked` `false→true→false`，每次与 `GET /api/adb/lan` 同步（`enabled:true` → `enabled:false`），无 `[role=alert]`（截图 02、03、04） |
| 12 | 镜像页 WS 出画 | 通过：`/player?serial=…` canvas `448×1024`（rect 282×645）；秒表计时下两帧整图差异 2,711 像素（`pixels=458752`），帧在流动（截图 05） |
| 13 | 镜像区点击下传（CDP 鼠标，设备坐标 996,136「更多设置」） | 通过：`mCurrentFocus` 由 `DeskClockTabActivity` 变为 `PopupWindow:a966380`，菜单「作息管理 / 生活早报 / 设置」弹出（截图 06） |
| 14 | WebRTC 出画（页面上下文 `RTCPeerConnection`，先建连再短轮询） | 通过：offer 200，`codec=h264`、`448×1024`、`m=video 50002 UDP/TLS/RTP/SAVPF 102`、candidate `192.168.244.130:50002`（落在 `50000-50099`）；answer 200 `{"ok":true}`，`connectionState=connected`；`inbound-rtp framesDecoded` 4→681、`bytesReceived` 747→1,134,948、探针 `readyState=4`、`currentTime=45.36`（截图 07） |
| 15 | 任务记录 / API / AI 集成页渲染 | 通过：`/tasks` 列出本轮任务（进行中）与 12-10 历史记录、`/api` 显示服务地址 `http://127.0.0.1:1989` 与文档入口、`/ai-integration` 渲染接入指引与技能目录 `C:\Users\test\.agents\skills`（截图 08、09、10） |
| 16 | 设置子页渲染（依赖 / 关于） | 通过：依赖页列出 scrcpy-server.jar 4.0、ADB 36.0.2（内置，可卸载）、Python（系统，未在 PATH）、模板匹配服务；关于页「当前版本 v2026.12.4」（截图 11、12） |
| 17 | 自动化 observe | 通过：`GET /api/automation/observe?serial=…&formats=ref,ocr&diff=false&settle_ms=300` → 200，`screen 1080x2400 · app: Home`，57 行元素带 `@X,Y` |
| 18 | 自动化 act：`tap @413,902`（相册）→ `keyevent back`×2 → `check 相册` | 通过：`tap` 1/1，焦点变为 `com.miui.gallery/.activity.HomePageActivity`；两次 `back` 回桌面；`check 相册` 命中 1/1（`tree:uiautomator`） |
| 19 | 自动化参数校验：未知 serial | 通过：`POST /api/automation/act?serial=bad` → 404 `device_unavailable: serial "bad" is unknown or offline` |
| 20 | 侧边栏「重启 ADB 服务」（`POST /api/adb/restart`） | 通过：200；10 次 ×9 s 轮询首个采样 `offline`、其余全程 `state=device`，`auto_reconnect=true`；本轮 scrcpy 无重连失败，00:12:06 客户端连接后 `startSession 就绪耗时=739ms`，`[ws] server 就绪 codec=h264 2400x1072`（当时设备在相册横屏） |
| 21 | ADB 重启后 WS 复测 | 通过：回竖屏后新会话 canvas `976×2176`，两帧整图差异 11,000 像素（`pixels=2123776`），帧在流动（截图 13） |
| 22 | 小窗（浮动播放器）打开 | 通过：设备卡片点击后浮出小窗，canvas `976×2176` 在 rect 327×729 内，比例 0.4486 vs 0.4485 一致未压扁（截图 14） |
| 23 | 收尾：任务收口、设备还原、关 Edge、原生窗口取证 | 通过：任务 `task_7ce1ed5947840ea6ca28a9b2` `state=done`（84 步）；设备回桌面、`accelerometer_rotation=1`/`user_rotation=0` 复原、锁屏后 `mWakefulness=Dozing`、`screen_on=false`/`screen_locked=true`；`stay_on_while_plugged_in=0` 与基线一致；Edge 进程 0（`msedgewebview2` 为 Farm 的 WebView2 宿主，保留）；原生截屏记录 Farm 窗口与小窗（截图 16） |

## 结论

- `v2026.12.4` 正式版在 Windows 11（build 26100.10248）上：替换安装、交互会话启动、版本/状态/更新检查接口、依赖与设备发现、设备列表 / 任务记录 / API / AI 集成 / 依赖 / 关于页渲染、局域网 ADB 开关、WS 出画、触控下传、WebRTC 出画、自动化 observe/act、ADB 重启后保持授权、小窗打开、设备还原，全部通过；与 12-10 相比无功能回退。
- 本轮无新增缺陷，不新建 issue、不追加评论。
- 昨日两条功能提交（`6ac6a7d` 小窗旋转适配、`a9f6a5c` 手机端窄屏重排）属 `v2026.12.9` 未发布内容，不在本轮测试包内，需发版后用对应包复测。

## 观察项与未执行

- **包内无功能改动**：本轮仅 `9c3bc78`（测试记录）一条文档提交，`v2026.12.9` 尚未发布，因此按同包回归执行；设备方向相关的 12-09 修复无法在本包验证。
- **OCR 服务在 Windows 上不可用（环境项）**：`observe` 的 `automation.observe.stage` 报 `所有 OCR 服务均不可用`（`127.0.0.1:8032`、`127.0.0.1:8031`、`10.0.0.11:8000` 均拒连），随后降级为纯 Accessibility 感知，`formats=ref,ocr` 仍返回 57 行；与 12-08/12-10 一致。
- **秒表运行中 `observe` 返回 502 `fetch ui xml: invalid UI XML`**：设备画面持续动画时 `uiautomator dump` 无法进入 idle，暂停/离开动画页后恢复；符合避坑指南既有条目，不是接口故障。
- **投屏 canvas 尺寸随会话变化**：`448×1024`（scrcpy 默认 `max_size=1024`）、`976×2176`（带画质参数）、`2400×1072`（设备横屏，相册）。三种尺寸均正常出帧，不算缺陷。
- **`keyevent` 操作只接受具名按键**：`keyevent 224` 返回 `invalid_params: invalid keyevent name "224"`，唤醒需用 `adb shell input keyevent KEYCODE_WAKEUP`。
- **`POST /api/automation/tasks/{id}/finish` 需要 JSON 体与 `serial`**：不带体返回 `invalid_request: EOF`，正确调用为 `?serial=…` + `{"outcome":"done","summary":"…"}`。
- 未执行：USB 转换真机路径（虚机无 USB 直通）、应用内更新（guest 内 GitHub 不可达）、beta 通道隔离、长时间稳定性、多设备群控。
