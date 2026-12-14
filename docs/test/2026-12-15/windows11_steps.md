# Windows 11 测试记录（2026-12-15）

## 范围

上一轮 Windows 11 测试为 2026-12-13（`main` `83a51aa`，证据 `docs/test/2026-12-13/`；12-14 同目录另有未提交的 `windows11_*.png` 残留，本轮按未跟踪内容保护，未改动、未暂存）。本轮基线 `main` = `origin/main` = `b9e546a`（`git fetch` 后一致，无需 `pull`）。

- **当日变动**：12-14 00:00 至本轮开工只有 1 个提交 `b9e546a`（S12 测试记录，docs-only），非 docs 路径改动数为 0，即**没有运行时功能变动可测**，按同包替换安装复测执行。
- **工作区保护**：开工时仍有 2 个未提交的开发改动 `desktop/src/links.rs`（小窗 `player_fit_size` 按占屏比例换算）与 `frontend/src/components/player/FloatingPlayer.vue`。二者属未发布开发内容、不在 `v2026.12.4` 包内，本轮**未纳入测试、未提交、未改动**；测试提交只暂存 `docs/test/2026-12-15/` 与避坑指南。
- **发布状态**：`VERSION` = `v2026.12.9`，`docs/versions/v2026.12.9-feature/tasks.md`「发布」段仍有 2 项未完成（打标签触发 CI、正式包移动端复测）；`releases/latest` 仍为 `v2026.12.4`（2026-12-04T16:05:01Z）。Windows GUI 包由 CI 的 MSVC 工具链产出，开发机无法交叉编译，故本轮做 `v2026.12.4` 正式版的同包复测。
- 测试包：`farm-windows-gui-amd64.exe` 44,775,936 字节，SHA-256 `9da03c9e7eac3bb6d1dcaf8eea43448c6de4fe5b9874caf55e0d1a3ac01afa00`（下载、上传、安装后三处与 Release digest 一致）。
- 测试机：`WIN11TEST`（VMware 虚机，宿主 `10.0.0.12` 上 `vmrun list` 确认在运行），Windows 11 企业版评估版 LTSC，build 26100（`cmd /c ver` → `10.0.26100.10251`），交互会话用户 `test`。
- 网络：`10.0.0.119` 仍不可达（宿主雷雳以太网缺失，虚机走 `nat/vmnet8`），guest `192.168.244.130`，开发机经 `ssh -J liuzhuo@10.0.0.12` 访问，HTTP 隧道 `-L 21989:127.0.0.1:1989`、CDP 隧道 `-L 19222:127.0.0.1:9222`。
- 浏览器：Edge 159.0.4402.55（沿用 12-14 启动的 `--remote-debugging-port=9222 --remote-allow-origins=* --app` 窗口，未重启进程；`Page.navigate` 切换页面），视口 1034×770，`document.visibilityState=visible`。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / SDK 31，WiFi ADB `10.0.0.30:5555`（100% 电量、`auto_reconnect=true`）。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | 核对分支、`VERSION`、版本任务、工作区改动与 Release | 通过：`HEAD`=`origin/main`=`b9e546a`；`VERSION=v2026.12.9` 发布段剩 2 项；确认 2 个未提交开发改动按保护处理；`releases/latest=v2026.12.4` |
| 2 | 宿主 `vmrun list`、vmnet8 lease、跳板 SSH | 通过：虚机在运行；lease `WIN11TEST` → `192.168.244.130`；`ssh -J` 连通，`build 26100.10251` |
| 3 | 开发机从 Releases 下载 `farm-windows-gui-amd64.exe`，`shasum -a 256` | 通过：`9da03c9e…afa00`，44,775,936 字节 |
| 4 | `scp` 至 `C:\Users\test\w11-1215\`，测试机 `Get-FileHash` 复核 | 通过：`9DA03C9E…3AC01AFA00`，长度一致 |
| 5 | 替换安装：结束 12-14 遗留进程（Farm 9536 / farm 4552）、备份旧包、覆盖 `桌面\Farm.exe` | 通过：安装后 44,775,936 字节、mtime `12/15/2026 0:02:58`、摘要一致；备份 `Farm-prev1214.exe.bak`（mtime 12/14 00:01:15，同长度） |
| 6 | 交互会话计划任务 `W11Launch1215` 启动桌面端 | 通过：`LastTaskResult=267009`（运行中）；Farm 948 + farm 6692，`127.0.0.1:1989` 监听，`desktop-ready-948.json` 生成（pid 6692） |
| 7 | 接口矩阵（Bearer 令牌取最新 `desktop-ready-*.json`） | 通过：`/api/version/health` → `v2026.12.4`；`/api/version/status` `state=idle`；`/api/desktop/health` `ready`；`/api/webrtc/poc` 404；`/`、`/tasks`、`/api`、`/ai-integrations`、`/api/openapi.json`(351,454B)、`/api-docs.html`(20,122B)、`/fram.skill`(16,129B) 均 200 |
| 8 | 鉴权边界 | 通过：`/api/desktop/health` 无令牌 401、带令牌 200；`/api/devices`、`/api/adb/lan` 本机直连免令牌 200 |
| 9 | 依赖与设备发现 | 通过：内置 ADB 36.0.2（`…\dependencies\adb\adb.exe`，`Android Debug Bridge version 1.0.41`）、scrcpy-server 内置「与 App 配套」、Python 来源 `system` 未配置；`/api/devices` → `10.0.0.30:5555` `state=device`、`auto_reconnect=true`；`/api/automation/devices` 文本「设备 "Redmi" · 在线」；`/api/adb/lan` → `{"enabled":false,"port":5555}` |
| 10 | 设备预处理：`KEYCODE_WAKEUP` → 上滑解锁 → `stay_on_while_plugged_in=3` → `monkey -p com.android.deskclock 1` → `tap @514,255`（秒表）→ `tap @539,2230`（启动） | 通过：`observe` 显示 `button "秒表" @514,255 selected`；秒表计时画面用于帧差与 WebRTC 校验 |
| 11 | 页面渲染（设备列表） | 通过：「Farm - 设备列表」，卡片显示 `Redmi`、`13°C / CPU 22° / 100%`、序列号 `10.0.0.30:5555`，视口 1034×770（截图 01） |
| 12 | 局域网 ADB 开关：设置 → 通用设置，CDP 真实鼠标点击两次 | 通过：`#lan-adb role=switch`，`aria-checked` `false→true→false`，每次与 `GET /api/adb/lan` 同步（`enabled:true` → `enabled:false`），两次均无 `[role=alert]`（截图 02、03、04） |
| 13 | 镜像页 WS 出画 | 通过：`/player?serial=…`，canvas `448×1024`（rect 282×645），两帧整图差异 1,927 / 2,254 像素（`total 458,752`），非黑占比 99.3%（截图 05） |
| 14 | 镜像区点击下传（CDP 鼠标，设备坐标 996,136「更多设置」） | 通过：设备弹出菜单「作息管理 / 生活早报 / 设置」（截图 06） |
| 15 | WebRTC 出画（页面上下文 `RTCPeerConnection`） | 通过：第 1 次 offer 30 s 超时（`ICE 候选收集超时`，瞬态），同参数重试 0.7 s 成功；offer `codec=h264 448×1024`、candidate 1 个；answer 200 `{"ok":true}`；`connecting→connected`；t=16 s `framesDecoded=57`、`bytesReceived=108,506`、`packetsLost=0`，探针 `readyState=4`/`currentTime=3.07`（截图 07） |
| 16 | 任务记录 / API / AI 集成 / 依赖 / 关于页渲染 | 通过：`/tasks` 列出本轮任务与 75 条历史、`/api` 显示服务地址 `http://127.0.0.1:1989`、`/ai-integration` 渲染接入指引、依赖页 ADB 1.0.41 + scrcpy-server 4.0、关于页「当前版本 v2026.12.4」（截图 08、09、10、11、12） |
| 17 | 自动化 observe / act / check | 通过：`observe`（Home）200，`screen 1080x2400 · app: Home (com.miui.home)` 带 `@X,Y`；`act` `tap @540,1200` / `swipe @540,1600 @540,900 260` / `keyevent home` 各 1/1；`check 智能助理` 命中 1/1（`tree:uiautomator`）；`check zzz不存在文本` 未命中为预期（`check_not_matched`） |
| 18 | 任务生命周期接口 | 通过：`POST /api/automation/tasks` → 201 `state=running`；`finish` 空正文 → 400 `{"code":"invalid_request","error":"EOF"}`；`finish` + `{"outcome":"done","summary":"…"}` → 200 `state=done`、summary 落库；单条与列表查询 200 |
| 19 | 侧边栏「重启 ADB 服务」（`POST /api/adb/restart`） | 通过：`{"ok":true}`；10 次 ×9 s 轮询 `/api/devices` **全部** `state=device`、`auto_reconnect=true` |
| 20 | ADB 重启后 WS 复测 | 通过：新会话 canvas `976×2176`（rect 289×645），两帧差异 12,252 / 11,950 像素，截图非黑占比 99.4%（截图 13） |
| 21 | 小窗（浮动播放器）打开 | 通过：设备卡片 rect 348,20 327×729，点击后浮出小窗，canvas `976×2176` 在 327×729 容器内，秒表 00:31.77 实时出帧（截图 14） |
| 22 | 原生窗口取证（交互会话 `LogonType Interactive` 计划任务截屏） | 通过：Farm 桌面窗口最大化 + 设备列表内实时镜像 00:58.43，任务栏时钟 12/15 0:20（截图 16） |
| 23 | 收尾：设备还原、关 Edge、桌面端留存 | 通过：`force-stop` 时钟应用、`stay_on_while_plugged_in=0`、`accelerometer_rotation=1`/`user_rotation=0` 与基线一致；`KEYCODE_SLEEP` 后 `screen_on=false`、`locked=true`；Edge 进程 9→0，Farm 948+6692 继续运行、`1989` 仍监听、安装包摘要未变 |

