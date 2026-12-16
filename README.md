<div align="center">

<img src="docs/images/icon.png" width="88" alt="MITE 服务端管理器图标" />

# MITE 服务端管理器

**从首次开服到日常维护，一个窗口就够。**

在 Windows x64 上下载并运行 MITE Modern ITE，也能直接管理已有的 NeoForge 和 FishModLoader 服务端。

[![最新版本](https://img.shields.io/github/v/release/65658dsf/mite-server-manager?style=flat-square&color=159b7d)](https://github.com/65658dsf/mite-server-manager/releases/latest)
[![下载次数](https://img.shields.io/github/downloads/65658dsf/mite-server-manager/total?style=flat-square&color=439fa8)](https://github.com/65658dsf/mite-server-manager/releases)
[![发布构建](https://img.shields.io/github/actions/workflow/status/65658dsf/mite-server-manager/release.yml?event=push&style=flat-square&label=build)](https://github.com/65658dsf/mite-server-manager/actions/workflows/release.yml)
[![GitHub Stars](https://img.shields.io/github/stars/65658dsf/mite-server-manager?style=flat-square&color=e9b44c)](https://www.star-history.com/?repos=65658dsf%2Fmite-server-manager&type=date)

[**📥 GitHub 下载**](https://github.com/65658dsf/mite-server-manager/releases/latest/download/MITE-Server-Manager.exe) · [**⚡ GHFast 镜像**](https://ghfast.top/https://github.com/65658dsf/mite-server-manager/releases/latest/download/MITE-Server-Manager.exe) · [**📖 使用指南**](docs/usage.md) · [**💬 反馈问题**](https://github.com/65658dsf/mite-server-manager/issues)

👨‍💻 开发者 **[NingMeng123](https://github.com/65658dsf)**

</div>

## ✨ 功能亮点

| 功能 | 能做什么 |
| --- | --- |
| 📦 下载服务端 | 按版本查看更新日志，自动校验并解压 Modern ITE 服务端包 |
| ☕ 启动设置 | 扫描本机 Java，选择运行环境，设置最小和最大内存 |
| 🖥️ 实时控制台 | 查看日志、执行命令、管理在线玩家和白名单 |
| 🛠️ 玩法配置 | 按名称、说明或配置键搜索，在表单和配置原文之间切换 |
| 💾 服务端更新 | 停服确认后先备份整个服务端，再更新整合包文件 |
| ⬇️ 管理器更新 | 自动检查 GitHub 正式版，支持镜像检测、下载和 SHA-256 校验 |

<p align="center">
  <img src="docs/images/console.jpg" width="960" alt="MITE 服务端管理器控制台，显示 NeoForge 服务端、实时日志、玩家操作和左下角的管理器版本入口" />
</p>

## 🚀 快速开始

1. **下载并打开管理器**　从页首的 GitHub 或 GHFast 镜像下载 `MITE-Server-Manager.exe`，放进空文件夹或已有服务端根目录，双击运行。
2. **选择服务端**　首次开服点 **下载服务端**，选择 Modern ITE 版本后点 **下载并解压**。已有服务端可从右上角选择目录。
3. **设置 Java 并开服**　在 **启动设置** 中扫描 Java、分配内存并保存。首次启动 NeoForge 需先阅读并接受 Minecraft EULA，再回到控制台点 **启动服务器**。

> 需要 Windows x64 和 Microsoft Edge WebView2 Runtime。Minecraft 1.21.1 的 NeoForge 服务端使用 64 位 Java 21，Minecraft 1.6.4 的 FishModLoader 服务端使用 64 位 Java 17。

## 🔄 更新与镜像

**更新管理器**　启动时会自动检查正式版。点左下角的 **检查更新** 或 **发现新版**，可选 **自动选择**、**GitHub 优先** 或 **镜像优先**。

自动模式下，中国大陆优先使用镜像，其他地区或无法判断时优先连接 GitHub。镜像线路通过 GH-Proxy 检查版本，通过 GHFast 下载 EXE。首选线路失败时会自动切换。

点 **下载新版** 并选择保存目录。校验通过后，管理器会另存一份带版本号的 EXE。停服并退出管理器后，用新版替换原文件。

**更新服务端**　点控制台中服务端版本旁的更新按钮。Modern ITE 的版本检测和下载使用 CurseForge 或 MCIM 镜像，更新前会将备份存到同级的 `MITE-Server-Backups` 目录。[查看备份恢复步骤](docs/usage.md#更新服务端和恢复备份)

<details>
<summary>手动下载后，如何校验 EXE？</summary>

在下载目录打开 PowerShell，运行以下命令。

```powershell
Get-FileHash .\MITE-Server-Manager.exe -Algorithm SHA256
```

将输出的 `Hash` 与 [最新版校验文件](https://github.com/65658dsf/mite-server-manager/releases/latest/download/MITE-Server-Manager.exe.sha256) 中的第一串字符对照，忽略字母大小写。如果下载的是旧版，请在 [版本记录](https://github.com/65658dsf/mite-server-manager/releases) 中找到对应版本的 `.sha256` 文件。校验值不一致时请重新下载。

</details>

## 📚 更多文档

[使用指南](docs/usage.md) · [玩法配置](docs/usage.md#修改玩法与配置) · [常见问题](docs/usage.md#常见问题) · [版本记录](https://github.com/65658dsf/mite-server-manager/releases) · [构建与发布](docs/usage.md#按版本号发布)

## 🛠️ 本地开发

需要 **Windows x64**、**Go 1.25 或更新版本** 和 **Wails v2**。在仓库根目录依次安装命令行工具、测试、构建并启动管理器。

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.15.0
go test ./...
go vet ./...
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\build.ps1
.\dist\MITE-Server-Manager.exe
```

前端资源随 EXE 一起打包。运行 `.\dist\MITE-Server-Manager.exe --version` 可查看构建版本。推送 `vX.Y.Z` 标签后，GitHub Actions 会自动测试、构建并发布包含 EXE 和 SHA-256 校验文件的 GitHub Release。

## ⭐ Star History

<a href="https://www.star-history.com/?repos=65658dsf%2Fmite-server-manager&amp;type=date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=65658dsf/mite-server-manager&amp;type=Date&amp;theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=65658dsf/mite-server-manager&amp;type=Date" />
    <img alt="MITE 服务端管理器的 GitHub Star 趋势" src="https://api.star-history.com/svg?repos=65658dsf/mite-server-manager&amp;type=Date" width="800" />
  </picture>
</a>

## ❤️ 感谢贡献者

感谢分享开服经验、反馈问题和改进代码的朋友。

<a href="https://github.com/65658dsf/mite-server-manager/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=65658dsf/mite-server-manager" alt="MITE 服务端管理器代码贡献者" />
</a>

<sub>头像由 <a href="https://contrib.rocks">contrib.rocks</a> 根据 GitHub 贡献记录生成，点击头像墙可查看完整列表。</sub>

---

管理器通过本地进程读写服务端命令和日志。自动选线会通过 Cloudflare 查询公网 IP 所在地区，检查更新和下载时会访问相应的官方源或第三方镜像。[网络与本地数据说明](docs/usage.md#网络与本地数据)
