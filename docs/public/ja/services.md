---
title: プラットフォームサービス
description: アラート、クリップボード、リンクとファイル、メニュー、アプリのライフサイクル、バッテリー、向き、ジェスチャー。
group: プラットフォーム機能
order: 62
---

## アラートとクリップボード

`cx.ShowAlert` はシステムのアラートかアクションシートを表示し、押されたアクションのインデックスで答えます。

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

クリップボードを読み書きします。読み取りは非同期に答えます。

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` と `ReadClipboardImage` は画像を扱います。
- デスクトップでは、`WriteClipboardFiles` がファイルマネージャーと同じようにファイルをコピーします。

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- macOS と Windows では、`ReadClipboardItems` と `WriteClipboardItems` がクリップボードのすべての形式を保存・復元し、`ClipboardChangeCount` で新しいコピーを検出します。

## リンクとファイルを開く

`cx.OpenURL` はリンクをブラウザか対応するアプリで開きます。`core.CheckURL` は URL が受け付けられるかを確かめます。

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` はファイルを既定のアプリで開きます。
- `cx.Share` はファイルやテキストの共有シートを表示します。

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` はほかのアプリから共有された内容を受け取ります（[共有の受け取り](building/integration.md#ios-での共有の受け取り)）。
- デスクトップでは、`desktop.RevealFile` は Finder やエクスプローラーでファイルを表示し、`desktop.TrashFile` はゴミ箱に移します。
- `desktop.QuickLook` は macOS、Windows、GNOME でファイルをプレビューします。

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` は選択したテキストの macOS の辞書を表示します。

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## ネイティブメニューのアイコン

`desktop.MenuItem.Icon` はアプリケーション、Dock、トレイ、ポップアップのメニューにアイコンを表示します。単色の SVG はメニューの文字色に従います。

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## ライフサイクルとデバイス

- `cx.Env().Lifecycle()` はアプリがアクティブ、非アクティブ、バックグラウンドのどれかを返します。
- `cx.OnQuit` は終了時に作業を保存し、200 ミリ秒の猶予があります。

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` は未保存の変更を尋ねるなど、終了を取り消したり遅らせたりできます。ログアウト時と、Windows のセットアップやアンインストーラがアプリを閉じるときは `Forced()` が true で、待てません。
- `cx.OnKey` はキーボードショートカットを割り当て、`core.KeyOptions` で有効範囲を決めます。
- `cx.OnOpenFiles` はアプリで開かれた書類を受け取ります。
- `desktop.FrontmostApp` は最前面のアプリを返し、デスクトップペットや時間記録に使えます。
- `cx.Env().DeviceName()` と `DeviceModel()` でデバイスを識別します。
- `cx.Env().ThermalState()` と `LowPowerMode()` で処理を軽くできます。

## バッテリー

`cx.Env().Battery()` は 0〜1 の残量と充電中かどうかを返し、`cx.OnBatteryChange` は変化を受け取ります。

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## 画面をつけたままにする

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` は、返された解放関数を呼ぶかスコープが終わるまで画面をつけたままにします。

## 画面の向き

`cx.RequestOrientation(core.OrientationLandscape)` は全画面のプレーヤーなどで、スコープが終わるまで横向きを求めます。ブラウザでは、まず押下時に `desktop.ToggleFullScreen(cx)` で全画面にします。

## システムの端のジェスチャー

画面の端に操作部のあるゲームは、それが有効なあいだシステムの端のジェスチャーを後回しにするよう求められます。

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Android のオーバーレイ

`mobile.OpenOverlay` は Android でほかのアプリの上にビューを表示します（浮かぶスコアなど）。`android.permissions` の `SYSTEM_ALERT_WINDOW` と、システム設定でのユーザーの許可が必要です。

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
