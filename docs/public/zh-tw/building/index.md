---
title: 建置
description: 為每個目標建置應用的發佈套件，並找到要分發的檔案。
group: 建置與發佈
order: 30
---

```sh
go tool nsgo build
```

`build` 會為 `nsgo.yaml` 列出的每個目標平台產生經過裁剪（stripped）的發佈封裝檔，輸出至 `dist/<name>-<version>-<target>`：包含 `.app`、`.ipa`、`.apk`、Windows 與 Linux 的目錄，或是網站檔案。`-target` 會取代該列表，其中 `all` 代表所有僅需 Go 與 Xcode 即可建置的目標；若系統已安裝 Android NDK，可加上 `android_x64`；[小程式](../extensions.md)可指定 `miniprogram`，或單獨指定 `miniprogram_wechat`、`miniprogram_qq`、`miniprogram_alipay` 或 `miniprogram_douyin`；[小遊戲](../extensions.md)可指定 `minigame`，或單獨指定 `minigame_wechat` 或 `minigame_douyin`；[鴻蒙](../extensions.md)則可使用 `harmonyos`，三者皆為實驗性。`-run` 會啟動為本機建置的封裝檔，或將其安裝至由 `-device` 選定的 iPhone、模擬器或 Android 裝置上。

所有用於發佈的檔案皆會彙整於 `dist/releases`，這是唯一需要檢視的目錄：