## 结论

- `v2026.12.4` 正式版在 Windows 11（build 26100.10251）上：替换安装、交互会话启动、版本/状态与鉴权边界、依赖与设备发现、设备列表 / 任务记录 / API / AI 集成 / 依赖 / 关于页渲染、局域网 ADB 开关、WS 出画、镜像点击下传、WebRTC 出画、自动化 observe/act/check、任务生命周期接口、ADB 重启后保持出画与授权、小窗打开、原生窗口、设备还原，**全部通过**；与 12-13 相比无功能回退。
- 本轮无新增缺陷，不新建 issue、不追加评论。
- 未发布内容（`v2026.12.9` 的手机端适配与小窗旋转修复、以及工作区 2 个未提交改动）不在本轮包内，需发版后复测。

## 观察项与未执行

- **`/api/version/check` 本轮失败属环境**：返回 `lookup api.github.com: no such host`；guest `Resolve-DnsName api.github.com / github.com / www.baidu.com` 全部超时，DNS 服务器为 `192.168.244.2`（vmnet8 NAT），即虚机整体 DNS 转发不可用。接口按约定返回 `current_version` + `error`，服务未崩，不判为版本检查回归；12-13 同环境该项曾通过，属宿主/虚机网络变化。
- **动画期间自动化会整体超时**：秒表计时时 `observe` 返回 502 `fetch ui xml: uiautomator dump: context deadline exceeded`，`act` 侧表现为 `automation_cancelled: "context deadline exceeded"`（连 `keyevent back` 也失败）。停表（暂停 + 重置）后 3 秒内恢复 200。已补进避坑指南。
- **首次 WebRTC offer 瞬态超时**：第 1 次 offer 在 30 s 后返回 `ICE 候选收集超时`，日志见 `ice WARNING … the agent is closed`；同参数重试 0.7 s 即成功，本轮出画指标正常。属可重试瞬态，10 秒内零帧仍不能判失败（沿用既有规则）。
- **`/api/v1/vision/check`（kind=text）依赖 OCR 服务**：Indra OCR（8032 拒连）与 macOCR（`10.0.0.11:8000` 超时）均不可用，接口返回 `check_failed`；文本判定本轮改用 `act` 的 `check` 子命令（uiautomator 树）。
- **虚机时钟漂移**：本轮中途 guest 时间由 ~22:2x 跳到 00:2x，`desktop.log` 前后时间戳错位约 2 小时；取样时以 `Get-Date` 校准，不据此判断日志缺失。已补进避坑指南。
- **`act` 里不要写管道**：`adb shell dumpsys power | grep …` 会被当作 `dumpsys` 参数（`Bad window command`），且 `dumpsys power` 上千行 wake-lock 历史会淹没结果；熄屏判断用 `/api/devices` 的 `screen_on`/`screen_locked`。
- **浏览器不接受设备 SPS `profile=64000a`**：服务端日志 `[webrtc] 浏览器不接受设备 profile 64000a，SDP 声明 42e01f`，属既有归一化行为，出画正常。
- **Companion 无障碍未启用**：`[Companion] … companion accessibility service is not enabled` 后回落 `uiautomator`，观测正常，属环境项。
- 未执行：USB 转换真机路径（虚机无 USB 直通）、应用内更新（guest 内 GitHub 不可达）、beta 通道隔离、长时间稳定性、多设备群控、设备旋转后的横屏小窗（该修复未发布）。
