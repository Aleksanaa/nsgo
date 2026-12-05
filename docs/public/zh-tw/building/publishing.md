---
title: 發佈與更新
description: 在 GitHub 和 itch.io 上發佈，並透過渠道和分階段推送讓應用程式自動更新。
group: 建置與發佈
order: 86
---

## 發佈到 GitHub

桌面建置會在 `dist/releases` 中寫出 `install.sh` 和 `install.ps1`，它們從 `release.github` 指定的 GitHub 儲存庫（或 Git 遠端 `origin`）安裝。上傳這次發佈的檔案：

```sh
gh release create v1.2.0 dist/releases/*.*
```

使用者用一行命令安裝或更新，建置時會列印出來：

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS 和 Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

指令碼先校驗校驗和，再使用磁碟映像、Linux 包管理器或靜默的 Windows 安裝程式。`HELLO_VERSION=1.1.0`（你的應用程式名大寫）指定版本。

## 發佈到 itch.io

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

設定好 `BUTLER_API_KEY` 後，建置並上傳：

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

第一次上傳 Web 版後，在 itch.io 上把遊戲型別設為 HTML（[Butler](https://itch.io/docs/butler/pushing.html)）。

## 自動更新

`updates` 讓應用程式按各平台的方式自己更新：

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # nsgo keygen 列印的公鑰
  # channel: store                    # direct、store、steam 或 none；有 key 時預設 direct，沒有時為 none
  # feed: https://example.com/hello/  # appcast 和安裝程式所在的地址；預設為 GitHub 上最新的 Release
  # automatic: false                  # 只在要求時檢查；預設為 true
  # automatic_downloads: true          # 僅 macOS 的 Sparkle 自動下載；預設為 false
  # interval: 6h                      # 自動檢查的間隔，至少一小時；預設為一天
```

1. 執行 `nsgo keygen`。把公鑰作為 `updates.key` 提交；私鑰放在建置發佈的地方的 `NSGO_UPDATES_KEY` 中，比如 CI 的機密。
2. 每次直接分發的建置都會為安裝程式簽署，並寫出 `appcast-<target>.xml`，這是 [Sparkle](https://sparkle-project.org) 格式的更新源。請把它們和安裝程式一起上傳。
3. `-release-notes notes.md` 在更新提示中加入更新說明。

| 平台 | 更新方式 |
| --- | --- |
| macOS | Sparkle 下載、校驗並安裝新的磁碟映像；應用程式選單中有"檢查更新…" |
| Windows | WinSparkle 靜默執行新的安裝程式 |
| Linux、Android | 應用程式下載並校驗安裝套件，經使用者同意後安裝 |
| iOS | 由 App Store 更新 |
| Web | `updater.Check` 提示重新載入新版本 |

### 發佈渠道與分階段推送

- `-release-channel beta` 只向用 `updater.SetChannel(cx, "beta")` 加入的使用者提供這個版本。請維護一個合併各渠道條目的 `feed`。
- `-phased-rollout 24h` 每天多覆蓋七分之一的使用者；手動檢查會立即獲得。Windows 不支援分階段推送。

### 渠道

渠道決定由誰更新應用程式。`-channel` 覆蓋 `updates.channel`：

| 渠道 | 用於 | 更新 |
| --- | --- | --- |
| `direct` | GitHub、你的網站、Homebrew 和 winget | 應用程式自己更新 |
| `store` | 應用程式商店和 Flathub | 由商店更新（[商店套件](stores.md)） |
| `steam` | Steam | 由 Steam 更新（[depot](stores.md#steam-depot)） |
| `none` | Linux 發行版和重新打包者 | 不檢查更新 |

不要把直接分發的建置上傳到商店。直接發佈還會在 `dist/releases` 中寫出 Homebrew cask 和 winget 清單。由商店、Flatpak 或 TestFlight 安裝的應用程式會把更新交給它們。

### 在應用程式中檢查

- `updater.Check(cx)` 立即檢查，與選單項相同；`updater.CheckInBackground(cx)` 只在有新版本時提示；`updater.CheckDaily(cx)` 每天最多一次。
- `updater.Status(cx)` 跟蹤狀態，包括 Linux 和 Android 上的下載進度。
- `updater.SetAutomaticChecks` 和 `updater.SetChannel` 儲存使用者的選擇。
- `updater.CapabilityOf(cx)` 說明這份副本如何更新，不需要網路請求。

開發建置永遠不會更新。
