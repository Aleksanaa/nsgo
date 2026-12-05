---
title: 建置
description: 為每個目標建置發佈套件，並找到要分發的檔案。
group: 建置與發佈
order: 80
---

## 建置

```sh
nsgo build
```

`build` 為 `nsgo.yaml` 的 `build.targets` 中的每個目標建置發佈套件。

- `-target` 選擇其他目標；`all` 表示只需要 Go 和 Xcode 的所有目標。
- 試驗性目標：`miniprogram` 和[小程式](mini-programs.md)、`minigame` 和[小遊戲](mini-games.md)，以及[鴻蒙](harmonyos.md)的 `harmonyos`。`android_x64` 需要 Android NDK。
- `-run` 在本機啟動建置結果，或安裝到 `-device` 選擇的裝置上。

## 要分發的檔案

所有檔案都放在 `dist/releases`：

| `dist/releases` 中 | 內容 |
| --- | --- |
| `*.dmg`、`*-setup.exe`、`*.deb`、`*.pkg.tar.gz`、`*.AppImage` | macOS、Windows 和 Linux 的[安裝程式](installers.md) |
| `*.AppImage.zsync` | AppImageUpdate 和相容啟動器使用的差量更新控制檔案 |
| `*-ios.ipa`、`*-tvos.ipa`、`*-watchos.ipa`、`*.apk` | iOS、tvOS、watchOS 和 Android 的套件，用於商店或裝置 |
| `*.pkg`、`*.msix`、`*.aab`、`*.flatpak`、`*.tar.gz` 和 `flatpak/` | `store` 建置的[商店套件](stores.md) |
| `install.sh`、`install.ps1` | 從 [GitHub Releases](publishing.md#發佈到-github) 安裝應用程式的指令碼 |
| `appcast-<目標>.xml` | [自動更新](publishing.md#自動更新)的應用程式讀取的更新源 |
| `homebrew/<name>.rb`、`winget/` | direct 發佈的 [Homebrew cask 與 winget 清單](publishing.md#渠道) |
| `*-web.zip` | 網站，解壓後原樣部署即可 |
| `miniprogram/<平臺>/` | 各小程式的專案，用對應開發者工具上傳 |
| `minigame/<平臺>/` | 各小遊戲的專案，用對應開發者工具上傳 |

檔名是 `<name>-<version>-<system>-<arch>`，比如 `hello-1.2.0-windows-x64-setup.exe`，每個檔案旁邊有一個 `.sha256`。建置另一個版本時會先清空這個目錄。

Web 建置包含預壓縮的 `.wasm.br` 和 `.wasm.gz`；怎樣提供它們見[發佈 Web 應用程式](../web.md)。

## 固定的打包下載

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` 列出 `build` 打包時要下載的檔案，以及它們的 URL 和校驗和。離線 CI 中，把它們放進一個目錄，並讓 `NSGO_DOWNLOADS_DIR` 指向它。這不包括 Go 模組和[程式庫的原生檔案](../libraries.md#go-包中的原生函式庫)。

## 終端機

`nsgo dev -target tui` 在終端機中執行應用程式，`nsgo build -target tui_macos_arm64`（或其他 `tui_` 目標）建置命令列可執行檔案。一個字元格是 8×16 點。文字、邊框、捲動、焦點和編輯可用；畫布、圖片、媒體和動畫暫不支援。`dev` 佔用終端機時，日誌寫入 `.nsgo/tui.log`。見 `examples/tui`。

## 許可證宣告

`build` 把 `THIRD_PARTY_NOTICES.txt` 放進安裝套件，包含應用程式連結的所有內容的許可證。`core.ThirdPartyNotices()` 返回它，可用於致謝介面。

未知許可證會讓建置失敗，copyleft 許可證會警告。可以修改規則，或放行你審查過的模組：

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## 嵌入其他應用程式

`-embed` 把應用程式打包給你自己的 iOS 或 Android 應用程式，生成 XCFramework 或 AAR。見[嵌入](../embedding.md)。
