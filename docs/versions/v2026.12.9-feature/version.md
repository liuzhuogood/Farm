# v2026.12.9：手机端适配版本

本版目标是把现有 Vue 界面完整适配到手机浏览器：手机端不再被 236px 宽的左侧菜单挤压，所有页面在 390×844、360×800 与横屏 844×390 下均可读、可操作、无横向溢出；桌面端布局保持不变。

## 变更

### 手机端外壳

- 新增 `frontend/src/composables/useIsMobile.ts`：断点 `MOBILE_MAX_WIDTH = 767`（与 Tailwind `md` 一致）。
- 新增 `frontend/src/components/layout/MobileTabBar.vue`：底部标签栏 设备 / 任务 / AI / API / 设置，含 `env(safe-area-inset-bottom)` 安全区。
- `AppShell.vue`：手机端不渲染 `AppSidebar`，改用底部标签栏并为内容预留标签栏高度；桌面端仍走原左侧菜单。
- `AppHeader.vue`：非紧凑模式下手机端允许换行（页面标题与操作按钮不再互相挤压）；投屏紧凑工具栏保持单行、横向滚动；副标题/序列号胶囊宽度收敛并截断。

### 页面

- 首页：`HomePhoneView.vue` 手机视图卡片宽度按容器收敛（不再出现 270px 卡片顶出窄屏）；`HomeIosDockBar.vue` 悬浮底栏抬到底部标签栏之上。
- 投屏详情页：`SplitLayout.vue` 手机端右侧抽屉改为底部浮层（投屏画面保持满高，`min(56vh,560px)`），任务面板默认收起（`DevicePlayer.vue`）。
- 文件管理：窄屏隐藏「类型 / 大小 / 修改时间」列，改为名称下方副信息；操作列允许换行；上传队列自适应宽度并避开底部标签栏；顶栏容量文案在手机端隐藏。
- 大屏监控：三档卡片宽度在手机端按两列等分（`w-[calc(50%-0.5rem)]`），筛满模式不变。
- 任务记录：详情面板在手机端为全屏覆盖层，底部保留标签栏。
- 设置：`SettingsPage.vue` 新增手机端横向二级标签（通用 / 服务 / 依赖 / 反馈 / 关于）。
- 初始化指引：`OnboardingWizard.vue` 窄屏隐藏步骤副标题、收紧内边距与底部提示。

## 验证

- `pnpm --dir frontend build`（vue-tsc + vite）通过。
- 手机端浏览器实测（Chromium 158，设备模拟）：主视口 390×844@2x，窄屏 360×800@2x，横屏 844×390@2x；覆盖 13 条路由、5 个设置页、投屏 6 个抽屉面板、4 个弹窗。逐页断言 `documentElement.scrollWidth === innerWidth`，全部无横向溢出。
- 触摸输入链路：在 390px 视口的投屏画面上按设备坐标点击 Chrome 图标，设备 `mCurrentFocus` 变为 `com.android.chrome/com.google.android.apps.chrome.Main`，证明窄屏画面坐标映射与指针事件可用。
- ADB 终端：手机端底部浮层内输入 `getprop ro.product.model` 返回 `sdk_gphone64_arm64`。
- 桌面端回归：1440×900 下首页、投屏、文件、大屏、设置布局与改动前一致（左侧菜单、右侧固定抽屉）。
- 生产构建：`go build` 内嵌 `web/dist` 的产物在 390×844 下渲染一致（底部标签栏、抽屉浮层、无横向溢出）。
- 截图与 HTML 报告：`docs/test/2026-12-09/mobile/mobile-report.html`（54 张截图，原始文件在同目录 `shots/`）。

## 已知边界

- 手机端横屏宽度 ≥768px 时仍采用桌面侧栏布局（断点内视为平板），未做平板专属布局。
- 桌面专属入口（恢复所有小窗、重启 ADB 服务）位于左侧菜单底部，手机端不提供。
- 未在真实 iOS Safari / Android Chrome 真机上验收，本轮使用 Chromium 设备模拟。

## 发布

待发布：需要以 `v2026.12.9` 标签触发 CI 生成正式包。
