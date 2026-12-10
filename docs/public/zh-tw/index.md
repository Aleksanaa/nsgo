---
title: 簡介
description: NSGo 是什麼、執行在哪些平台上，以及從哪裡開始。
order: 1
---

NSGo 是一個用 Go 編寫的跨平台原生 UI 框架。用 Go 寫一次應用程式，每個平台都用自己的檢視來繪製它。

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

應用程式是一個 Go main 套件。元件返回元素，比如檢視、文字和 `ui` 中的控制項。狀態存放在 訊號 裡，訊號 變化時只有讀取它的地方會更新。同一個應用程式也可以藉助 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) 用 TSX 和 Tailwind 類名編寫。

## 執行在哪裡

| 平台 | 繪製方式 |
| --- | --- |
| iOS 與輕 App（App Clip） | UIKit 與 Core Text |
| tvOS | UIKit，由遙控器焦點驅動 |
| watchOS | SwiftUI 與 Core Graphics |
| Android | Android View |
| macOS | AppKit 與 Core Text |
| Windows | Direct2D 與 DirectWrite |
| Linux | GTK 4、Pango 與 Cairo |
| Web | 由 WebAssembly 驅動的 DOM 元素 |
| 鴻蒙，試驗性 | ArkUI |
| [小程式](building/mini-programs.md)，試驗性 | 微信、QQ、支付寶和抖音各自的檢視 |
| [小遊戲](building/mini-games.md)，試驗性 | 由 Go 繪製檢視的畫布 |

每個目標都能在裝有 Go 的 Mac 上建置，Apple 平台另需 Xcode。`nsgo` 工具負責建立、執行、測試和打包應用程式。針對小程式，`nsgo build` 會自動將大型 WebAssembly 模組拆分到多個分包，以符合 2 MB 的主包限制。

對於 2D 和 3D 遊戲，[NSGo Game](https://nsgo.dev/game/) 支援用 Go 開發多平台遊戲，涵蓋 macOS、iOS、Windows、Linux、Android、Web 以及微信和抖音[小遊戲](building/mini-games.md)。

Go 引擎掌管應用程式的狀態、樣式、版面配置和文字。每次更新產生一批變化，由一層很薄的後端應用到平台的檢視上。

## 現狀

接下來的計畫記錄在[路線圖](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)中。NSGo 把 [Native Shell](https://github.com/longbridge/nsh) 的設計移植到了 Go。

## 從哪裡開始

按這個順序讀，每一步只需要前面幾步的知識。

1. **[環境設定](getting-started.md)**：安裝 `nsgo`，建立並執行一個應用程式。
2. **[待辦事項應用程式](tutorials/todo.md)**：狀態、清單和測試，大約十分鐘。之後是[筆記應用程式](tutorials/notes.md)和[從網路載入的清單](tutorials/repos.md)。
3. **核心概念**：先讀[元件與狀態](components.md)、[版面配置](layout.md)和[樣式](styles.md)，其餘的用到時再看。
4. **[元件](ui.md)**：`ui` 中的控制項，附線上演示。`base` 是同一批控制項的無外觀形式，供元件作者使用。
5. **[執行與除錯](debugging.md)** 和 **[測試](testing.md)**。
6. **平台功能**：應用程式需要時再看，比如[檔案](files.md)、[網路](networking.md)和[通知](notifications.md)。
7. **[建置與發佈](building/index.md)**：安裝套件、簽署、應用程式商店和 Web。

為別人的應用程式撰寫元件見[撰寫元件](authoring/index.md)，參與 NSGo 本身的開發見[參與專案](contributing.md)。[線上體驗](https://nsgo.dev/gallery/)可以在瀏覽器中檢視全部元件。

程式碼範例中，`cx` 是元件收到的 `*core.Scope`；除非頁面另有說明，程式碼塊都是元件中的片段。
