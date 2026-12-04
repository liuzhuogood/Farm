# S5 Docker 环境（10.0.0.5 / C92）

## 概览

- 用途：多设备（USB 直连 + 网络 ADB）投屏与群控，Docker 部署形态。
- 访问入口：`https://10.0.0.5:8080`（内置自签证书，`network_mode: host`）。
- 登录：`ssh liuzhuo@10.0.0.5`，`liuzhuo` 在 docker 组内（`docker` 免 sudo）。
- 部署目录：`/opt/farm`；数据 `/opt/farm/data` → 容器 `/app/data`；compose 启动 `docker compose up -d`。

## ADB 身份（重要）

容器内 `adb server` 的身份就是 `/root/.android/adbkey`。该目录**必须挂载宿主机卷**，否则容器重建会新生成密钥，全部设备变「未授权」，需要逐台点「允许」重新授权。

- 挂载：`./adb-home:/root/.android`（宿主机 `/opt/farm/adb-home`）。
- 宿主机如需跑 adb，必须复用同一把密钥（`ANDROID_USER_HOME` 指向该目录，或把 `adbkey`/`adbkey.pub` 复制到 `~/.android`），避免两把密钥交替抢占 `5037`。
- 程序启动/重启 ADB 时会打印 `[Device] adb 主机密钥 … sha256=…`；出现「adb 主机密钥已变化」即代表设备要重新授权。

## 运维

```bash
cd /opt/farm
docker compose up -d          # 重建容器（保留 /app/data 与 adb-home）
docker logs --tail 100 farm   # 程序日志
docker exec farm adb devices  # 设备与授权状态
```

## 变更记录

- 2026-12-03：根因定位「ADB 重启后全部设备掉授权」——容器首次自行启动 adb server 时新建了密钥。新增 `adb-home` 卷持久化密钥（沿用手机已授权的那把，无需重新授权），compose 注释与本文档登记。
- 2026-12-03：部署含重启加固的二进制（sha256 `05ea00d8eded84dc48c267c84389a3a5caff4aa7ce28a403a1574122a9ef86e8`，版本标识仍为 `v2026.11.25`）：kill-server 后等端口释放、start-server 失败重试一次、已有可用 server 视为成功、重启与轮询互斥、启动与重启打印密钥指纹。compose 增加 `init: true`，由 `docker-init` 回收 adb 孤儿进程（原先 farm 作为 PID 1 会积累 `<defunct>`）。
- 2026-12-03 验证：连续三次「重启 ADB 服务」均返回 HTTP 200；7 台设备（4 USB + 3 网络）保持 `device`；密钥指纹与文件 mtime 均未变化；`<defunct>` 计数为 0。
- 2026-12-04：部署 `v2026.12.4` 正式资产（sha256 `231a44b9407a2c9c8ec16cf4584c5a988aab99fad68f1d15a3d15d27e3d7ff2a`）。实测「局域网 ADB 转换」开关：开启后 3 台 USB 设备 `service.adb.tcp.port=5555`、对应 IP 的 5555 端口监听；`adb usb` 关掉后下一轮刷新自动重转。当前该开关保持**开启**。另：`31040209940025Z`（vivo S9）在 23:44 重启后 USB 仅枚举出 HID 接口（`0e8d:20ff`），未出现 ADB 接口，属设备侧状态，需在手机上重新打开 USB 调试。
- 2026-12-03：改跑正式发布资产 `farm-linux-amd64-cli`（`v2026.11.25`，sha256 `6e2c990af57a29e8e2080544fc2e722b11688b59c702ffa504a1928f71256cc2`），`/api/version/health` 返回 `v2026.11.25`，重启复测 200 且设备保持授权。
