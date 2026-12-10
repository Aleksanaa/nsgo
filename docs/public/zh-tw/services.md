---
title: 平台服務
description: 提醒框、剪貼簿、連結與檔案、選單、應用程式生命週期、電池、方向和手勢。
group: 平台功能
order: 62
---

## 提醒框與剪貼簿

`cx.ShowAlert` 顯示系統的提醒框或操作表，並以按下的操作的下標作答：

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "刪除這個檔案？",
	Message: "此操作無法撤銷。",
	Actions: []core.AlertAction{
		{Label: "取消", Role: core.AlertCancel},
		{Label: "刪除", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

讀寫剪貼簿；讀取是非同步應答的：

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` 和 `ReadClipboardImage` 處理圖片。
- 在桌面上，`WriteClipboardFiles` 像檔案管理器一樣複製檔案：

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- 在 macOS 和 Windows 上，`ReadClipboardItems` 和 `WriteClipboardItems` 儲存和恢復剪貼簿上的所有格式；`ClipboardChangeCount` 檢測新的複製。

## 開啟連結與檔案

`cx.OpenURL` 在瀏覽器或對應的應用程式中開啟連結。`core.CheckURL` 檢查 URL 是否可以開啟：

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("沒有應用能開啟這個連結。")
		}
	})
}
```

- `cx.OpenFile` 用預設應用程式開啟檔案。
- `cx.Share` 顯示檔案或文字的分享面板：

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "來自 NSGo 的筆記",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` 接收其他應用程式分享給你的內容（[接收分享](building/integration.md#接收-ios-分享)）。
- 在桌面上，`desktop.RevealFile` 在訪達或資源管理器中顯示檔案，`desktop.TrashFile` 把它移到廢紙簍。
- `desktop.QuickLook` 在 macOS、Windows 和 GNOME 上預覽檔案：

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` 為選中的文字顯示 macOS 詞典：

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// 在選單項或快捷鍵中：
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## 原生選單圖示

`desktop.MenuItem.Icon` 在應用程式選單、程式塢選單、托盤選單和彈出選單中顯示圖示。單色 SVG 跟隨選單的文字顏色。

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "檔案",
	Items: []desktop.MenuItem{
		{Label: "開啟資料夾…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "匯出", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## 生命週期與裝置

- `cx.Env().Lifecycle()` 說明應用程式處於活躍、非活躍還是後臺。
- `cx.OnQuit` 在應用程式退出時儲存工作，有 200 毫秒完成：

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` 可以取消或推遲退出，比如詢問未儲存的修改。登出時，以及 Windows 安裝程式或解除安裝程式關閉應用程式時，`Forced()` 為 true，不能等待。
- `cx.OnKey` 繫結快捷鍵；`core.KeyOptions` 設定它在哪裡生效。
- `cx.OnOpenFiles` 接收用應用程式開啟的文件。
- `desktop.FrontmostApp` 說明哪個應用程式在最前面，用於桌面寵物和時間記錄工具。
- `cx.Env().DeviceName()` 和 `DeviceModel()` 識別裝置。
- `cx.Env().ThermalState()` 和 `LowPowerMode()` 幫助應用程式減輕負載。

## 電池

`cx.Env().Battery()` 給出 0 到 1 的電量以及是否在充電；`cx.OnBatteryChange` 接收變化。

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// 提示連線充電器。
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## 保持螢幕常亮

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` 讓螢幕保持常亮，直到你呼叫它返回的釋放函式或 scope 結束。

## 介面方向

`cx.RequestOrientation(core.OrientationLandscape)` 請求橫屏（比如全屏播放器），直到它的 scope 結束。在瀏覽器中，先在按下時用 `desktop.ToggleFullScreen(cx)` 進入全屏。

## 系統邊緣手勢

在螢幕邊緣有控制項的遊戲，可以在控制項活動時請系統推遲邊緣手勢：

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Android 懸浮窗

`mobile.OpenOverlay` 在 Android 上把檢視顯示在其他應用程式之上，比如懸浮的比分。它需要 `android.permissions` 中的 `SYSTEM_ALERT_WINDOW`，並由使用者在系統設定中授權：

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
