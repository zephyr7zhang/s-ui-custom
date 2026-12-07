# Zephyr 黑金面板

基于 S-UI 1.3.10。前端源码在 `frontend/`，编译好的网页在 `web/html/`。本版包含金色 Zephyr 标志、黑金主题、侧栏、登录页以及已有的设备管理功能。

## 下载到电脑

[完整源码及编译好的前端](https://github.com/zephyr7zhang/s-ui-custom/releases/download/v1.3.10-custom.2/s-ui-source.zip) · [仅编译好的前端](https://github.com/zephyr7zhang/s-ui-custom/releases/download/v1.3.10-custom.2/s-ui-frontend.zip) · [SHA-256](https://github.com/zephyr7zhang/s-ui-custom/releases/download/v1.3.10-custom.2/SHA256SUMS.txt)

Windows PowerShell 在当前目录下载并解压完整项目：

```powershell
curl.exe -fL "https://github.com/zephyr7zhang/s-ui-custom/releases/download/v1.3.10-custom.2/s-ui-source.zip" -o s-ui-source.zip
if ($LASTEXITCODE -eq 0) { Expand-Archive -LiteralPath s-ui-source.zip -DestinationPath . }
```

## Linux 一键安装

在使用 systemd 的 Linux 服务器上以 root 执行，支持 amd64 和 arm64。

```bash
installer=$(mktemp) && curl -fsSL "https://github.com/zephyr7zhang/s-ui-custom/releases/download/v1.3.10-custom.2/s-ui-install.sh" -o "$installer" && bash "$installer" "v1.3.10-custom.2"
```

后续升级改装版也使用相应版本的一键安装命令。包内管理菜单的升级项仍指向上游。

[上游项目](https://github.com/alireza0/s-ui) · [许可证](LICENSE)
