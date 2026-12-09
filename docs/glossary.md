# 项目术语字典(Glossary)

统一人与 AI 的表达:口语说法 → 项目内精确指代(路由 / 文件 / 接口 / 概念)。

## 使用规则

1. 用户说法命中"别名"列任一词,按同行"指向"理解,直接执行,不再确认。
2. 字典未覆盖、或一个说法对应多个条目的,先与用户确认指代再动手。
3. 方案、提交说明等输出优先使用"术语"列标准词。
4. 新增路由、大面板或核心功能时,在同一改动中登记本字典;重命名先改字典再改代码。

## 页面与路由

| 术语 | 别名(口语) | 指向 |
|---|---|---|
| 设备列表页 | 首页、主页、设备页 | 路由 `/` · `frontend/src/views/HomeView.vue` |
| 投屏详情页 | 投屏页、投屏操控页、播放器页、控制页 | 路由 `/player?serial=<序列号>` · `frontend/src/views/PlayerView.vue` |
| 投屏小窗 | 小窗、画中画小窗、画中画、画中画微窗 | 设备详情页顶部「打开小窗」按钮打开的投屏小窗；小窗“更多”菜单提供「设备详情」入口。桌面端为系统级独立原生小窗（路由 `/player?serial=<序列号>&embedded=1`，由 `desktop/src/links.rs` 的 `open_device_window` 创建），Web 端为内嵌可拖拽浮动小窗（`frontend/src/components/player/FloatingPlayer.vue`，浮窗列表由 `frontend/src/composables/useFloatingPlayers.ts` 在首页与详情页共享） |
| 大屏监控页 | 大屏、监控墙、dashboard | 路由 `/dashboard` · `frontend/src/views/DashboardView.vue` |
| 文件管理页 | 文件页、文件管理器 | 路由 `/files?serial=<序列号>` · `frontend/src/views/FilesView.vue`;亦内嵌于投屏详情页抽屉(`DevicePlayer.vue`,embedded) |
| 任务记录页 | 任务记录、所有任务、任务历史 | 路由 `/tasks` · `frontend/src/views/TaskRecordsView.vue`；汇总所有设备任务，详情按任务懒加载 |
| API 页 | API、接口入口、接口文档入口 | 路由 `/api` · `frontend/src/views/ApiView.vue`；汇总自动化接口、全量接口、OpenAPI 与常用调用 |
| 依赖管理 | 依赖页、依赖面板 | 路由 `/settings/dependencies` · `frontend/src/views/settings/DependencySettingsView.vue`；修改后自动保存并生效，首次进入显示骨架屏 |
| AI 集成页 | 与 AI 集成、AI 集成、接入指南 | 路由 `/ai-integration` · `frontend/src/views/AiIntegrationView.vue` |
| MCP 接入 | MCP 安装、MCP 卸载、MCP 配置 | AI 集成页内 `frontend/src/components/ai-integration/McpPanel.vue`；后端 `internal/mcpconfig`，接口 `/api/ai-integrations/mcp` |
| 技能详情页 | 技能详情、技能二级页面 | 路由 `/ai-integration/skills/:id` · `frontend/src/views/SkillDetailView.vue` |
| 手机客户端 | Flutter 手机端、移动 App | `mobile/`；Flutter Android/iOS 客户端，原生设备列表并以 WebView 打开现有投屏详情页 |
| 全量接口文档 | 全量 API 文档、接口文档 | 静态页 `/api-docs.html` · 完整 OpenAPI 3.1.0 接口规范页，源文件 `/api/openapi.json` |
| 自动化接口文档 | 自动化 API 文档、自动化文档 | 静态页 `/fram.skill` · 自动化专用核心接口规范页，源文件 `/api/openapi-automation.json`，配置位于 `configs/automation-apis.json`；技能执行前必须读取的权威接口契约，地址由 `GET /api/ai-integrations` 的 `contractUrl` 返回 |
| 自动化接口契约 | 接口契约、技能契约、契约地址 | `/fram.skill` · 技能包 `SKILL.md` 声明的唯一接口来源；公布 `/api/automation/devices`、`observe`、`act`、调用日志、最后帧图片流和产物目录下载，技能不再读取完整 OpenAPI |
| AI 设备列表 | 自动化设备列表、自然语言设备列表 | `GET /api/automation/devices` · 纯文本，一行一台在线设备（标识名、serial、状态）；原 `/api/devices` JSON 接口保留不变 |
| 统一自动化操作 | 自动化操作接口、act | `POST /api/automation/act` · 设备由 `serial` 查询参数指定，必填 `title` 由 AI 生成完整任务标题，`task_id` 跨批次归入明确开始和结束的任务并在日志中返回，请求正文为“操作 参数”，请求与响应使用格式化文本；支持 tap、keyevent、sendkey、set-copy（设置手机剪贴板）、copy（复制手机选中文字）、paste（粘贴手机剪贴板）、clear（清空当前聚焦输入框）、swipe、check（默认 observe 的页面文字包含检查）、wait（按同样文字范围条件等待）、sleep（固定延时）、adb（ADB 子命令）、mkdir（设备产物根目录下的相对目录）、screenshot（同最后帧接口取帧，原 JPEG/PNG 保留格式到设备目录）、record（1..30 秒无音频 MP4 到设备相对目录）、rm（删除设备产物根内指定相对文件或目录）；支持多行按序执行，失败立即停止；点击滑动直接传 `@X,Y` 屏幕像素坐标 |

