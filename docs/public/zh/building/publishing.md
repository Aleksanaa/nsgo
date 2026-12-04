---
title: 发布与更新
description: 发布到 GitHub 和 itch.io，并让应用通过发布渠道和分阶段推送自动更新。
group: 构建与发布
order: 36
---

## 发布到 GitHub

构建包含 macOS、Windows 或 Linux 目标时，`dist/releases` 还会包含 `install.sh` 和 `install.ps1`，它们从 `release.github` 指定的 GitHub 仓库的 Releases 安装应用；未指定时取应用 Git 远程 `origin` 所在的仓库，两者都没有时 `build` 不写脚本并给出提示。把其中顶层的文件（不含 `miniprogram/` 和 `minigame/`）上传到标签为 `v<version>` 的 Release（`release.tag_prefix` 可替换 `v`，脚本会编码前缀中的 URL 保留字符）：

```sh
gh release create v1.2.0 dist/releases/*.*
```

之后用户用一行命令即可安装或更新应用，构建时会打印出来：

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS 和 Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

在 macOS 上，脚本把应用从磁盘映像复制到 `/Applications`，无写权限时复制到 `~/Applications`；在 Linux 上通过 `sudo` 用 `pacman` 安装 Arch 软件包，否则用 `apt-get` 或 `dpkg` 安装 Debian 软件包；在 Windows 上静默运行安装程序，装到应用已安装的目录。安装前都会先核对校验和。`<NAME>_VERSION`（应用名的大写形式，例如 `HELLO_VERSION=1.1.0`）安装其他版本，`<NAME>_DOWNLOAD_URL` 从镜像下载。

## 发布到 itch.io

在 `nsgo.yaml` 中将 `itch.project` 设为 itch.io 游戏的 `owner/game` 标识。可以按构建目标在 `itch.channels` 中覆盖频道名称。默认频道为 Web 的 `html5`、macOS 的 `osx-<arch>`、Windows 的 `windows-<arch>` 和 Linux 的 `linux-<arch>`。

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

在 CI 中将 `BUTLER_API_KEY` 设为机密变量，然后构建并上传。

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

