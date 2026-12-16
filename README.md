<div align="center">

<img src="docs/images/icon.png" width="88" alt="MITE 服务端管理器图标" />

# MITE 服务端管理器

**从下载开服到备份更新，一个窗口就够。**

在 Windows 上管理 MITE 服务端，选择 Java、调整玩法、查看日志和管理玩家。

[![最新版本](https://img.shields.io/github/v/release/65658dsf/mite-server-manager?style=flat-square&color=72b655)](https://github.com/65658dsf/mite-server-manager/releases/latest)
[![下载次数](https://img.shields.io/github/downloads/65658dsf/mite-server-manager/total?style=flat-square&color=439fa8)](https://github.com/65658dsf/mite-server-manager/releases)
[![发布构建](https://img.shields.io/github/actions/workflow/status/65658dsf/mite-server-manager/release.yml?style=flat-square&label=release)](https://github.com/65658dsf/mite-server-manager/actions/workflows/release.yml)
[![GitHub Stars](https://img.shields.io/github/stars/65658dsf/mite-server-manager?style=flat-square&color=e9b44c)](https://github.com/65658dsf/mite-server-manager/stargazers)

[**📥 下载 Windows x64 版**](https://github.com/65658dsf/mite-server-manager/releases/latest/download/MITE-Server-Manager.exe) · [**📖 使用指南**](docs/usage.md) · [**💬 反馈问题**](https://github.com/65658dsf/mite-server-manager/issues)

开发者 **[NingMeng123](https://github.com/65658dsf)**

</div>

## ✨ 功能亮点

| 功能 | 能做什么 |
| --- | --- |
| 📦 下载服务端 | 选择 MITE Modern ITE 版本，查看对应客户端更新日志，下载、校验并解压到独立目录。 |
| ☕ 启动设置 | 扫描本机 Java、分配内存，启动或停止 NeoForge 和 FishModLoader 服务端。 |
| 🖥️ 控制台 | 查看实时日志、发送命令、管理在线玩家和白名单。 |
| 🛠️ 服务器与 MITE | 按名称、说明或配置键查找设置，在表单和原文之间切换。 |
| 💾 服务端更新 | 检查 Modern ITE 新版本，停服确认后先备份，再更新整合包文件。 |
| ⬇️ 管理器更新 | 启动时检查 GitHub 正式版，支持镜像检测和下载，保存前校验 SHA-256。 |

<p align="center">
  <img src="docs/images/console.jpg" width="960" alt="MITE 服务端管理器控制台，显示 NeoForge 服务端、实时日志、玩家操作和左下角的管理器版本入口" />
</p>

## 🚀 快速开始

1. **下载管理器**　从 [GitHub Releases](https://github.com/65658dsf/mite-server-manager/releases/latest) 下载 `MITE-Server-Manager.exe`，放进已有服务端目录或一个空文件夹，双击运行。
2. **选择服务端**　已有服务端可从右上角选择目录。首次开服点 **下载服务端**，选择 Modern ITE 版本，再点 **下载并解压**。
3. **设置 Java 并启动**　打开 **启动设置**，扫描 Java、分配内存并保存。NeoForge 用户需先阅读并同意 Minecraft EULA，再回到控制台点 **启动服务器**。

> 需要 Windows x64 和 Microsoft Edge WebView2 Runtime。Minecraft 1.21.1 的 NeoForge 服务端使用 64 位 Java 21，Minecraft 1.6.4 的 FishModLoader 服务端使用 64 位 Java 17。

更新管理器时，点左下角的 **管理器版本**，可选 **自动选择**、**GitHub 优先** 或 **镜像优先**。新版会另存为带版本号的 EXE。停服并退出管理器后，用它替换原文件。

## 📚 更多文档

[使用指南](docs/usage.md) · [更新与镜像](docs/usage.md#更新与镜像) · [常见问题](docs/usage.md#常见问题) · [版本记录](https://github.com/65658dsf/mite-server-manager/releases)

## 🛠️ 本地开发

在 Windows x64 上安装 Go 1.25 或更新版本，在仓库根目录执行以下命令。前端随 EXE 一起打包。

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.15.0
go test ./...
go vet ./...
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\build.ps1
.\dist\MITE-Server-Manager.exe
```

构建时可用 `-Version v1.0.0` 指定版本。发布时推送 `v主版本.次版本.修订号` 格式的标签，GitHub Actions 会测试、构建并上传 EXE 和 SHA-256 校验文件。[构建与发布说明](docs/usage.md#按版本号发布)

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

---

管理器通过本地进程读写服务端命令和日志。自动选线会通过 Cloudflare 查询公网 IP 所在地区，检查更新和下载时会访问相应的官方源或第三方镜像。[网络与本地数据说明](docs/usage.md#网络与本地数据)