## 界面区域与面板

| 术语 | 别名 | 指向 |
|---|---|---|
| 设备卡片 | 卡片 | `frontend/src/components/device/DeviceCard.vue` |
| macOS 托盘图标 | 菜单栏图标、状态栏图标、托盘 | `desktop/src/menu.rs` 的 `main-tray`；macOS 使用独立 `desktop/icons/tray-white.png`，纯白图形、透明背景，无包围外框；保留原有托盘菜单和点击行为 |
| 桌面原生菜单栏 | 菜单栏、文件编辑菜单、窗口菜单 | `desktop/src/menu.rs` 的 `install_app_menu`；仅 macOS 安装原生主菜单（Farm、编辑、视图、窗口），Windows/Linux 不安装菜单栏，仅保留系统托盘菜单 |
| 左侧菜单 | 侧边菜单、侧栏、主导航、菜单栏 | `frontend/src/components/layout/AppSidebar.vue`；主导航设备列表 / 任务记录 / AI 集成 / API，底部设置可展开；可收起并持久化宽度状态 |
| 手机端底部标签栏 | 底部标签栏、手机导航、底部导航、手机底栏 | `frontend/src/components/layout/MobileTabBar.vue`；视口宽度 <768px 时不渲染左侧菜单，改用底部设备 / 任务 / AI / API / 设置五格，含安全区；桌面与 ≥768px 横屏仍用左侧菜单 |
| 手机端断点 | 移动端断点、手机端判定 | `frontend/src/composables/useIsMobile.ts`；`MOBILE_MAX_WIDTH = 767`，与 Tailwind `md` 一致；页面据此切换单列 / 底部浮层等手机端布局 |
| 手机端设置标签 | 设置二级标签、设置横向标签 | `frontend/src/components/system/SettingsPage.vue` 内的横向标签条（通用 / 服务 / 依赖 / 反馈 / 关于），仅手机端显示，替代左侧菜单中的设置分组 |
| 底部抽屉浮层 | 手机端抽屉、底部抽屉、面板浮层 | `frontend/src/components/layout/SplitLayout.vue` 在 ≤820px 时把右侧面板改为底部浮层 `min(56vh,560px)`，投屏画面保持满高；投屏详情页的任务、文件、检查、终端、设置等面板共用 |
| 顶栏 | header、顶部导航 | `frontend/src/components/layout/AppHeader.vue`；仅投屏、文件、大屏等非主菜单页面保留；首页、任务记录、AI 集成、API 与设置页不再显示顶部操作栏 |
| 小窗顶栏 | 小窗工具条、投屏工具栏、收边条、指示灯 | `frontend/src/components/player/DevicePlayer.vue` 内的工具栏；小窗默认收起，顶部把手（含连接指示灯）仅在指针进入窗口顶部 24px 热区时出现，平时完全隐藏以免遮挡画面，悬停或点击把手时展开工具条，顶部其余区域不唤出；展开后移出工具条延时收起，使用菜单期间保持展开；恢复小窗快捷键或菜单“视图 → 恢复所有小窗”保留 |
| 小窗窗口设置 | 透明度菜单、鼠标穿透菜单、窗口效果 | `frontend/src/components/player/WindowEffectsPanel.vue`；原生小窗的透明度、鼠标穿透与恢复，在“更多”菜单内就地展开，菜单本身即操作层，不再嵌套小图标触发器 |
| 主窗口窗口设置 | 主窗口透明度菜单、主窗口效果 | macOS 原生菜单栏“窗口”菜单 · `desktop/src/menu.rs` 与 `desktop/src/main_window.rs`；主窗口置顶、无边框、透明度调节、鼠标穿透与恢复默认；置顶/无边框/穿透收进“窗口效果”二级菜单、透明度收进“透明度”二级菜单，顶栏不再显示这些控件（前端控件组件已移除） |
| 原生菜单设备列表 | 菜单设备列表、视图设备列表 | macOS 原生菜单栏“视图 → 设备列表”二级菜单；每 5 秒刷新 `GET /api/devices`（3 秒超时），仅列出 `state == "device"` 的在线设备，点击直接打开该设备投屏小窗（`desktop/src/menu_devices.rs`、`desktop/src/links.rs` 的 `open_device_window_internal`） |
| ADB 服务重启 | 重启 ADB、ADB 重启服务 | macOS 原生菜单栏“视图 → 重启 ADB 服务”与全平台托盘菜单同名项；桌面端调用 `POST /api/adb/restart`，后端 `internal/device` 的 `RestartADB` 依次执行 `adb kill-server`、`adb start-server`（`desktop/src/menu.rs`） |
| 无边框 | 隐藏系统标题栏 | 原生投屏小窗默认无系统边框；窗口、设置与菜单中的切换入口已移除。小窗工具栏为半透明覆盖层，显隐不改变视频尺寸；主窗口保持原有系统标题栏覆盖外观 |
| 投屏设置 | 播放器设置 | 设置 → 通用设置内 `frontend/src/components/system/PlayerSettingsContent.vue` 保存默认配置;投屏详情页侧栏 `frontend/src/components/player/PlayerSettingsPanel.vue` 调整当前投屏 |
| 右侧抽屉 | 抽屉、侧栏、侧边栏 | 投屏详情页右侧自适应面板,默认展示设备任务，收纳检查器、文件管理、模板管理、ADB 终端(`frontend/src/components/player/DevicePlayer.vue`) |
| 设备任务面板 | 任务面板、任务情况、Pinky任务界面 | 投屏详情页默认右侧 `frontend/src/components/player/DeviceTasksPanel.vue`；小窗默认不展开，工具栏可打开；按当前serial展示完整任务、已提交步骤进度、指令与结果、错误、截图录像产物及结束摘要，不推算完整任务百分比 |
| 播放器检查器 | 检查器、取色器、放大镜 | 右侧抽屉内:取色坐标、像素放大镜、XML 树、XPath 与元素定位联动 |
| 检查模式 | 拾取模式、检查开关 | 检查器顶栏的显式开关,仅开启后拦截画面输入;打开面板默认可操控设备,完成取色、元素选择或 OCR 框选后自动退出 |
| ADB 终端 | Web Shell、交互式终端 | 右侧抽屉内 xterm.js 终端,真实 PTY 分配 |
| 空闲自动熄屏 | 熄屏设置、空闲熄屏、自动熄屏、不熄屏 | 系统设置 → 通用设置中的时间下拉，默认开启并等待 10 分钟；可选不熄屏、1、5、10、30 分钟。按设备计算，无投屏、ADB 终端、命令及设备操作达到所选时长后由后端自动熄屏，后台遥测、屏幕状态轮询、画面帧上传与视觉结果覆盖层不刷新空闲计时；`internal/idlescreen`，`GET/PUT /api/system/idle-screen` |
| 虚拟导航键 | 三大金刚键、底部虚拟键 | `frontend/src/components/player/VirtualNavBar.vue`；投屏画面下方的切换任务、主页、返回三键与“更多”入口，作为画面同列紧贴画面下沿，宽度跟随投屏画面而非页面空白区域；小窗与设备详情页共用该组件，按住空白处可拖动无边框小窗；由手机详情页“设置”面板中的“显示虚拟导航键”开关按设备单独控制（`farm.player.virtual-nav` 记录 serial→开关，不同设备互不影响，默认关闭） |
| 系统设置 | 设置、设置页、系统配置 | 路由 `/settings/general`、`/settings/service`、`/settings/dependencies`（`frontend/src/views/settings/`）；左侧菜单底部设置展开后进入，不再使用弹窗 |
| 局域网 ADB 转换 | ADB 转换、adb tcpip、5555 转换 | 设置 → 通用设置 → 设备与电源中的开关（`frontend/src/components/system/LanADBSettings.vue`）；开启后 USB 设备在线时自动执行 `adb -s <serial> tcpip 5555`，随每轮 `adb devices` 刷新判断，同一设备在线期间只转换一次；`internal/lanadb`、`internal/device/lan_adb.go`，`GET/PUT /api/adb/lan` |
| 更新设置 | 检查更新开关、自动更新开关 | 设置 → 通用设置 → 更新；`frontend/src/composables/useUpdateSettings.ts` 持久化“检查更新”“自动更新”，关闭检查更新时自动更新同步关闭 |
| 设置页底部操作 | 恢复所有小窗入口、重启 ADB 入口 | `frontend/src/components/layout/AppSidebar.vue`；恢复所有小窗仅桌面端可用（`restore_all_player_windows`），重启 ADB 调用 `POST /api/adb/restart` |
| 底部更新提示 | 新版本提示、版本提醒 | `frontend/src/components/updater/UpdateCenter.vue`；主窗口底部胶囊提示，点击打开统一更新弹窗，不再在首页顶栏展示更新标签 |
| 检查更新菜单 | 菜单检查更新、托盘检查更新 | macOS 主菜单 Farm 与托盘菜单同名项；`desktop/src/menu.rs` 通过 `check-update` 事件唤醒主窗口并打开更新弹窗 |
| 大屏磁贴 | 磁贴、tile | `frontend/src/components/dashboard/DashTile.vue` |
| 手机卡片视图 | 手机卡片、卡片视图、甲板、3D全息 | `frontend/src/components/home/HomePhoneView.vue` (`viewMode === 'deck'`)；首页卡片与手机两种视图之一，采用手机拟物卡片展示设备遥测（温度、电量）与当前运行应用，熄屏或锁屏时展示已锁定状态，不挂载实时投屏流；卡片按持久化拖动顺序靠左紧凑排列（8px 间隙），默认按 serial 排序；底部仅显示真实 serial/地址，不展示连接类型标志，点击卡片进入设备详情页，支持鼠标拉框批量框选 |
| 首页手机视图 | 手机视图、第三视图、手机样式视图、手机墙、首页多设备投屏、紧密设备墙 | `frontend/src/components/home/HomePhoneView.vue`；首页卡片与手机两种视图之一，以紧密设备墙规格挂载实时画面（同档位同宽同高，相邻横纵间距统一 8px，画面黑底 contain 等比居中黑边填充、不拉伸不裁图；首页为实时预览，左键拖动框选、单击打开小窗，直接操控在小窗/详情页进行），设备显隐由 iOS 悬浮底栏的编号小方块控制，支持页面全屏 |
| 手机视图统一格 | 统一格、同宽同高手机格子、紧密设备格 | `frontend/src/utils/phoneGrid.ts` 与 `frontend/src/components/home/HomePhoneView.vue`；首页手机视图在小/中/大/铺满各档位所使用的等宽等高规格与 2px 间隙体系，横屏、长屏与旋转均保持卡片尺寸恒定，视口内黑底等比 contain 居中显示 |
| iOS 悬浮底栏 | 悬浮底栏、底栏、操作栏、Dock栏、浮动药丸栏、控制中心、操作面板、批量操作面板、批量面板、右侧面板 | `frontend/src/components/home/HomeIosDockBar.vue`；首页底部居中悬浮 Liquid Glass 胶囊操作栏，整合操作、视图、设备（支持鼠标原生框选）与更多服务四组 iOS 浮动卡片 Sheet，支持最小化、设备编号区域紧凑展开、滚动框选；无遮罩、点击外部或操作手机保持展开，关闭按钮/胶囊切换/Esc 可收起；群控作为独立模式开关，系统导航指令及锁屏/解锁分段按钮作用于已选在线设备，取代原右侧固定操作侧栏（ActionPanel） |
| 首页在线设备展示 | 显示离线设备、显示离线、离线过滤 | `frontend/src/views/HomeView.vue` 与 `HomeIosDockBar.vue`；底栏“设备”卡提供“显示离线设备”开关，默认关闭，开启后首页卡片及编号区域显示保留的离线记录；偏好本地持久化，离线设备不能参与设备操作，连接记录与自动重连保留 |
| 设备编号小方块选择器 | 编号小方块、编号显隐、数字网格、设备矩阵 | `frontend/src/components/home/HomeIosDockBar.vue`（【设备】浮动卡片）；与卡片共用设备 Store 的全量 serial→编号映射（全量映射保留离线编号空位，区域只列在线设备）；拖动重排持久化后重新编号，选择身份仍为 serial；支持点选、拉框、Ctrl/Cmd 增量选择、全选/取消全选；隐藏编号用灰色虚线显示并可右键“显示”恢复 |
| 设备添加与发现 | 扫码配对、范围扫描、常态扫描 | `frontend/src/components/home/AddDeviceDialog.vue` 与 `internal/device/discovery.go`；入口为首页顶栏搜索框右侧“添加设备”按钮，原底部胶囊设备卡内的加号已移除；二维码按 Android 无线调试机制由电脑生成、手机扫码，弹窗打开预生成真实会话二维码，终止/过期清空；IP 起止各四段输入，真实网卡地址与掩码给出默认范围，最多8个范围/合计1024个地址/8个端口，原单范围API保留，持续扫描可停止、关闭对话框或租约断开后停止；`/api/device-discovery/*` |
| 首次安装指引 | 初始化指引、安装向导、首次打开 | `frontend/src/components/onboarding/OnboardingWizard.vue`；桌面端首次打开时弹出，按“安装 ADB → 安装 Python → 添加设备”三步初始化，复用 `/api/dependencies/*` 与 `AddDeviceDialog.vue`；完成后写入 localStorage 完成标记，提供“稍后设置”跳过 |
| 设备可见性 | 只显示已选、显示全部、隐藏、显示隐藏设备 | `useHomePhoneView.ts`；“只显示已选”为开关，实时跟随选择；取消选择隐藏卡片，再点编号同时选中并显示；选择范围不受卡片显隐限制，右键“隐藏/显示”写入本地持久偏好，“显示隐藏设备”恢复持久隐藏；删除仅移除手动设备条目，不删除手机数据，自动发现设备不开放删除 |
| 设备右键菜单 | 卡片右键、编号右键 | `DeviceContextMenu.vue`；卡片与底栏编号均按 serial 执行隐藏、手动条目删除、打开小窗、进入详情；离线设备不执行投屏，Mock 不派发真机操作 |
| 投屏连接方式 | 直连、中继、转发、P2P 还是转发、连接信息 | `frontend/src/scrcpy/connection.ts` 定三态：`forward`=WS 经服务端 TCP 转发、`direct`=WebRTC UDP 直连服务端、`relay`=经 TURN 中继；详情页工具栏常显两字徽标（`DevicePlayer.vue`），小窗与紧凑工具栏在“更多 → 连接信息”内就地展开（`PlayerMoreMenu.vue` + `ConnectionInfoPanel.vue`）。媒体端点始终是 Farm 服务，设备侧无 WebRTC 栈，因此不存在浏览器↔设备的真 P2P |
| 投屏音量 | 小窗声音、音量调节 | `frontend/src/components/player/AudioPanel.vue`（面板）、`AudioControl.vue`（工具栏弹出入口）与 `frontend/src/scrcpy/audio.ts`；调节本地播放增益并保留静音，不改变设备系统音量；“更多”菜单内的音量项点击后原地展开该面板 |
| 设备分组 | 分组、分组成员、按分组选中 | `frontend/src/composables/useDeviceGroups.ts` 与 `HomeIosDockBar.vue`；【设备】浮动卡片底部分组区可按当前选择新建分组、更新成员或删除，点分组直接选中其成员；【操作】卡片底部同样列出分组用于批量选择；分组只存 serial，保存在本机 `farm.device-groups`，选中时按当前可选设备过滤 |
| 技能市场 | 技能列表、APP 自动化技能 | `frontend/src/components/ai-integration/SkillMarket.vue` |
| 自动化技能文档面板 | 技能契约面板、技能文档卡片 | AI 集成页内 `frontend/src/components/ai-integration/SkillContractPanel.vue`；以 `/fram.skill` 为唯一权威来源，整合展示设备发现、任务生命周期、统一感知、多行文本动作协议与基础技能安装下载 |