如果覆盖 `-output` 或 `-version`，两条命令需使用相同的值。工具上传各目标的包目录，并将 itch.io 的版本设为构建版本。NSGo 使用 `PATH` 上的 `butler`，也可从 itch.io 下载固定版本。首次上传 Web 构建后，将 itch.io 游戏类型设为 HTML，并将上传的版本设为可在浏览器中运行。[Butler 文档](https://itch.io/docs/butler/pushing.html)

## 自动更新

`updates` 让应用按所在平台和用户获取它的渠道保持最新：

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # nsgo keygen 打印的公钥
  # channel: store                    # direct、store、steam 或 none；有 key 时默认 direct，没有时为 none
  # feed: https://example.com/hello/  # appcast 和安装程序所在的地址；默认为 GitHub 上最新的 Release
  # automatic: false                  # 只在要求时检查；默认为 true
  # automatic_downloads: true          # 仅 macOS 的 Sparkle 自动下载；默认为 false
  # interval: 6h                      # 自动检查的间隔，至少一小时；默认为一天
```

`nsgo keygen` 打印一对密钥，不写任何文件：把公钥填进 `updates.key` 并提交；私钥不要放进仓库，存进密码管理器，并在构建发布的地方设为 `NSGO_UPDATES_KEY`，例如 GitHub Actions 的 secret。每次 direct 构建都用私钥签名安装程序，并在旁边写出 `appcast-<目标>.xml`：一个 [Sparkle](https://sparkle-project.org) 格式的更新源，应用从 `feed` 下读取它，把 appcast 和安装程序一起上传即可。没有私钥时，`build` 不写 macOS 和 Windows 的 appcast，因为它们只安装签过名的安装程序；Linux 和 Android 应用读到未签名的 appcast 时，打开该 Release 的页面，不安装其中的软件包。

`-release-notes notes.md` 把一份 Markdown 格式的更新说明（例如 changelog 中该版本的一节）写进每个 appcast，渲染为 HTML，文件里原有的 HTML 不保留。Sparkle 和 WinSparkle 在更新对话框中显示它，Linux 和 Android 的更新提示把它作为文本显示在版本号下方，最多 1,500 个字符；应用通过 `core.UpdateCheck.Notes` 读取。

### 发布渠道与分阶段推送

`-release-channel beta` 在该版本的 appcast 条目上写入 `sparkle:channel`，只有通过 `updater.SetChannel` 选择加入 `beta` 的用户才会收到它；其他用户照常收到没有渠道的版本，与 Sparkle 的做法一致。Windows 的 WinSparkle 不读取渠道，因此改用该渠道自己的 appcast，即 `appcast-<target>.xml` 旁边的 `appcast-<target>-beta.xml`，用户选择加入后从下次启动起读取。构建只写出本次发布的 appcast，所以使用渠道需要一个自己维护的 `feed`：macOS、Linux 和 Android 把渠道的条目合并进该目标的 appcast；Windows 渠道的 appcast 也要保留默认渠道的版本，这样 beta 用户仍能收到更新的稳定版。

`-phased-rollout 24h` 把该版本分七组推送给安装副本，从条目的 `pubDate` 起每过一个间隔多放开一组，与 Sparkle 的 `sparkle:phasedRolloutInterval` 相同：macOS、Linux 和 Android 的自动检查等到所在的组，手动 `updater.Check` 则立即收到。WinSparkle 不支持分阶段推送，所以 Windows 会推送给所有人。

| 目标 | direct 构建的更新方式 |
| --- | --- |
| macOS | `build` 打进应用的 Sparkle 每天检查，提示新版本，下载磁盘映像，校验签名，安装并重启应用；默认的应用菜单里有「检查更新…」，自己设置菜单的应用用 `updater.Check` 加上这一项 |
| Windows | 放在可执行文件旁的 WinSparkle 同样如此，WinSparkle 有该语言时用应用启动时显示的语言，并静默运行安装程序，由它启动新版本 |
| Linux、Android | 应用读取自己的 appcast，用户选择更新后将签名软件包流式下载到磁盘并校验，同时通过 `updater.Status` 与平台任务进度反馈进度，再通过 `pkexec dpkg`、`pkexec pacman`（`.pkg.tar.gz`/`.pkg.tar.zst`）、原子替换 AppImage 后重启，或交给 Android 的软件包安装器；其余安装方式或未签名的 appcast 改为打开该 Release 的页面 |
| iOS | 应用查询负责更新它的 App Store，并打开其中的页面 |

已发布的独立网页应用通过 `updater.Check(cx)` 比较当前版本与重新获取的 `nsgo.json`，确认后重新加载；版本号不变但构建文件变化也能被发现。此路径不需要 appcast 密钥；显式的 `none`/`steam` 渠道仍禁用检查，嵌入宿主自行管理重新加载。小程序使用平台的更新管理器，下载准备就绪后才重启。这些目标在应用调用 updater 时检查，小程序的检查和下载时机由平台决定，不提供自动检查偏好的设置。自行处理 `cx.CheckForUpdates` 时，用 `UpdateCheck.Restart` 判断可通过重启应用的更新；平台可能不提供版本名称。

### 渠道

渠道决定由谁更新应用。`-channel` 在单次构建中替换 `updates.channel`，所以同一个项目可以为每个渠道各构建一次：

| 渠道 | 用于 | 构建出的包 |
| --- | --- | --- |
| `direct` | GitHub、网站，以及直接安装 Release 文件的 Homebrew cask 和 winget | 按上表自行更新 |
| `store` | App Store、Mac App Store、Microsoft Store、Google Play、Flathub 和其他应用商店 | 即[商店包](stores.md)，不带自行下载安装的更新器；iOS 和 macOS 无需密钥，查询各自的 App Store，Google Play 安装的应用可调用 Play 的原生更新流程 |
| `steam` | Steam | 生成由 Steam 更新的 [depot 目录](stores.md#steam-depot) |
| `none` | Linux 发行版，以及重新打包应用的人 | 不检查更新 |

应用商店会拒绝自行更新的应用，所以上传 `store` 构建，不要上传 direct 构建。包含 macOS 或 Windows 安装程序的每次 direct 发布还会写出 Homebrew cask（`dist/releases/homebrew/<name>.rb`，声明 `auto_updates true` 及已构建磁盘映像的校验和与下载地址）和 winget 多文件清单（`dist/releases/winget/<id>.yaml`、`<id>.installer.yaml` 和 `<id>.locale.en-US.yaml`，对应已构建的 NSIS 安装程序）。凡是系统能说明应用由谁安装的地方，应用也会检查：其他商店安装的 Android 应用、Flatpak 或 Snap，以及 TestFlight 构建都由各自的商店更新。Google Play 安装的应用手动调用 `updater.Check` 时，会请求 Play In-App Updates 在允许时提供即时更新流程；同意、下载、安装和重启均由 Play 处理，开发构建不会进入该流程。独立 Android 安装包自带 SDK，[嵌入宿主](../embedding.md#android) 则通过 Gradle 提供。

### 在应用中检查

`updater.Check(cx)` 如同“检查更新…”菜单项，检查并显示结果；`updater.CheckInBackground(cx)` 只在有新版本时提示，`updater.CheckDaily(cx)` 也是如此，但每天至多检查一次，或按 `updates.interval` 的间隔，该间隔也用于 Sparkle 和 WinSparkle。`updater.Status(cx)` 在 Linux 和 Android 上读取实时下载与安装进度。`automatic` 开启时，Linux、direct Android 构建及 Apple App Store 构建在启动时和用户回到应用时这样检查；检查失败（例如离线）时，一小时后再试。开发构建从不更新。 在 Steam 构建中，这三个函数不会触发更新检查。

`updater.CapabilityOf(cx)` 无需网络请求即可说明此副本由谁更新：`ManagedSelf`、`ManagedPage`、`ManagedDevelopment`、`ManagedChannel`、`ManagedStore`（`Store` 给出商店名称），或 `ManagedUnavailable`。开发版本、禁用的渠道和商店安装会显示各自的原因；只有更新源错误、已打包的更新组件加载失败等实际故障才设置 `core.UpdateCheck.Err`。

在绑定中读取 `updater.Status(cx)`，即可跟踪 `Capability`、`AutomaticChecks`、`AutomaticDownloads`、`Channel`、`Available`、`Notes` 和 `LastCheck`，在 Linux 和 Android 上还能跟踪更新的 `Phase`、`Loaded` 和 `Total`（进度条可用 `Fraction()`）。`updater.SetAutomaticChecks(cx, on)` 保存用户的选择，并在运行时改变每日检查；Sparkle 和 WinSparkle 使用各自的设置，Linux、Android 和 iOS 使用私有存储分区。`updater.SetAutomaticDownloads(cx, on)` 仅支持 macOS，初始值来自 `updates.automatic_downloads`；其他平台报告 false 并忽略该设置。不支持更新或由外部分发渠道管理的版本将两个设置都报告为 false。`updater.SetChannel(cx, "beta")` 让用户加入某个[发布渠道](#发布渠道与分阶段推送)，传 `""` 则回到默认渠道；渠道名的规则与 `-release-channel` 相同，其他名称会被记录到日志并忽略。Sparkle 保存在应用的 user defaults 中，WinSparkle 保存在其注册表键中，Linux 和 Android 保存在私有分区中；商店、开发、已禁用更新的构建以及 Apple App Store 构建忽略该设置并报告 `""`。WinSparkle 在发现更新的回调后读取 appcast，取得状态所需的版本说明，安装仍由 WinSparkle 决定。Linux 在启动时确认 Debian 或 Arch 软件包是否拥有可执行文件，以及应用是否运行于 AppImage；这些副本报告 `ManagedSelf`，其他未受支持的软件包或解压副本在首次检查之前就会报告 `ManagedPage`。
