# v2026.11.25 任务清单

## 开发

- [x] 新增设备投屏 WebRTC 视频通道（H.264 直通、ICE-Lite、服务端 offer）。
- [x] SDP 的 `sprop-parameter-sets` 使用设备真实 SPS。
- [x] SDP 的 `profile-level-id` 归一化到浏览器可接受集（baseline/main 保留，High 等声明 `42e01f`），修复 [#5](https://github.com/liuzhuogood/Farm/issues/5)。
- [x] PLI/FIR 翻译为 scrcpy `RESET_VIDEO`，以“等新关键帧”为闸门并加 2 秒兜底。
- [x] 保留 WebSocket 投屏通道，不改动现有实现。
- [x] 调试页仅在 `FARM_WEBRTC_POC` 设置时挂载，不进正式界面。

## 修复项

- [x] ADB 重启后全部设备失授权：定位「容器新生成密钥」根因，容器 adb 密钥挂载持久化卷。
- [x] `RestartADB` 加固：等端口释放、失败重试一次、已有可用 server 视为成功、与轮询互斥、接口不受客户端断开影响。
- [x] 启动/重启打印 adb 主机密钥指纹，身份变化告警；compose 加 `init: true` 回收 adb 孤儿进程。
- [x] 单测：`go test ./internal/device/` 全绿（新增重试、并发已启动、密钥指纹用例）。
- [x] S5 实测：连续三次「重启 ADB 服务」均 200，7 台设备保持 `device`，密钥指纹与 mtime 未变，`<defunct>` 为 0。
- [x] 发布：`v2026.11.25-beta.2` 与 `v2026.11.25` 均已发布并核验 14 个资产（详见 [version.md](./version.md#发布)）；S5 已换成正式资产复测通过。

## 验证

- [x] `go test ./...`、`go vet`、前端生产构建。
- [x] 真机 RTP 直通测试与关键帧请求测试（`SCRCPY_BENCH_SERIAL` 守卫）。
- [x] profile 映射与 offer SDP 生成的单测（`internal/devicertc/bridge_test.go`）；Chrome 158 协商与解码对照实测。
- [x] 真实 UI 播放器 WS 投屏回归。

## beta 验收

- [ ] beta 版本号与 Release 链接：`v2026.11.25-beta.1` · https://github.com/liuzhuogood/Farm/releases/tag/v2026.11.25-beta.1
  - Actions [45357895974](https://github.com/liuzhuogood/Farm/actions/runs/45357895974) 全部作业成功（docker 按 beta 跳过）。
  - 14 个资产齐全，预发布（`prerelease: true`），`releases/latest` 仍指向 `v2026.11.24`。
- [ ] beta 服务实例地址：**未提供**。`scripts/deploy/deploy-beta.sh`、`docs/environments/beta.md` 与 8081 实例均不存在（v2026.11.20 的 S4 未落地），10.0.0.6 上只有 8080 的 `mywebscrcpy.service`。
- [ ] 按 [test.md](../../workflows/test.md) 完成测试工作流：beta 包相关项（通道隔离、通道切换、应用内更新、8081 实例链路）因缺少 beta 实例阻塞；Windows 原生构建已在 Actions 中通过。
- [ ] Mac Intel 测试机（macOS 11.7.6）实测：包可安装但启动即崩溃，包内 Go 服务 `minos 12.0` 与 `Info.plist 10.13` 声明不一致，见 [#4](https://github.com/liuzhuogood/Farm/issues/4) 与 `docs/test/2026-11-27/s12_steps.md`；2026-11-28 同一包复测仍复现（GUI 外壳 `tao did_finish_launching` panic、CLI 资产同 minos 12.0），见 `docs/test/2026-11-28/s12_steps.md` 与[复测评论](https://github.com/liuzhuogood/Farm/issues/4#issuecomment-7232126356)；2026-11-29 同一资产复测仍复现（第 4 次，无新信息，待 `beta.2` 后复测），见 `docs/test/2026-11-29/s12_steps.md`；2026-11-30 同一资产复测仍复现（第 5 次，同日系统崩溃对话框未弹出，改用 asuser 截屏取证），见 `docs/test/2026-11-30/s12_steps.md`；2026-12-02 同一资产复测仍复现（第 6 次，无新构建，见[复测评论](https://github.com/liuzhuogood/Farm/issues/4#issuecomment-7332458821) 与 `docs/test/2026-12-02/s12_steps.md`）；2026-12-03 同一资产复测仍复现（第 7 次，对话框正常弹出；CI 配置静态复核显示不改构建仍会复现，见[复测评论](https://github.com/liuzhuogood/Farm/issues/4#issuecomment-7365082931) 与 `docs/test/2026-12-03/s12_steps.md`）。
- [ ] Mac mini（macOS 26.7.1 / arm64）实测：`v2026.11.25-beta.1` 桌面包替换安装、启动、设备发现、WS 投屏、UI 镜像点击与自动化 `check 56` 通过；用 `main` 本地构建的服务在 Chrome 158 上验证 profile 归一化（设备 `42c029` → 声明 `42c01f`）与出画（16 fps、丢包 0），见 `docs/test/2026-11-28/macmini_steps.md`。11-29 复测 Redmi 恢复在线，High profile 场景闭环：设备 SPS `64000a` → 源码路径声明 `42e01f` 并在 Chrome 158 解码出画（33 帧、丢包 0）；打包旧代码 `64000a` 在 macOS Chrome 也能出画，[#5](https://github.com/liuzhuogood/Farm/issues/5) 未在 macOS Chrome 复现，需在 Windows 11 + Edge 继续跟踪。包内仍含旧服务，待 `v2026.11.25-beta.2`。11-30 同一资产（sha256 一致）再次替换安装与全流程回归通过，仍无代码变更；包内 offer 仍为 `64000a` 且 macOS Chrome 出画（55 帧、丢包 0、非黑 99.2%），见 `docs/test/2026-11-30/macmini_steps.md`。
- [ ] Windows 11 测试机（build 26100 虚机）实测：`v2026.11.25-beta.1` 桌面包替换安装、启动、ADB 发现、WS 投屏、镜像点击与拖动、自动化接口通过；包内 WebRTC 通道在 Edge 158 上仍复现 [#5](https://github.com/liuzhuogood/Farm/issues/5)（offer `profile-level-id=64000a` → answer 视频 m-line 置 0、400 `codec is not supported by remote`），修复只在源码，待 `v2026.11.25-beta.2` 复测打包路径；Windows 的 Media Foundation 解码路径仍未覆盖（无可用 WebRTC 会话）。见 `docs/test/2026-11-29/windows11_steps.md`（11-30 同一资产全流程回归仍复现 #5：`docs/test/2026-11-30/windows11_steps.md`；11-27：`docs/test/2026-11-27/windows11_steps.md`；源码修复验证：`docs/test/2026-11-28/windows11_steps.md`）。