## 核心概念

| 术语 | 别名 | 含义与指向 |
|---|---|---|
| 完整自动化任务 | task、任务执行、任务时间线 | `internal/automation/tasks*.go`；POST `/api/automation/tasks`开始、act通过`task_id`追加、POST `/api/automation/tasks/{task_id}/finish`结束；ID和serial为身份，title仅为标题；GET列表/详情供设备任务面板读取，MCP旧审计只读保留 |
| 序列号 serial | 设备号、设备 ID | ADB 设备序列号;路由与接口统一用 `serial` 参数定位设备 |
| 设备标识名 | 标识名、设备名称、设备别名 | 设备接口 `identifier`；服务端按非空持久化 `alias` → `brand` → `serial` 生成，右键设备/编号“修改标识名”经 PATCH `/api/devices/{serial}` 的 alias 保存；MCP 先按 serial，再按标识名忽略大小写匹配在线列表第一台，内部会话保存真实 serial；`phone_devices` 列出在线标识名及 serial |
| 模板 / 模板匹配 | 识图、找图、模板图 | 选区截图存为模板,交 Python 匹配服务执行;不参与投屏视频处理,见 `docs/python-matching-service.md` |
| 页面信息 | UI Package、uipage | 前台应用包名、Activity、焦点窗口、分辨率、DPI、旋转;接口 `/api/ui/page-info`,后端 `internal/uipage` |
| UI XML | XML 树、UI dump | UIAutomator XML 快照；接口 `/api/ui/xml`，后端 `internal/uixml`；自动化 observe 的 ref 优先使用已启用的 Farm Companion，失败回退 dump；单独 OCR 跳过树读取 |
| 设备助手 | Farm Companion、Companion、无障碍快通道 | 设备/编号右键“设备助手”，`DeviceCompanionDialog.vue`；`packages/android-companion`设备端只读无障碍服务，`internal/companion`通过ADB转发读取树；GET/POST `/api/devices/{serial}/companion`查询、安装/更新、启停；ready以独立心跳确认通信，当前树由observe采集；显式安装/启用后自动化优先使用，失败回退dump；当前非按任务自动启停 |
| OCR | 识文字、文字识别 | 接口 `POST /api/vision/ocr`；支持文件上传与设备截图，`auto` 按 Indra OCR → macOCR → PaddleOCR 串行降级，`parallel` 为独立的三引擎并发融合模式；见 `docs/system-config.md` |
| OCR 连续采样 | OCR 防抖、稳定识别 | `internal/ocr/detect.go`；设备请求的 `stabilization_ms=1..5000` 启用服务端连续截图，轮次启动间隔至少 50 ms、最多 101 轮；省略或 0 保持单次，上传文件不启用 |
| OCR 文本画 | 文字图片、text-art | 接口 `POST /api/vision/ocr-text-art`；按 OCR 文字框位置渲染纯文本布局，共用 OCR 引擎与采样规则，支持 JSON、multipart 和 query；JSON 返回 `samples`、`engines_used` 等识别信息，`Accept: text/plain` 返回文本画 |
| 设备总状态 | 总状态、设备状态 | 单轮设备状态、页面信息、最终帧图画面（投屏帧截图）、OCR、模板匹配；调用前尝试 ADB 唤醒解锁；截图取自投屏视频流最新帧(无投屏时该源失败)；接口 `GET /api/device-state/{serial}` |
| 投屏帧缓存 | 画面帧、visionframes | 浏览器解码后的投屏画面帧,前端经 `POST /api/vision/frame` 低频上传,后端按 serial 缓存最新一帧;后端 `internal/visionframes` |
| 总状态及决策 | AI 决策、状态决策 | 共用单轮采集并在服务端调用视觉 AI 模型进行决策建议；接口 `POST /api/device-state/{serial}/decision` |
| 通用操作技能 | 通用技能、my-scrcpy-common | `skills/my-scrcpy-common`；共享规则、Wiki 与通用操作脚本（观察、刷视频、返回、启动/重启应用、解锁屏幕） |
| 动作执行 | 拟人化注入、input 执行 | 两种模式:SDK 拟人化注入(贝塞尔曲线/落点微抖动)与 ADB Shell input 系统级穿透 |
| 投屏右键返回 | 右键返回、右键返回键 | `frontend/src/scrcpy/usePlayer.ts`；投屏画面右键点击发送一次完整返回键按下/抬起，复用工具条返回操作与群控同步；检查模式开启时由检查器接管，不向设备派发返回 |
| 投屏双击唤醒 | 双击点亮、双击唤醒、熄屏双击 | `frontend/src/scrcpy/usePlayer.ts` 与 `frontend/src/scrcpy/screenPower.ts`；设备已熄屏时在投屏画面双击（或双触）发送一次 `KEYCODE_WAKEUP` 点亮屏幕，不用电源键切换以免状态滞后时误熄屏；「唤醒后自动解锁」开关打开时随后注销锁屏；亮屏时双击仍是普通两次点击，熄屏提示徽标同步显示“双击画面可点亮” |
| 最新帧图片流接口 | 最新帧、最后帧、最新截图、投屏截图流 | 接口 `GET/POST /api/v1/vision/latest-frame?serial=...`、`GET/POST /api/devices/{serial}/latest-frame` 与 `GET/POST /api/device-state/{serial}/screenshot`；优先从服务端视频流提取最新解码帧并返回图片流，供所有视觉相关接口统一消费 |
| 设备截图保存 | screenshot、截图指令 | `POST /api/automation/act` 的 `screenshot 相对目录`；复用最后帧接口同一取帧来源及现有回退，保留原 JPEG/PNG 字节，按实际格式保存 `.jpg`/`.png`，不额外转 PNG，上限 20 MiB；产物保留在设备 `/sdcard/Farm/automation` 下。最后帧可能滞后，不能保证对应刚完成的操作，截图前先通过 observe/wait 确认业务状态 |
| 像素点取色接口 | 获取像素点、像素颜色接口、坐标取色 | 接口 `GET/POST /api/v1/vision/pixel`；支持归一化坐标(0~1)与绝对像素坐标，基于最新帧画面快速提取像素并返回详细颜色信息(RGB/RGBA/HEX) |
| 投屏拖拽安装 | 拖拽安装、APK 拖拽安装、投屏文件投放 | 投屏详情页与小窗投屏画面支持直接拖入文件；APK 文件弹出安装确认弹窗（支持保留数据覆盖、自动授权、允许降级），其他文件弹出保存到设备 Downloads 目录（`/storage/emulated/0/Download/`）确认弹窗 |
| 快手短视频技能 | 快手技能、快手极速版任务、观看视频模式 | `skills/kuaishou-short-video/SKILL.md`；红包守护、连续打卡白拿手机、连续签到的视频观看流程 |
| 群控 | 群控同步、同步操作、多机同步、同屏同步 | 操作任意一台手机（无需勾选为源）时，将点击、触控轨迹、按键与手势按归一化坐标同步至所有已勾选在线且可见的受控手机；首页协调页通过 BroadcastChannel 接收独立投屏页输入，每台目标只派发一次，后台 `/ws?control_only=1` 不订阅音视频；`frontend/src/composables/useGroupControl.ts` |

