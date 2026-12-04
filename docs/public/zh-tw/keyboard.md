---
title: 鍵盤與指標
description: 鍵盤快捷鍵及其錄製、輪詢按鍵、滑鼠按鈕和指標鎖定。
group: 平台功能
order: 66
---

## 快捷鍵

應用程式選單中的編輯角色會在其 `OnSelect` 後備處理之前，先交由具有焦點的編輯器處理。在 macOS 上，「還原」與「重做」會依循該編輯器的歷史紀錄，而「剪下」會依循其選取範圍，即使應用程式處於非作用中也一樣；沒有編輯器時，後備處理會保持啟用。

在 iOS 上，給 `cx.OnKeyWith` 一個 `core.KeyOptions.Title` 函式，即可在繫結能夠觸發時於系統的鍵盤選單中提供該快捷鍵。`Group` 會在 iPadOS 26 及更新版本中為其選單命名。這些函式可以讀取應用程式的目錄，讓快捷鍵標題跟隨語言變化。在測試中使用 `app.KeyCommands()` 檢查目前的清單。

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

快捷鍵錄製器讓使用者選擇這樣的按鍵。`Focusable` 檢視的 `OnKeyDown` 會在其擁有焦點期間、早於應用程式的繫結接收每個按下的按鍵，並附帶所按住的修飾鍵，包括單獨按下的修飾鍵；回傳 `true` 會讓該按鍵不傳給繫結，因此錄製 Command+S 不會觸發儲存。`KeyEvent.Shortcut` 會以 `OnKey` 與 `RegisterHotKey` 接受的格式寫出該次按壓，每個修飾鍵以名稱表示（"ctrl+shift+k"、"alt+space"，Command+Shift+K 則為 "shift+meta+k"），單獨的修飾鍵則為 ""。其 `OnKeyUp` 會接收這些按鍵放開的事件，即使 `OnKeyDown` 已攔截它或焦點已移開也一樣，並附帶仍按住的修飾鍵。兩者皆可在 macOS、Windows、Linux、網頁（瀏覽器會保留它不交給頁面的快捷鍵）、Apple TV 與 `nsgotest` 中運作；Android 會以非同步方式將實體鍵盤事件傳給具有焦點的檢視，因此其 `OnKeyDown` 的回傳值無法攔截按鍵。iPhone 與 iPad 支援輪詢實體按鍵。應用程式以全域方式註冊的快捷鍵會比檢視先取得其按鍵，因此錄製器在錄製期間應取消註冊它。

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## 按鍵與滑鼠按鈕

遊戲或畫布則改為輪詢按鍵。`core.KeysDown(cx)` 會列出視窗上按住的按鍵，而 `core.KeyHeld(cx, "left")` 會說明某個按鍵是否按住：這些是會被追蹤的讀取，`RequestAnimationFrame` 迴圈也會讀取它們。第一次讀取會讓平台從那時起回報每個按鍵，因此已經按住的按鍵在再次按下前會維持未知；在欄位或網頁檢視中輸入的按鍵，或在輸入法組字期間的按鍵，絕不會被視為按住，而在視窗失去焦點時仍按住的按鍵會在那時被視為放開。它們在 `OnKeyUp` 可運作的地方都能運作，也能在連接實體鍵盤的 iPhone 與 iPad 上運作。

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

對於與實體位置相關的控制，請讀取 `KeyEvent.Code`、`core.KeyCodesDown(cx)` 或 `core.KeyCodeHeld(cx, "KeyW")`。代碼使用 `KeyboardEvent.code` 的名稱：在 AZERTY 上，QWERTY 的 W 位置為 `Code: "KeyW"` 與 `Key: "z"`。`core.KeyCodeLabel(cx, "KeyW")` 會提供目前鍵盤配置在提示中顯示的標籤。在 iOS、Android、HarmonyOS 以及沒有配置對應表的瀏覽器上，它會使用該位置上次回報的按鍵名稱，在看到按鍵之前回傳空字串。由於 ArkUI 不回報掃描碼，HarmonyOS 會以 InputKit 的 `KeyCode` 同時命名位置與按鍵，因此在那裡按鍵名稱尚不會跟隨非 QWERTY 的鍵盤配置。

對於滑鼠按鈕，`View.OnMouseDown` 與 `View.OnMouseUp` 會在 macOS、Windows、Linux、網頁與 `nsgotest` 上，為每個按鈕（`core.MouseButtonLeft`、`core.MouseButtonRight`、`core.MouseButtonMiddle`、`core.MouseButtonBack`、`core.MouseButtonForward`）傳遞 `core.MouseButtonEvent`，且不會讓該檢視成為鍵盤焦點停駐點。`core.MouseButtonsDown(cx)` 與 `core.MouseButtonHeld(cx, core.MouseButtonRight)` 是對視窗上按住之按鈕的追蹤讀取，並會在視窗失去焦點時自動清除。

## 指標鎖定

在遊戲攝影機，或需要在螢幕邊緣繼續的拖曳中，從持有該 ref 之檢視上的按壓呼叫 `ref.LockPointer()`。指標會停留在原處並隱藏，而該檢視會在 `OnPointerDelta(dx, dy)` 中接收相對移動量。正值表示向右與向下移動。

呼叫回傳的函式即可釋放鎖定。按下 Escape、視窗失去焦點，或隱藏、移除該檢視也會釋放鎖定。請檢查 `cx.Env().CanLockPointer()`，以確認該繪圖表面是否支援。網頁需要使用者手勢，例如一次按壓。Wayland 上的 Linux 需要支援指標約束與相對移動的合成器。
