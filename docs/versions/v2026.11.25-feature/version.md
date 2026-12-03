# v2026.11.25：设备投屏 WebRTC 通道

## 变更

- 新增设备投屏 WebRTC 通道：服务端生成 offer、H.264 直通、ICE-Lite 不开 STUN/TURN，浏览器硬解播放。
- SDP 的 `profile-level-id` 按浏览器可接受集归一化：设备是 baseline/main 时保留其 profile，High 等其它 profile 统一声明 `42e01f`，level 统一 3.1；`sprop-parameter-sets` 仍用设备真实参数集，关键帧前也继续前置 SPS/PPS，解码按 in-band 参数进行。
  - 依据（issue #5）：Edge 158 对 High profile 的 offer 直接把视频 m-line 置 0，`answer` 应用失败返回 400；本机 Chrome 158 实测只接受 baseline/main，且声明 `42e01f`/`4d001f` 时能正常解出设备同分辨率的 High profile 码流。
- 观看端 PLI/FIR 翻译为 scrcpy `RESET_VIDEO`（协议新增 Type 17）；闸门以“等新关键帧”为准、2 秒兜底，避免反复重启编码。
- 新增 `POST /api/webrtc/offer`、`POST /api/webrtc/answer`、`DELETE /api/webrtc/session`；调试页仅在 `FARM_WEBRTC_POC` 设置时挂载。
- 原有 WebSocket 投屏通道保持原实现，未改动。

## 验证

- `go test ./...` 全绿；`go vet ./internal/ws ./internal/devicertc` 无告警；前端 `pnpm --dir frontend build` 成功。
- 单测覆盖 profile 映射与 offer SDP 生成（`internal/devicertc/bridge_test.go`）：设备 High → 声明 `42e01f`、`sprop` 保持设备真实参数集。
- 浏览器实测（本机 Chrome 158，无 GPU）：服务端 offer 声明 `42e01f` / `4d001f` 时 answer 接受且解出 448×1024 High profile 码流（149/150 帧、5 个关键帧）；声明 `64001f` / `64000a` 时 answer 视频 m-line 置 0，与 issue #5 一致。
- 真机：RTP 直通（pion 观看端，`-race` 无竞争）、RESET_VIDEO 后 0.8~1.9 秒出新 config+关键帧、浏览器出画 448×1024（抖动缓冲 93ms、解码 5ms）。
- 回归：真实 UI 播放器（`/player?serial=...`）WS 投屏正常。

## 修复：ADB 重启后全部设备失授权

- 现象：Docker 部署（`network_mode: host`）里点「重启 ADB 服务」后，所有设备变「未授权」，需逐台重新授权。
- 根因：重启时 `kill-server` 杀掉宿主机的 adb server，`start-server` 起的是容器内 server；容器 `/root/.android` 未挂载，`adbkey` 缺失 → 现场生成新密钥（`auth.cpp: User key ... does not exist → generate_key`），设备侧不认这把新 key。
- 修复：容器 `/root/.android` 挂载持久化卷；`RestartADB` 改为 kill → 等端口释放 → start（失败重试一次、已有可用 server 视为成功）、与 2 秒轮询互斥、重启接口不受客户端断开影响；启动与重启打印 adb 主机密钥指纹，身份变化可直接从日志发现；compose 加 `init: true` 回收 adb 孤儿进程。

## 发布

- beta：`v2026.11.25-beta.2`（提交 `51d5081`），14 个资产齐全、`prerelease: true`，Actions [47130128385](https://github.com/liuzhuogood/Farm/actions/runs/47130128385) 全绿（docker 按 beta 跳过），`releases/latest` 当时仍指向 `v2026.11.24`。
- 正式：`v2026.11.25`（同一提交 `51d5081`），14 个资产齐全、非预发布，Actions [47133179724](https://github.com/liuzhuogood/Farm/actions/runs/47133179724) 全绿（含 docker），PyPI 作业 [47133179775](https://github.com/liuzhuogood/Farm/actions/runs/47133179775) 成功；`releases/latest` 已指向 `v2026.11.25`。
- 已知未通过项：本版未按 [test.md](../../workflows/test.md) 完成全量验收即发正式版（[#4](https://github.com/liuzhuogood/Farm/issues/4) Mac Intel 启动崩溃在 beta.1 仍复现、[#5](https://github.com/liuzhuogood/Farm/issues/5) Windows Edge 打包路径未复测），用户明确要求本次同时发 beta 与正式版。
- 部署：S5 Docker 环境已替换为正式资产 `farm-linux-amd64-cli`（sha256 `6e2c990af57a29e8e2080544fc2e722b11688b59c702ffa504a1928f71256cc2`），`/api/version/health` 返回 `v2026.11.25`；生产 `10.0.0.6` 未部署（该机当前不可达，且本次未要求）。