| 产物目录下载 | 下载目录接口、产物目录、产物下载 | `GET /api/automation/artifacts?serial=...&directory=<相对目录>` 返回指定设备 `/sdcard/Farm/automation` 下的 HTML 文件列表和下载 URL；`GET /api/automation/artifacts/download?serial=...&directory=...&file=...` 下载该设备目录内文件 |

## 后端模块速查(`internal/`)

| 模块 | 职责 |
|---|---|
| `device` / `scrcpy` / `ws` | 设备管理、scrcpy-server 启动与视频流、WebSocket 通道 |
| `devicegate` | 设备操作并发门控:默认串行协调,显式声明的调用方允许有界并行 |
| `framehub` | 有界"最新帧"扇出,向视觉消费方(OCR / 模板匹配)分发帧 |
| `adbcommand` / `adbshell` / `action` | ADB 命令、交互式 Shell、动作执行 |
| `uipage` / `uixml` | 页面信息、UI XML 快照 |
| `vision` / `ocr` / `template` / `matchingservice` / `automation` | 视觉接口、OCR 引擎调度、模板管理、模板匹配服务进程、Go 原生自动化与视觉条件判断 |
| `files` | 文件管理后端 |
| `apps` | 应用安装后端，支持投屏 APK 拖拽安装与常见安装错误码精准映射 |
| `operationlog` | 操作日志 |
| `dependencies` / `servicepython` / `serviceprefs` | ADB/Python 依赖管理、Python 服务进程管理、服务开关偏好持久化 |
| `updater` / `desktop` / `db` / `debug` | 应用更新、桌面模式、数据库访问、调试 |
| `apidocs` | 自动化接口配置解析、OpenAPI 规范过滤与文档页面管理器 |

