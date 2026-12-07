# S-UI 改装版

基于 [S-UI v1.3.10](https://github.com/alireza0/s-ui/releases/tag/v1.3.10)，增加设备限制、设备记录和设备限制日志。

[下载安装包、源码和 SHA-256 校验文件](https://github.com/zephyr7zhang/s-ui-custom/releases/tag/v1.3.10-custom.1)

## Linux 一键安装

在使用 systemd 的 Linux 服务器上，以 root 运行下面的命令。支持 amd64 和 arm64，安装脚本会自动选择。

```bash
installer=$(mktemp) && curl -fsSL "https://raw.githubusercontent.com/zephyr7zhang/s-ui-custom/v1.3.10-custom.1/s-ui-install.sh" -o "$installer" && bash "$installer" "v1.3.10-custom.1"
```

升级也使用对应版本的一键安装命令。当前安装包的管理菜单升级项仍指向上游 S-UI。

许可证为 GPLv3。修改后的前后端源码随 Release 提供。
