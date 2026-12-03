# 环境资产总览

## 环境清单

| 环境 | 文件 | 用途 | 负责人 |
| --- | --- | --- | --- |
| 生产环境 | [prod.md](./prod.md) | 对外提供 Farm 投屏服务 | liuzhuo |
| Windows 11 测试机 | [win11-test.md](./win11-test.md) | Farm 在 Windows 上的部署与兼容性测试（VM） | liuzhuo |
| S5 Docker 环境 | [s5-docker.md](./s5-docker.md) | 多设备投屏/群控，Docker + host 网络 | liuzhuo |

## 访问入口

- 生产服务地址：`https://10.0.0.6:8080`（服务器内网 IP，浏览器访问，默认启用 HTTPS）
- SSH 登录：`ssh liuzhuo@10.0.0.6`（已配置免密登录）
- 跳板机 / VPN：暂无（当前为内网直连）

## 部署

详见各环境资产文档，部署脚本统一存放于 `scripts/deploy/`：

- 生产环境：`scripts/deploy/deploy-prod.sh`
- Windows 测试机：手工上传二进制运行，步骤见 `win11-test.md`
- S5 Docker 环境：`/opt/farm` 下 `docker compose up -d`，见 `s5-docker.md`

## 脱敏与保密约定

- 本目录含敏感信息（服务器 IP、账号、连接方式），仅供项目内部使用。
- 不要把敏感信息写入 git 提交备注，不要粘贴到外部服务，不要自动发布到 ima。
- 明文密钥优先存放配置中心或环境变量，文档只标明存放位置。
- 如需整个目录不纳入版本管理，把 `docs/environments/` 加入 `.gitignore`；默认随仓库提交，但提交前请确认已脱敏。

## 变更提示

- 初始化资产文档：登记生产环境服务器 `liuzhuo@10.0.0.6`（hostname C93）。
- 2026-12-03：新增 S5 Docker 环境（`10.0.0.5`），登记 adb 密钥卷与「重启后掉授权」根因。
- 2026-11-22：新增 Windows 11 测试机（虚机 `WIN11TEST` @10.0.0.119，宿主 `10.0.0.12`）。
- 2026-08-20：生产环境部署 `v1.3.0`，补充文件管理和 systemd 配置记录；随后完成 `v1.3.1` 部署与文件管理生产冒烟验证。