| `dist/releases` 中的檔案 | 用途 |
| --- | --- |
| `*.dmg`、`*-setup.exe`、`*.deb`、`*.pkg.tar.gz`、`*.AppImage` | 適用於 macOS、Windows 與 Linux 的[安裝程式](installers.md) |
| `*.AppImage.zsync` | 供 AppImageUpdate 與相容啟動器使用的差異更新控制檔 |
| `*-ios.ipa`、`*-tvos.ipa`、`*.apk` | 適用於商店或實機的 iOS、tvOS 與 Android 封裝檔 |
| `*.pkg`、`*.msix`、`*.aab`、`*.flatpak`、`*.tar.gz` 與 `flatpak/` | `store` 渠道建置出的[商店封裝檔](stores.md) |
| `install.sh`、`install.ps1` | 用於從 [GitHub Releases](publishing.md#在-github-上發佈) 安裝應用程式的腳本 |
| `appcast-<target>.xml` | 應用程式讀取的[更新](publishing.md#更新)訂閱源（feed） |
| `homebrew/<name>.rb`、`winget/` | 直接發佈用的 [Homebrew cask 與 winget 清單](publishing.md#渠道) |
| `*-web.zip` | 網站壓縮檔，解壓後即可直接作為靜態網站提供服務 |
| `miniprogram/<platform>/` | 各平台的小程式專案，可直接透過對應開發者工具上傳 |

每個檔案皆以 `<name>-<version>-<system>-<arch>` 命名（例如 `hello-1.2.0-windows-x64-setup.exe`），方便使用者在發佈頁面上找到符合自己系統的檔案，且旁邊都會附帶對應的 `.sha256` 檢查碼檔案。建置不同版本時會先清空該目錄；相同版本的建置（包含在其他機器上建置）則會累加至同一目錄中。模擬器與 watchOS 的封裝檔則保留在各自原有的 `dist/<name>-<version>-<target>` 目錄下。

網站目錄在預壓縮檔案比原始模組小時，會包含 `.wasm.br` 與 `.wasm.gz`。在支援預壓縮檔案的主機上請啟用此功能，並於原始 `.wasm` 網址路徑下以 `Content-Type: application/wasm`、對應的 `Content-Encoding` 以及 `Vary: Accept-Encoding` 提供服務。原始模組本身亦可在任何靜態主機上運作。[在網頁上發佈](../web.md)涵蓋語意標題、瀏覽器連結、單頁中繼資料與 CDN 載入。

## 終端機模式

使用 `go tool nsgo dev -target tui` 可在互動式終端機中執行應用程式。`go tool nsgo test -target tui` 則會透過 `nsgotest.Main` 在終端機中執行測試，每個測試行程執行一個應用程式。終端機決定整體尺寸：每個字元儲存格代表 8 × 16 版面配置點。請明確選擇應用程式的樣式；各元件仍保有其原有的形式與尺寸。`examples/tui` 示範了輸入欄位、按鈕、快捷鍵與視窗調整大小。

使用 `go tool nsgo build -target tui_macos_arm64`（或對應的 `tui_macos_x64`、`tui_windows_arm64`、`tui_windows_x64`、`tui_linux_arm64` 或 `tui_linux_x64`）可建置主控台執行檔。`tui` 建置/檢查群組包含這六種目標，`all` 群組亦同。每個套件目錄內含執行檔與資源，沒有圖形介面安裝程式。這六種目標皆可僅憑 Go 工具鏈完成建置；唯一的例外是連結了宣告 macOS 函式庫之套件的 macOS 終端建置：在 Mac 上會對這些函式庫進行臨時（ad hoc）簽署，在其他主機上則依發佈時的原樣封裝，因此 arm64 函式庫必須已經簽署。

此後端支援儲存格文字、背景、實線邊框、裁剪、捲動、焦點與文字編輯。它使用終端機本身的字型與顏色；包含 Mac 在內，Control 皆為 `mod` 鍵。Ctrl+C 在編輯器內會執行複製，若無任何繫結或編輯器接手則會結束程式。括號貼上（bracketed paste）會直接插入文字而不觸發快捷鍵，剪貼簿僅限於行程內部使用。畫布、圖片、媒體、原生託管元件、系統選單/警告對話框、動畫、縮放、雙向文字塑形、開頭/中間省略號與系統剪貼簿橋接目前尚未實作。`base/terminal` 仍是用於嵌入 GUI 應用程式中的終端機控制項。

當 `nsgo dev` 接管終端機時，工具與應用程式的診斷訊息會輸出至 `.nsgo/tui.log`。結束時會先還原螢幕、游標與終端機模式再返回 shell。終端機測試截圖是透過固定的可攜式字型將儲存格光柵化而得，而非直接擷取終端機模擬器畫面；對於該字型缺少的 Unicode 字元，請使用文字斷言進行測試。

## 授權聲明

`nsgo build` 會在獨立封裝檔的資源中放入 `THIRD_PARTY_NOTICES.txt`。其中收錄了該目標所使用之 Go 模組、Go 執行階段，以及 NSGo 內建 Java 或 JavaScript 執行階段的授權條款全文。網頁建置會像其他資源一樣以內容雜湊命名該檔案。呼叫 `core.ThirdPartyNotices()` 可在應用程式內的致謝畫面顯示相同文字。在開發模式、測試以及嵌入式函式庫建置中，該函式會回傳空字串。[原生函式庫宣告](../native-libraries.md)會將其原始授權條款加入同一份聲明中。

預設情況下，未知或缺少第三方授權會導致建置失敗，偵測到 Copyleft 授權則會發出警告。列於應用程式 Go 工作區（`go.work`）中的模組會與應用程式自身模組一同視為第一方程式碼：其中包含的任何授權檔案皆會被收錄，且不會觸發第三方授權檢查。可將任一規則設為 `error` 或 `warn`。`allow` 清單可將精確匹配的模組路徑豁免於這兩項規則，同時仍保留建置時找到的授權全文。

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## 嵌入其他應用程式

`-embed` 可將應用程式打包以供你自己的 iOS 或 Android 應用程式嵌入：產出為 XCFramework（加上 `-dynamic` 時則包含動態框架）或 AAR，由宿主透過 `NSGoView` 或 `NsgoView` 顯示畫面。Go 桌面程式可透過 `nsgo.NewView` 顯示應用程式，網頁則可透過網站產出的 `nsgo.js` 載入（主機位址為頁面自身位址或 `nsgo.yaml` 中 `web.host` 所指定的位址）。版本庫中的 `examples/embed-*` 展示了各種平台的範例；[嵌入指南](../embedding.md)則涵蓋宿主端的整合細節。
