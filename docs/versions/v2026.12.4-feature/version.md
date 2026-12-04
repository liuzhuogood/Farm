# v2026.12.4：局域网 ADB 转换与固定 WebRTC 媒体端口

## 变更

- 设置 → 通用设置 → 设备与电源新增「局域网 ADB 转换」开关：开启后，USB 通道在线的设备每出现一次就执行一次 `adb -s <serial> tcpip 5555`，让该机同时监听局域网 ADB。按每轮 `adb devices` 刷新（约 2 秒）判断，同一设备在线期间只转换一次，拔掉重插会再转换；命令在独立 goroutine 执行，不阻塞刷新，失败 30 秒后重试。开关存 `system_configs`（key=`lan_adb`），端口固定 5555。
- 新增 `GET /api/adb/lan`、`PUT /api/adb/lan`，并登记术语与 OpenAPI。
- WebRTC 媒体 UDP 端口固定为 `50000-50099`（每个观看端 1 个端口，RTP/RTCP 复用，约 100 路并发），便于部署方按段放行入站 UDP。
- 新增 `scripts/deploy/docker-compose.yml`（host 网络 + `/dev/bus/usb` 挂载）。

## 验证

- `go test ./internal/lanadb/ ./internal/device/ ./internal/devicertc/` 全绿；`go build ./...`、`go vet` 通过。
- 新增用例覆盖：开关读写与持久化、USB 设备只转换一次、拔插后重转、失败冷却重试、媒体端口范围。

## 发布

- beta：`v2026.12.4-beta.1`（14 个资产、`prerelease: true`），正式：`v2026.12.4`（14 个资产、含 docker 与 PyPI 作业），两个 Actions 与 PyPI 均全绿，`releases/latest` 已指向 `v2026.12.4`。详见 [tasks.md](./tasks.md)。
- S5 Docker 环境已部署正式资产并实测开关、`adb tcpip` 转换与「重启 ADB 服务」通过。
