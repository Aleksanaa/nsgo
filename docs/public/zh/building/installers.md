---
title: 安装程序
description: 桌面平台的磁盘映像、Windows 安装程序和 Linux 软件包，以及随应用一起分发的命令行程序。
group: 构建与发布
order: 33
---

对桌面目标，`build` 会把供用户安装的文件写到 `dist/releases`，每个文件旁附带 `.sha256` 校验和：

| 目标 | 安装程序 |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`，打开后显示应用、一个箭头和“应用程序”文件夹的链接，提示把应用拖过去，用 `sign.identity` 签名并[公证](signing.md#公证) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`，原生 Windows 安装程序，为当前用户安装，再次安装时装回用户之前选的目录，应用运行中会先关闭它，带开始菜单快捷方式、可选的桌面快捷方式，以及只删除自己装过的文件的卸载程序（应用为 Windows 包签名时，安装包与卸载器都[已签名](signing.md#为-windows-包签名)）；`windows.command_line` 还会安装 `.com` 伴侣，并把应用目录加入用户的 `Path`，安装后新开的控制台可直接运行应用的命令；Win+R 同样会找到伴侣，它会启动应用并关掉为它打开的控制台；只有当该目录是安装程序添加的时，卸载程序才会把它从 `Path` 中移除，用户原有的条目不受影响 |
| Linux | 供 Debian 和 Ubuntu 使用的 `<name>-<version>-linux-<arch>.deb`，以及供 Arch Linux 使用的 `<name>-<version>-linux-<arch>.pkg.tar.gz`，把应用装到 `/opt/<name>`，并带命令、桌面入口和图标；还有 `<name>-<version>-linux-<arch>.AppImage`，无需安装即可在任何发行版上运行 |

Arch 包包含 `.MTREE`，供 `pacman -Qkk` 检查已安装文件的内容与元数据。

`-installers=false` 或 `build.installers: false` 会省略所有桌面安装程序和商店包，但仍构建应用本身。若只跳过部分桌面系统，在 `build.skip_installers` 中列出 `macos`、`windows` 或 `linux`。`-skip-installers` 用逗号分隔的系统名替换此列表；`-skip-installers=` 清空列表。

构建 DMG 时，工具通过 `hdiutil attach` 挂载磁盘映像；没有登录图形会话时，系统可能拒绝挂载。在无图形会话的 Mac 上，传入 `-skip-installers=macos` 或设置 `build.skip_installers: [macos]`，即可保留已签名的 `.app`，同时继续构建 Windows 和 Linux 的安装程序。

Windows 安装与卸载程序只需 Go 即可在任何系统上构建，界面使用 Windows 原生对话框。程序按系统界面语言，从应用文案中它有译文的语言里选择，包括简体和繁体中文；`/LANG=<LCID>` 为单次运行指定语言，例如 `/LANG=2052` 使用简体中文。`/S` 静默安装或卸载；放在最后的 `/D=<目录>` 指定安装目录，可含空格；`/RELAUNCH` 在更新后启动应用。不传 `/D` 时，升级装在被替换的那次安装所在的目录。

安装程序可以使用应用自己的图片和图标，未指定时使用应用图标或内置图片：

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # 磁盘映像窗口的背景，窗口按它的点尺寸设定大小
  dmg_icon: assets/DMGIcon.png              # 磁盘映像的图标：.icns 或正方形 PNG
windows:
  installer_icon: assets/Setup.png          # 安装程序的图标：.ico 或正方形 PNG
  uninstaller_icon: assets/Uninstall.png    # 卸载程序的图标
```

背景 PNG 旁放一张两倍尺寸的同名图（例如 `DMGBackground@2x.png`），在 Retina 屏幕上就能保持清晰。应用图标位于距左边四分之一处，“应用程序”位于距右边四分之一处，图标连同下方的名称整体上下居中，内置图片的箭头就画在它们之间；自定义背景时请为它们留出位置。Linux 软件包没有专门的图片，安装的是应用图标。AppImage 需要 FUSE（大多数发行版自带），与软件包一样使用系统的 GTK 4；它的运行时首次构建时下载到用户缓存中。

AppImage 根据 `release.github` 或 GitHub 远程 `origin` 嵌入 `gh-releases-zsync` 定位信息，选择最新稳定 Release 中对应应用和架构的文件。发布时把生成的 `.AppImage.zsync` 与 `.AppImage` 一起上传。使用其他服务器时，把 `linux.appimage_update` 设为 `zsync|https://example.com/latest.AppImage.zsync`，该稳定 URL 的服务器须支持 HTTP 范围请求；也可设为 `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync`，选择预发布频道。显式空字符串会禁用内嵌发现；既没有 GitHub 仓库也未配置定位信息时同样留空。无论是否内嵌定位信息，都会生成 `.zsync` 文件，与签名 appcast 分开。
