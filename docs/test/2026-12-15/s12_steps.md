# S12 测试记录（2026-12-15）

## 结论

**受阻，未完成设备测试。** 测试机 S12（目标 `10.0.0.12`）在连接检查期间间歇响应 ping，但 SSH 多次卡在 SSH banner 阶段并超时，无法读取设备状态、传输并安装发布包或执行应用验证。没有把连通性问题误记为 Farm 功能缺陷，也没有创建 GitHub issue。

## 已完成的准备

- 当前分支：`main`；`git pull --ff-only`：`Already up to date.`
- `VERSION`：`v2026.12.9`
- GitHub 最新正式 Release：`v2026.12.4`，发布时间 `2026-12-04T16:05:01Z`。Intel GUI DMG：`farm-v2026.12.4-macos-amd64-gui.dmg`，Release digest 为 `sha256:a9803d3b1eec58083eee5ed43b1f7d5e2fb60c1846c12d81df929e6d428dc3d4`。
- 2026-12-14 至本轮检查时，S12 之后没有新增业务代码提交。新增提交为 Windows 11 与 Mac mini 的测试记录；S12 最新记录是 12-14 的 `b9e546a`。
- 工作区原有变更已核对并保留：`desktop/src/links.rs`、`frontend/src/components/player/FloatingPlayer.vue`，以及 `docs/test/2026-12-14/` 下未跟踪截图。本轮没有修改或暂存这些内容。

## 设备连接尝试

1. 通过 SSH 连接 S12，设置 8 秒连接超时。连接停在 `Connection timed out during banner exchange`。
2. 检查 TCP 22：探测曾短暂成功，但 SSH 仍无法完成 banner 握手。
3. 多次重试 SSH（最长连接超时 15 秒），均未建立会话；末次探测时 TCP 22 超时。
4. 对已知设备 MAC 地址发送 Wake-on-LAN 数据包，并重复探测；未恢复稳定 SSH 连接。

由于无法确认 S12 当时的系统与登录会话状态，未下载或替换 `/Applications/Farm.app`，未在设备上执行任何安装、重启或应用操作。没有生成设备截图或应用日志。

## 待完成

S12 恢复 SSH banner 与远程命令执行后，重新运行 `docs/workflows/test_macIntel.md`：下载并核对最新正式包，替换安装，验证启动、接口、界面与手机连接功能，保存步骤、日志、图片证据并更新本目录的报告。

## 证据文件

- `s12_steps.md`：本次准备与连接尝试
- `s12-logs.txt`：命令结果摘录
- `s12_report.html`：状态报告
- 设备截图：无（未能连接设备）
