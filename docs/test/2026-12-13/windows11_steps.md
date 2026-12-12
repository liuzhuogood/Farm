# Windows 11 测试记录（2026-12-13）

## 范围

上一轮 Windows 11 测试为 2026-12-11（`main` `4d2931b`，证据 `docs/test/2026-12-11/`）。本轮基线 `main` = `origin/main` = `23dfd7f`（`git pull --ff-only` 后一致）。

- **当日变动**：12-11 00:00 至本轮开工的 4 个提交（`b14d412`、`122f591`、`b66968e`、`23dfd7f`）全部是测试记录（macmini / S12），非 docs 路径改动数为 0，即**没有运行时功能变动可测**，按同包替换安装复测执行。
- **工作区保护**：开工时工作区有 2 个未提交的开发改动 `desktop/src/links.rs`（小窗 `player_fit_size` 改按占屏比例换算）与 `frontend/src/components/player/FloatingPlayer.vue`（12-12 22:07~22:12 修改）。二者属未发布开发内容、不在 `v2026.12.4` 包内，本轮**未纳入测试、未提交、未改动**，测试提交只暂存 `docs/test/2026-12-13/` 与避坑指南。
- **发布状态**：`VERSION` = `v2026.12.9`，`docs/versions/v2026.12.9-feature/tasks.md`「发布」段仍有 2 项未完成；`releases/latest` 仍为 `v2026.12.4`（2026-12-04T16:05:01Z）。Windows GUI 包由 CI 的 MSVC 工具链产出，开发机无法交叉编译，故本轮做 `v2026.12.4` 正式版的同包复测。
- 测试包：`farm-windows-gui-amd64.exe` 44,775,936 字节，SHA-256 `9da03c9e7eac3bb6d1dcaf8eea43448c6de4fe5b9874caf55e0d1a3ac01afa00`（与 Release digest 一致）。
- 测试机：`WIN11TEST`（VMware 虚机，宿主 `10.0.0.12` 上 `vmrun list` 确认在运行），Windows 11 企业版评估版 LTSC，build 26100（`cmd /c ver` → `10.0.26100.10251`，上一轮为 10248），交互会话用户 `test`。
- 网络：`10.0.0.119` 仍不可达（宿主雷雳以太网缺失，虚机走 `nat/vmnet8`），guest `192.168.244.130`，开发机经 `ssh -J liuzhuo@10.0.0.12` 访问，HTTP 隧道 `-L 21989:127.0.0.1:1989`、CDP 隧道 `-L 19222:127.0.0.1:9222`。
- 浏览器：Edge 159.0.4402.55（`--remote-debugging-port=9222 --remote-allow-origins=* --user-data-dir=C:\Users\test\edge-1213 --disable-features=CalculateNativeWinOcclusion --app=http://127.0.0.1:1989/`，由 `LogonType Interactive` 计划任务 `W11Edge1213` 在登录会话启动），视口 1034×770，`document.visibilityState=visible`。
- Android 设备：Redmi M2004J7AC（atom），Android 12 / SDK 31，WiFi ADB `10.0.0.30:5555`（100% 电量、`auto_reconnect=true`）。

## 执行步骤与结果

