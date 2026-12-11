# Zephyr 黑金面板 v1.3.10-custom.3

该版本基于 S-UI 1.3.10，增加按用户设置的每日流量限额，并完善节点设备超限后的停用与断连。节点按确认的设备计数，只有来源 IP 的连接仍需经过重叠观察。

[下载 Linux 升级包（amd64 与 arm64）](https://github.com/zephyr7zhang/s-ui-custom/releases/download/v1.3.10-custom.3/s-ui-linux-v1.3.10-custom.3.tar.gz)

适用于已经运行 s-ui 的 systemd Linux 服务器。脚本先停止服务并备份旧程序和 SQLite 数据库，用数据库副本执行迁移检查，然后替换程序并恢复原服务运行状态。启动检查失败时尝试回滚。备份目录默认在 `/usr/local/s-ui/backups/`。

下载包到服务器当前目录后升级：

```bash
tar -xzf s-ui-linux-v1.3.10-custom.3.tar.gz && sudo bash s-ui-linux-v1.3.10-custom.3/upgrade.sh
```

前端源码位于 `frontend/`，程序内嵌的构建结果位于 `web/html/`。
[许可证](LICENSE)
