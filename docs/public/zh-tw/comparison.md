---
title: 與其他框架比較
description: NSGo 與 NSH、MyGo 等 UI 框架相比處在什麼位置，又放棄了什麼。
order: 2
---

NSGo 做了三個選擇：用 Go 編寫應用程式，每個平台用自己的檢視繪製，一套程式碼覆蓋手機、桌面和 Web。

## 一覽

| 框架 | 語言 | 繪製方式 | 目標平台 |
| --- | --- | --- | --- |
| NSGo | Go；TSX 用 NSGo TSX | 各平台自己的檢視 | iOS、輕 App、tvOS、watchOS、Android、macOS、Windows、Linux、Web；鴻蒙、小程式和小遊戲（試驗性） |
| [NSH](https://nsh.dev) | Rust、TSX | 各平台自己的檢視 | iOS、Android、macOS、Windows、Linux、Web、GPUI 應用程式、終端機；鴻蒙和微信小程式靠社群實現 |
| [MyGo](https://github.com/egoist/mygo) | Go、網頁 | 自己的 GPU 渲染器，或系統 WebView | macOS、Windows、Linux、iOS、Android、Web |
| [Fyne](https://fyne.io)、[Gio](https://gioui.org) | Go | 自己的渲染器 | 桌面、手機、Web |
| [Wails](https://wails.io) | Go、網頁 | 系統 WebView | 桌面；v3 試驗性支援 iOS、Android 和 Web 伺服器建置 |
| [Flutter](https://flutter.dev) | Dart | 自己的渲染器 | 手機、桌面、Web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | 自己的渲染器；Android 上為 Compose | 手機、桌面、Web |
| [React Native](https://reactnative.dev) | JavaScript、TSX | 各平台自己的檢視 | iOS、Android；其他平台靠社群實現 |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | 各平台自己的控制項 | iOS、Android、macOS、Windows |
| [Avalonia](https://avaloniaui.net) | C# | 自己的渲染器 | 桌面、手機、Web |
| [Qt](https://www.qt.io) | C++、QML | 自己的渲染器 | 桌面、手機、Web（WebAssembly）、嵌入式裝置 |
| [Electron](https://www.electronjs.org)、[Tauri](https://tauri.app) | 網頁；Tauri 另用 Rust | 內建的 Chromium；Tauri 用系統 WebView | 桌面；Tauri 也支援手機 |

## 優勢

- **原生檢視**：文字、輸入、選擇、捲動、無障礙和選單都是平台自己的。
- **小而快**：在[效能測試](https://nsgo.dev/benchmarks/)中，計數器應用程式在桌面上打包約 8 MB，啟動最快。
- **只有 Go**：沒有 C、沒有 cgo，也沒有 JavaScript 引擎。
- **一臺 Mac 建置所有平台**：Go 和 Xcode 就能建置每個目標，不需要 Android SDK 或 Windows 工具鏈。
- **一條命令生成所有發佈檔案**：簽署的安裝程式、商店包和[自動更新](building/publishing.md#自動更新)（[建置](building/index.md)）。
- **可嵌入**現有的 iOS、Android、桌面和 Web 應用程式（[嵌入](embedding.md)）。
- **迭代快**：儲存即重新建置並重啟應用程式（[執行與除錯](debugging.md)）。
- **一套測試**像使用者一樣操作，可無視窗執行，也可在各平台執行（[測試](testing.md)）。
- **內建**[在地化](localization.md)、[用 Go 寫著色器](canvas.md#著色器)，以及透過 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) 使用 TSX。
- **2D 與 3D 遊戲**：透過 [NSGo Game](https://nsgo.dev/game/) 用 Go 開發跨平台 2D 和 3D 遊戲，涵蓋 macOS、iOS、Windows、Linux、Android、Web 以及微信和抖音[小遊戲](building/mini-games.md)。
- **小程式**：支援微信、QQ、支付寶和抖音，自動將大型 WebAssembly 模組拆分到多個分包以符合 2 MB 主包限制（[小程式](building/mini-programs.md)）。

## 劣勢

- **生態還小**：元件、範例和問答都不多。
- **各平台略有差異**，原生檢視都是這樣，所以要在每個平台上檢查應用程式。
- **TSX 是解釋執行的**，比 React Native 或 Electron 的引擎慢。

## NSH

NSGo 移植了 NSH 的設計（[現狀](index.md#現狀)）。

- **選 NSGo**：想用 Go 而不是 Rust 或 TSX，想在一臺 Mac 上建置所有平台，或者需要 NSGo 新增的能力：Go 著色器、圖示、終端機、視窗、托盤圖示和帶樣式的 `ui`。
- **選 NSH**：想要更成熟的專案、它的 GPUI 後端，或 32 位 Android。

## MyGo

兩者都是不用 cgo 的 Go，並覆蓋桌面、手機和 Web。MyGo 每幀在 GPU 上自己繪製介面，或在系統 WebView 中承載網頁；NSGo 更新平台原生檢視。

- **選 MyGo**：希望用 GPU 繪製出各處完全一致的介面，或者需要呼叫 Go 的網頁檢視。
- **選 NSGo**：需要平台原生檢視以及系統的文字、輸入和無障礙體驗，需要[小程式](building/mini-programs.md)和[小遊戲](building/mini-games.md)，或者想用 [NSGo Game](https://nsgo.dev/game/) 開發多平台 2D 和 3D 遊戲。

## 其他框架

- **Fyne 和 Gio**（Go）自己繪製一切，看起來不像原生。
- **Wails**（Go）在桌面上用系統網頁檢視顯示網頁，v3 試驗性支援 iOS、Android 和 Web 伺服器建置。
- **Flutter 和 Compose Multiplatform** 自己繪製每個畫素：成熟，各處一致，但不是原生。
- **React Native** 同樣驅動原生檢視，生態最大，以手機和 JavaScript 為中心。
- **.NET MAUI** 用 C# 封裝原生控制項，不支援 Linux 和 Web。**Avalonia** 自己繪製。
- **Qt** 成熟，覆蓋桌面、手機、Web（WebAssembly）和嵌入式裝置，使用 C++ 或 QML。
- **Electron 和 Tauri** 顯示網頁，代價是記憶體和網頁的手感。

## 如何選擇

想用一套 Go 程式碼在手機、桌面和 Web 上做原生應用程式，並且能接受早期專案，就選 NSGo。如果需要儘快在穩定的 API 上發佈，選成熟的框架：手機用 Flutter 或 React Native，桌面用 Wails 或 Tauri。