| `skillsmarket` | AI 集成元数据、技能市场列表与详情、ZIP 包生成、多助手安全原子安装 |

## v1.32 规划术语（尚未实现）

本节登记已确认的规划指代，不改变上文当前页面/路由的事实；实施后再更新正式指向。规划见 `docs/versions/v1.32.0-feature/design.md`。

| 术语 | 别名 | 规划指向 |
|---|---|---|


## 原型设计中的页面

以下为保留的历史独立原型；正式页面和面板以上文对应条目为准。

| 术语 | 别名(口语) | 指向 |
|---|---|---|
| AI 集成原型 | AI 集成历史原型、接入指南原型 | `prototypes/cases/ai-integration-v2/Prototype.vue`；独立预览 `#ai-integration-v2`，v1 保留用于对照 |
| 技能市场原型 | 技能列表原型、APP 自动化技能原型 | v2 首页中的 `components/SkillMarket.vue`；搜索、分类、已安装过滤和技能入口 |
| 技能详情原型页 | 技能详情原型、技能二级原型页面 | `prototypes/cases/ai-integration-v2/components/SkillDetailPage.vue`；预览查询参数 `?skill=<SkillId>#ai-integration-v2`，支持返回市场 |

## v1.35 规划术语（尚未实现）

| 术语 | 指向 |
| --- | --- |
| 统一设备采集与图标缓存 | [v1.35.0-feature](versions/v1.35.0-feature/design.md)；温度、电量、当前应用与图标更新共用调度，图标按全局包名共享并有 TTL，当前仅设计 |

