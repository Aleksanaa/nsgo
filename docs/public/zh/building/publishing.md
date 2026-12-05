---
title: 发布与更新
description: 在 GitHub 和 itch.io 上发布，并通过渠道和分阶段推送让应用自动更新。
group: 构建与发布
order: 86
---

## 发布到 GitHub

桌面构建会在 `dist/releases` 中写出 `install.sh` 和 `install.ps1`，它们从 `release.github` 指定的 GitHub 仓库（或 Git 远程 `origin`）安装。上传这次发布的文件：

```sh
gh release create v1.2.0 dist/releases/*.*
```

用户用一行命令安装或更新，构建时会打印出来：

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS 和 Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

脚本先校验校验和，再使用磁盘映像、Linux 包管理器或静默的 Windows 安装程序。`HELLO_VERSION=1.1.0`（你的应用名大写）指定版本。

## 发布到 itch.io

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

设置好 `BUTLER_API_KEY` 后，构建并上传：

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

第一次上传 Web 版后，在 itch.io 上把游戏类型设为 HTML（[Butler](https://itch.io/docs/butler/pushing.html)）。

## 自动更新

`updates` 让应用按各平台的方式自己更新：

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # nsgo keygen 打印的公钥
  # channel: store                    # direct、store、steam 或 none；有 key 时默认 direct，没有时为 none
  # feed: https://example.com/hello/  # appcast 和安装程序所在的地址；默认为 GitHub 上最新的 Release
  # automatic: false                  # 只在要求时检查；默认为 true
  # automatic_downloads: true          # 仅 macOS 的 Sparkle 自动下载；默认为 false
  # interval: 6h                      # 自动检查的间隔，至少一小时；默认为一天
```

1. 运行 `nsgo keygen`。把公钥作为 `updates.key` 提交；私钥放在构建发布的地方的 `NSGO_UPDATES_KEY` 中，比如 CI 的机密。
2. 每次直接分发的构建都会为安装程序签名，并写出 `appcast-<target>.xml`，这是 [Sparkle](https://sparkle-project.org) 格式的更新源。请把它们和安装程序一起上传。
3. `-release-notes notes.md` 在更新提示中加入更新说明。

| 平台 | 更新方式 |
| --- | --- |
| macOS | Sparkle 下载、校验并安装新的磁盘映像；应用菜单中有"检查更新…" |
| Windows | WinSparkle 静默运行新的安装程序 |
| Linux、Android | 应用下载并校验安装包，经用户同意后安装 |
| iOS | 由 App Store 更新 |
| Web | `updater.Check` 提示重新加载新版本 |

### 发布渠道与分阶段推送

- `-release-channel beta` 只向用 `updater.SetChannel(cx, "beta")` 加入的用户提供这个版本。请维护一个合并各渠道条目的 `feed`。
- `-phased-rollout 24h` 每天多覆盖七分之一的用户；手动检查会立即获得。Windows 不支持分阶段推送。

### 渠道

渠道决定由谁更新应用。`-channel` 覆盖 `updates.channel`：

| 渠道 | 用于 | 更新 |
| --- | --- | --- |
| `direct` | GitHub、你的网站、Homebrew 和 winget | 应用自己更新 |
| `store` | 应用商店和 Flathub | 由商店更新（[商店包](stores.md)） |
| `steam` | Steam | 由 Steam 更新（[depot](stores.md#steam-depot)） |
| `none` | Linux 发行版和重新打包者 | 不检查更新 |

不要把直接分发的构建上传到商店。直接发布还会在 `dist/releases` 中写出 Homebrew cask 和 winget 清单。由商店、Flatpak 或 TestFlight 安装的应用会把更新交给它们。

### 在应用中检查

- `updater.Check(cx)` 立即检查，与菜单项相同；`updater.CheckInBackground(cx)` 只在有新版本时提示；`updater.CheckDaily(cx)` 每天最多一次。
- `updater.Status(cx)` 跟踪状态，包括 Linux 和 Android 上的下载进度。
- `updater.SetAutomaticChecks` 和 `updater.SetChannel` 保存用户的选择。
- `updater.CapabilityOf(cx)` 说明这份副本如何更新，不需要网络请求。

开发构建永远不会更新。