| # | 步骤 | 结果 |
| --- | --- | --- |
| 1 | `git pull --ff-only` 核对分支、`VERSION`、版本任务与工作区改动 | 通过：`HEAD`=`origin/main`=`23dfd7f`，无需更新；确认 2 个未提交开发改动，按保护处理 |
| 2 | 宿主 `vmrun list` 与 guest 地址确认 | 通过：虚机在运行；`vmnet8` lease 显示 `WIN11TEST` → `192.168.244.130`，跳板 SSH 连通 |
| 3 | 开发机从 Releases 下载 `farm-windows-gui-amd64.exe`，`shasum -a 256` 比对 | 通过：`9da03c9e…afa00`，44,775,936 字节（首次 `curl: (18)` 断流，`-C -` 续传成功） |
| 4 | `scp` 至 `C:\Users\test\w11-1213\`，测试机 `Get-FileHash` 复核 | 通过：`9DA03C9E…3AC01AFA00`，长度一致 |
| 5 | 替换安装：结束残留 Farm 进程（`Farm` 5148 / `farm` 6756 为 12-12 遗留，先停）、备份旧包、覆盖 `桌面\Farm.exe` | 通过：安装后 44,775,936 字节、mtime `12/13/2026 00:03:11`；备份 `Farm-prev1212.exe.bak`（mtime 12/12 00:01:37）摘要相同 |
| 6 | 交互会话计划任务 `W11Launch1213` 启动桌面端（`-WindowStyle Hidden`） | 通过：`LastTaskResult=0`；Farm 4960 + runtime 6964，`127.0.0.1:1989` 监听，`desktop-ready-4960.json` 生成（pid 6964） |
| 7 | 接口矩阵（Bearer 令牌取最新 `desktop-ready-*.json`） | 通过：`/api/version/health` → `v2026.12.4`；`/api/version/status` `state=idle`；`/api/desktop/health` `ready`；`/api/version/check` `current=latest=v2026.12.4`、`has_update=false`、`channel=stable`、`update_method=app`；`/api/webrtc/poc` 404；`/`、`/tasks`、`/api`、`/ai-integration`、`/api/openapi.json`(351,454B)、`/api-docs.html`、`/fram.skill`(16,129B) 均 200 |
| 8 | 鉴权边界 | 通过：`/api/desktop/health` 无令牌 401、带令牌 200；`/api/devices`、`/api/adb/lan` 本机直连免令牌 200 |
| 9 | 依赖与设备发现 | 通过：内置 ADB 36.0.2（`…\dependencies\adb\adb.exe`，`effective.path` 一致）、scrcpy-server 内置「与 App 配套」、Python 来源 `system` 未配置（`未在 PATH 中找到 python`）；`/api/devices` → `10.0.0.30:5555` `state=device`、`auto_reconnect=true`；`/api/automation/devices` 文本「设备 "Redmi" · 在线」；`/api/adb/lan` → `{"enabled":false,"port":5555}` |
| 10 | 设备预处理：`KEYCODE_WAKEUP` → `mWakefulness=Awake`/`mScreenState=ON`，`monkey -p com.android.deskclock 1` 起时钟，`tap @514,255` 切秒表，`tap @539,2212` 启动计时 | 通过：`mCurrentFocus=com.android.deskclock/.DeskClockTabActivity`，动画画面可用于校验出帧 |
| 11 | 页面渲染（设备列表） | 通过：「Farm - 设备列表」，卡片显示 `Redmi`、`13°C / CPU 21° / 100%`、序列号 `10.0.0.30:5555`，视口 1034×770（截图 01） |
| 12 | 局域网 ADB 开关：设置 → 通用设置，CDP 真实鼠标点击两次 | 通过：`#lan-adb role=switch`，`aria-checked` `false→true→false`，每次与 `GET /api/adb/lan` 同步（`enabled:true` → `enabled:false`），两次均无 `[role=alert]`（截图 02、03、04） |
| 13 | 镜像页 WS 出画 | 通过：`/player?serial=…`，canvas `448×1024`（rect 282×645），1.2 s 两帧整图差异 181,659 像素（`total 181,890`），帧在流动（截图 05） |
| 14 | 镜像区点击下传（CDP 鼠标，设备坐标 996,136「更多设置」） | 通过：`mCurrentFocus` 由 `DeskClockTabActivity` 变为 `PopupWindow:b197356`，菜单「作息管理 / 生活早报 / 设置」弹出（截图 06） |
| 15 | WebRTC 出画（页面上下文 `RTCPeerConnection`，先建连再短轮询） | 通过：offer 200 `codec=h264 448×1024`、candidate `192.168.244.130:50023`（落在 `50000-50099`）；answer 200 `{"ok":true}`，`checking→connected`；t=30s `framesDecoded=51`、`bytesReceived=94,714`、`packetsLost=0`、探针 `readyState=4`/`currentTime=1.82` |
| 16 | 任务记录 / API / AI 集成页渲染 | 通过：`/tasks` 列出本轮「设备唤醒/打开时钟/切到秒表/启动秒表」与历史记录、`/api` 显示服务地址 `http://127.0.0.1:1989` 与三份文档入口、`/ai-integration` 渲染接入指引（截图 08、09、10） |
| 17 | 设置子页渲染（依赖 / 关于） | 通过：依赖页 scrcpy-server.jar 4.0、ADB 36.0.2（内置，可卸载）、Python（系统，未在 PATH）；关于页「当前版本 v2026.12.4」（截图 11、12） |
| 18 | 自动化 observe / act / check | 通过：`observe`（Home）200，`screen 1080x2400 · app: Home (com.miui.home)` 带 `@X,Y` 引用；`act` 依次完成 `monkey`/`tap`/`keyevent back`（各 1/1）；`check 智能助理` 命中 1/1（`tree:uiautomator`）；`check 时钟` 未命中为页面无该文本（预期 `check_not_matched`） |
| 19 | 任务生命周期接口 | 通过：`POST /api/automation/tasks?serial=…&title=…` → 201 `state=running`；`finish` 空正文 → 400 `{"code":"invalid_request","error":"EOF"}`；`finish` + `{"outcome":"done","summary":"…"}` → 200 `state=done`、summary 落库 |
| 20 | 侧边栏「重启 ADB 服务」（`POST /api/adb/restart`） | 通过：`{"ok":true}`；10 次 ×9 s 轮询 `/api/devices` **全部** `state=device`、`auto_reconnect=true`；日志 `00:07:59 scrcpy server 进程退出 exit status 255` → `00:08:02 免推启动失败（device not found）` → `00:08:08 startSession 就绪耗时=1.162s 976x2176` |
| 21 | ADB 重启后 WS 复测 | 通过：新会话 canvas `976×2176`（rect 289×645），两帧差异 1,421 像素（秒表页仅数字跳动），截图非黑占比 100%（截图 13） |
| 22 | 小窗（浮动播放器）打开 | 通过：设备卡片 rect 260,61 270×508 中心点击后浮出小窗，canvas `976×2176` 在 327×730 容器内，源比例 0.4485 vs 容器 0.4479（未被压扁），出帧后两帧差异 238,361 像素（截图 14） |
| 23 | 原生窗口取证（交互会话 `LogonType Interactive` 计划任务截屏） | 通过：Farm 桌面窗口 + 小窗（秒表 09:23.62）同在，任务栏时钟 12/13 0:14（截图 16） |
| 24 | 收尾：设备还原、关 Edge、桌面端留存 | 通过：`accelerometer_rotation=1`/`user_rotation=0`/`stay_on_while_plugged_in=0` 与基线一致；`KEYCODE_SLEEP` 后 `mWakefulness=Asleep`，`/api/devices` `screen_on=false`、`screen_locked=true`；Edge 进程 0，Farm 4960+6964 继续运行、`1989` 仍监听（`msedgewebview2` 为 Farm 的 WebView2 宿主，保留） |