| 安全审核面板 | 审核策略、待审核、任务审计 | AI 集成页 `frontend/src/components/ai-integration/SafetyPanel.vue`；配置策略、处理人工审批、查看任务步骤并导出报告 |

| 安全审核小窗 | 审核弹窗、审核置顶窗口 | 全局 `ApprovalPopup.vue`；桌面端独立原生置顶窗 `/approval`，Web 端右下角浮动卡片；待审请求自动弹出，允许一次/拒绝/接管，队列为空关闭原生窗 |

| 审核小窗 | 置顶审核窗、单条审核弹窗 | `ApprovalPopup.vue` 与 `desktop/src/links.rs`；每个审核 ID 独立原生置顶窗口 `/approval?approval=<ID>`，多请求错位打开，处理后仅关闭对应窗口；Web 为各请求独立浮层 |

## 双连接设备归并（S1 / S2 已实现，S3–S6 待开发）

见 [designs/2026-11-19-dual-link-device-merge.md](designs/2026-11-19-dual-link-device-merge.md)。

| 术语 | 别名(口语) | 指向 |
| --- | --- | --- |
| 设备身份 | 归并键、设备唯一身份、硬件序列号身份 | 同一台设备的稳定标识；取 `ro.serialno` → `ro.boot.serialno` → `android_id`，加 `hw:` / `aid:` 前缀；取不到不参与归并 |
| 连接方式 | 通道、链路、USB 连接、无线连接 | 同一设备的一条 adb 连接，`kind` 为 `usb` 或 `wifi`；接口字段 `connections[]`，`active` 表示当前使用 |
| 双连接设备 | 两条连接、双链路、一台两路 | 同一台手机同时插 USB 与开无线调试，归并为一个设备条目，卡片显示两个连接图标 |
