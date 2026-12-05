---
title: 小工具
description: 在主螢幕、鎖定螢幕、Mac 桌面和 Android 啟動器上顯示應用程式的檢視。
group: 平台功能
order: 74
---

無論應用程式是否在執行，小工具都能在 iPhone、iPad、Mac 和 Android 上顯示應用程式的概覽。

## 小工具種類

在 `nsgo.yaml` 中宣告每種小工具：

```yaml
widgets:
  - kind: counter
    name: Counter                 # 顯示在系統的小元件庫中
    description: Shows the count.
    families: [small, medium, circular]  # 另有 large、extra_large、rectangular 和 inline
# apple: { app_group: group.dev.example.hello }  # 共享 App Group，預設為 group.<id>
```

`build` 用 Xcode 的 Swift 編譯器編譯 Apple 小工具擴充；Android 以應用程式小部分顯示同樣的內容。`name` 和 `description` 可以是文字鍵，用於翻譯。

Mac App Store 建置需要 `apple.app_group`，以及 `sign.macos_profile` 和 `sign.widgets_profile` 描述檔案（[應用程式商店](building/stores.md)）。

## 時間線

`widget.Update` 設定某種小工具顯示的內容，它是一組條目，系統到時間就切換，不需要應用程式：

```go
err := widget.Update("counter", widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Count", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Text{Content: strconv.Itoa(n), Style: widget.Style{FontSize: 44, FontWeight: core.FontWeightBold}},
	}},
})
```

- `Date` 為零值表示現在。
- `Entry.Families` 給某個尺寸單獨的檢視；`Entry.URL` 在點按時開啟應用程式。
- 在後臺時，iOS 每天只允許幾十次更新。
- `widget.Available` 說明小工具是否可用；它可以在 `nsgo.Run` 之前執行。

## 檢視

小工具的檢視按 SwiftUI 的方式版面配置：`Text`、`Symbol`、`Image`、`Column`、`Row`、`Stack`、`Spacer`、`Divider`、`Rectangle`、`Progress`、`Gauge` 和 `Date`，`Date` 的 `Timer` 和 `Relative` 格式會自己計時：

```go
widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Next hour in", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Date{Time: hour, Format: widget.Timer, Style: widget.Style{TextStyle: widget.Title2, FontVariant: core.FontTabularNums}},
		widget.Progress{Value: 0.4, Style: widget.Style{Color: widget.Accent}},
	}},
}
```

`widget.Primary`、`Secondary` 和 `Accent` 跟隨外觀。

## 按鈕

`widget.Button` 在 iOS 17、macOS 14 及以上執行 `widget.OnAction`，不開啟應用程式。請在 `main` 中、`nsgo.Run` 之前註冊處理函式，並在返回前呼叫 `widget.Update`：

```go
widget.Button{Action: "refresh", Children: []widget.View{
    widget.Text{Content: "Refresh"},
}}
```

## Android

啟動器根據小工具的大小選擇尺寸。連結透過 `url_schemes` 中的 scheme 開啟應用程式。未來的條目在後臺可能延遲。圖片請用 `Image`，因為只繪製常見符號。嵌入的宿主沒有小工具。
