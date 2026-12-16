# MITE 服务端管理器使用指南

[返回首页](../README.md) · [下载管理器](https://github.com/65658dsf/mite-server-manager/releases/latest) · [提交问题](https://github.com/65658dsf/mite-server-manager/issues)

## 选择服务端

- **首次开服**　把 `MITE-Server-Manager.exe` 单独放进空文件夹，双击运行，点 **下载服务端**。选择版本后可查看同版客户端的更新日志。管理器会下载并校验 ZIP，在新建的版本子目录中解压，然后切换到该服务端。
- **已有服务端**　从控制台右上角选择服务端根目录，也可以把 EXE 放在该目录运行。旧版 FishModLoader 目录需要同时包含启动 JAR 和 `MITE-HDS.jar`。
- **指定目录启动**　可以用以下命令为不同服务器建立快捷方式。

```powershell
.\MITE-Server-Manager.exe --server "D:\服务端目录"
```

> 打开已有服务端时，管理器会尝试将游戏难度设为困难。首次使用前建议备份已有配置和世界。

## 启动与日常管理

在 **启动设置** 中点 **扫描 Java**，选择对应的 64 位 Java。Minecraft 1.21.1 的 NeoForge 需要 Java 21，Minecraft 1.6.4 的 FishModLoader 需要 Java 17。也可以浏览选择 `java.exe`、输入安装目录，或留空让管理器在启动时查找。内存上下限以 MiB 为单位，保存时会更新 JVM 参数文件。

首次启动 NeoForge 前，请在 **启动设置** 查看并接受 [Minecraft EULA](https://www.minecraft.net/eula)。缺少运行库时，管理器会调用服务端随附的安装器。旧版服务端直接通过 FishModLoader 启动。

管理器通过进程输入和输出控制由本窗口启动的本地服务端。启动后，可以在控制台查看实时日志、发送命令、管理在线玩家，也可以输入玩家用户名操作白名单或管理离线玩家。点 **停止** 会发送 `stop` 并等待世界保存完成。

右上角可以切换简体中文或 English。管理器会记住界面语言和 Java 扫描结果。安装或移除 Java 后，重新扫描即可刷新列表。

## 修改玩法与配置

先停服，再进入 **服务器与 MITE**。可以按名称、说明或配置键搜索，已有文件也可切换到原文。保存的更改会在下次启动时加载。

- **NeoForge**　管理器从本体和 ITE JAR 中读取默认值与中英文翻译，再合并 `config/mite-common.toml` 和 `config/modern_ite-common.toml` 中的配置。标有 **JAR 默认** 的选项可以在首次开服前编辑，保存时仅写入改动项。其他由模组生成的选项会在首次开服后出现。
- **FishModLoader**　支持 `server.properties` 和 `config` 目录下的 `mite-ite-cfg.json`、`MITE-ITF-Reborn.json`、`mite-extreme-lh.cfg`。

## 更新与镜像

### 更新管理器

打开管理器时会在后台检查 [GitHub Releases](https://github.com/65658dsf/mite-server-manager/releases)。即使尚未选择服务端，也能从左下角的版本入口查看结果。只提示比当前版本新的正式版。

1. **选择线路**　默认自动选线，也可在更新窗口中选择 **GitHub 优先** 或 **镜像优先**。切换后立即重新检查，本次运行中的后续检查和下载沿用该选择。
2. **下载新版**　查看更新说明，点 **下载新版** 并选择保存目录。管理器核对文件大小和 Release 资产的 SHA-256，通过后才保存为带版本号的 EXE。取消下载会清理临时文件。
3. **替换旧文件**　停服并退出管理器，把新版 EXE 放回原位置。使用快捷方式时，记得将文件改回原名或更新快捷方式。管理器不会自动执行下载的程序。

| 操作 | 默认来源 | 镜像 |
| --- | --- | --- |
| 管理器版本、更新说明和校验值 | GitHub Releases API | GH-Proxy（`gh-proxy.org`） |
| 管理器 EXE | GitHub Releases | GHFast（`ghfast.top`） |
| Modern ITE 版本列表、更新检测和 ZIP | CurseForge | MCIM |

自动模式按公网 IP 所在地区选线。中国大陆优先使用镜像，其他地区或无法判断时优先使用官方源。首选线路失败后会尝试另一条。镜像暂时没有管理器新版或缺少校验信息时，管理器会向 GitHub 复查。

### 更新服务端和恢复备份

管理器会检查可识别的 Modern ITE 服务端包。点控制台服务端版本旁的更新按钮，查看更新日志。先停服、保存设置并确认风险，管理器会把服务端备份为 ZIP，放在同级的 `MITE-Server-Backups` 目录，再下载、校验新版并更新整合包管理的文件。

> 备份和解压都需要额外空间。自定义模组或配置可能与新版冲突。需要回退时，先停服，把备份解压到新的空目录，再从管理器选中恢复后的服务端。

## 常见问题

**两条线路都失败了怎么办？**

管理器更新窗口可打开 **GitHub Releases** 手动下载。请核对仓库为 `65658dsf/mite-server-manager`。在 PowerShell 中执行 `Get-FileHash .\MITE-Server-Manager.exe -Algorithm SHA256`，将结果与同一版本的 `MITE-Server-Manager.exe.sha256` 对照。

下载服务端时，MCIM 可能跳转到 CurseForge CDN。可以点 **前往 CurseForge 手动下载**，在对应客户端版本的附加文件中找到服务端 ZIP。

**为什么没有显示“下载服务端”？**

请选择空目录，或只放了管理器 EXE 的目录。校验文件和其他版本的管理器建议另存。已有服务端时，先确认右上角选中的目录。

**首次安装运行库很慢怎么办？**

中国大陆网络会依次尝试 BMCLAPI、MCMirror 和 SJTUG BMCLAPI 预下载依赖，核对安装器记录的大小和 SHA-1 后，再由官方源补齐缺项。其他地区或无法判断时使用官方源。可在实时日志中查看安装进度。

## 网络与本地数据

界面语言、目录和 Java 扫描结果保存在 `%LOCALAPPDATA%\MITE-Server-Manager`。自动选线会请求 Cloudflare 的地区信息。版本检查和下载向对应站点请求公开的发布信息和文件，无需提供 GitHub 令牌。向项目反馈问题前，请隐去日志里的 IP 地址、玩家信息和本地路径。

## 按版本号发布

本地构建可显式传入 `-Version`。省略时优先使用当前提交可追溯的版本标签，找不到标签时读取 `wails.json` 的 `info.productVersion`。构建脚本会核对程序输出、Windows 文件版本和产品版本。

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\build.ps1 -Version v1.0.0
.\dist\MITE-Server-Manager.exe --version
```

维护者在已测试的提交上创建并推送带说明的版本标签。以下示例使用 `v1.0.1`，实际发布时请改成尚未使用的新版本号，并填写本次更新内容。

```powershell
git tag -a v1.0.1 -m "改进管理器的更新检测"
git push origin v1.0.1
```

[Release 工作流](https://github.com/65658dsf/mite-server-manager/actions/workflows/release.yml) 只响应 `vX.Y.Z` 数字标签。每段取值为 0 到 65535，不能有多余的前导零。工作流会运行测试和静态检查，构建 Windows x64 程序，使用标签说明作为 Release 更新日志，并上传 `MITE-Server-Manager.exe` 和对应的 `.sha256` 文件。