## 结论

- `v2026.12.4` 正式版在 Windows 11（build 26100.10251）上：替换安装、交互会话启动、版本/状态/更新检查与鉴权边界、依赖与设备发现、设备列表 / 任务记录 / API / AI 集成 / 依赖 / 关于页渲染、局域网 ADB 开关、WS 出画、触控下传、WebRTC 出画（两轮，端口 50023 / 50074 均落在 `50000-50099`）、自动化 observe/act/check、任务生命周期接口、ADB 重启后保持出画与授权、小窗打开、原生窗口、设备还原，**全部通过**；与 12-11 相比无功能回退。
- 本轮无新增缺陷，不新建 issue、不追加评论。
- 未发布内容（`v2026.12.9` 的手机端适配与小窗旋转修复、以及工作区 2 个未提交改动）不在本轮包内，需发版后复测。

## 观察项与未执行

- **秒表暂停后仍拿不到 UI XML**：`tap` 暂停秒表后 `observe`/`check` 仍返回 502 `fetch ui xml: invalid UI XML`，`keyevent back` 离开秒表页回桌面后立即恢复（`observe` 200、`check 智能助理` 命中）。已补进避坑指南；不判为自动化接口故障。
- **小窗截图要等真实出帧**：小窗 canvas 几何尺寸稳定后仍可能长时间显示「连接中…」占位，首轮 `windows11_14` 拍到的就是该占位；改成先按帧差确认出帧（本轮 238,361 像素）再截屏。
- **WebRTC 首轮零 RTP 的等待窗口**：首轮 t=0~25 s 只有 `candidate-pair` 少量字节，t=30 s 才 `framesDecoded` 跃到 51；第二轮更快（t=5 s 即 49 帧）。10 s 内零帧不能判失败。
- **浏览器不接受设备 SPS `profile=64000a`**：服务端日志 `[webrtc] 浏览器不接受设备 profile 64000a，SDP 声明 42e01f`，属既有归一化行为，出画正常。
- **Companion 无障碍未启用**：`[Companion] snapshot … companion accessibility service is not enabled` 后回落 `uiautomator`，`[UIXML] snapshot … xml_bytes=18544` 正常返回，属环境项。
- **关 Edge 只能按进程名 `msedge`**：`msedgewebview2` 同时是 Farm 桌面端 UI 的 WebView2 宿主，一起结束会让 Farm 窗口变白。
- 未执行：USB 转换真机路径（虚机无 USB 直通）、应用内更新（guest 内 GitHub 不可达）、beta 通道隔离、长时间稳定性、多设备群控、设备旋转后的横屏小窗（该修复未发布）。
