---
title: 視窗與面板
description: 調整桌面視窗的大小、位置與層級，開啟面板和系統匣圖示，綁定全域快捷鍵，讀取指標、顯示器與全螢幕狀態。
group: 平台功能
order: 65
---

## 大小與位置

`desktop.SetWindowConstraints` 會限制內容大小，並控制調整大小、最小化與最大化；開啟視窗時設定 `WindowOptions.Constraints`，或對主視窗使用 `nsgo.WindowConstraints`。Linux 在 X11 上會套用非固定的最大值，並在 X11 與 Wayland 上從 GTK 原生標題列移除被禁止的最小化／最大化按鈕。Wayland 目前僅支援以固定大小作為上限。

在 macOS、Windows 與 Linux 上調整桌面視窗大小時，會在繪製前最多等待 16 ms 以取得新的版面配置。請讓反應式計算與事件處理常式保持快速，好讓版面配置趕上這個期限；將緩慢的 I/O 放在 goroutine 上執行，並透過 `cx.Post` 傳回結果。忙碌中的應用程式會繼續調整大小，並在趕上進度時顯示其版面配置。

當 `WindowFrame.Move` 為 true 時，`desktop.SetWindowFrame` 會移動視窗，使用以主螢幕左上角為原點、以點為單位的 `X` 與 `Y`。未設定的尺寸會維持目前大小。請檢查 `desktop.CanPlaceWindows`：macOS、Windows 與 X11 上的 Linux 支援定位；一般的 Wayland 頂層視窗會保留合成器所決定的位置。`desktop.Frame` 在這些桌面平台上會追蹤原生視窗的位置。

在 macOS 與 Windows 上，`WindowFrame{Animated: true}` 會讓可見的面板平滑移動到新的框架，包括停靠面板的大小。隱藏的面板與減少動態效果時會立即套用新框架。一般的 macOS 視窗使用 AppKit 的動畫。

`desktop.SetWindowLevel` 會讓視窗浮在其他視窗之上，而 `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` 或 `WindowOptions.Workspaces` 會讓它保持在每個工作區中，就像桌面寵物、HUD 或計時器那樣：在 macOS 上會出現在每個 Space 中，並位於其他應用程式的全螢幕空間之上，且不納入 Cmd-` 的切換；在 Linux 上則會出現在 X11 視窗管理員的每個虛擬桌面中。Windows 與 Wayland 會讓它留在開啟時所在的工作區，而 `desktop.CanSetWindowWorkspaces` 會說明它是否生效：在 macOS 上以及在支援 `_NET_WM_DESKTOP` 的 X11 視窗管理員下為 true。主視窗可藉由從其內容中呼叫 `desktop.SetWindowWorkspaces` 而出現在每個工作區。在測試中，`nsgotest.App.Window` 會列出這些請求，而 `nsgotest.Environment` 可設定 `CanSetWindowWorkspaces`。

將 `desktop.WindowOptions.Parent` 設為應用程式中一個已開啟的視窗，即可在父視窗關閉時一併關閉兩者。在桌面平台上，子視窗會保持在父視窗之上，並在父視窗隱藏或最小化時跟隨；被明確隱藏的子視窗在父視窗恢復時仍保持隱藏。在 macOS 上，當未設定 `Frame` 時，它也會置中於父視窗上方，並跟隨父視窗進入全螢幕。

`WindowOptions.NoShadow` 與 `desktop.SetWindowShadow(cx, false)` 也會移除隱藏標題列（自行繪製外框）的 Windows 視窗的陰影；使用系統標題列的視窗會保留其外框與陰影，由視窗管理員裝飾的 Linux 視窗也是如此，在那裡 `NoShadow` 只會清除 GTK 自身裝飾的陰影。

## 標題列

使用 `desktop.TitleBarHidden` 時，Windows 與 Linux 會在單獨按下並放開 Alt 或按下 F10 時，以彈出選單的形式提供應用程式選單。Alt 搭配頂層標籤的第一個字母或數字（依標籤所用的文字系統）會開啟該子選單或選擇該命令。應用程式的繫結會保有其按鍵；Shift+F10 仍是內容選單鍵，其他 Alt 組合鍵則保留給系統。Escape 會關閉彈出選單並還原鍵盤焦點。

## 指標穿透的視窗

`desktop.SetWindowPointerEvents` 會讓指標穿過視窗，到達其下方任何應用程式的視窗：`WindowPointerNone` 會讓整個視窗都穿透，就像抬頭顯示器那樣；`WindowPointerPainted` 則讓沒有檢視繪製內容或接收指標的地方穿透，就像桌面寵物周圍一樣，而寵物本身仍會接收按壓、拖曳與右鍵點擊；系統繪製的標題列視為未繪製任何內容。`WindowOptions.PointerEvents` 與 `PanelOptions.PointerEvents` 會以此方式開啟視窗。`Desktop.WindowDrag` 區域即使位於可按壓的祖先內，仍能拖曳視窗；較近的可按壓或編輯控制項則會保有自己的輸入，而不會拖曳視窗。不接收指標的視窗不會收到任何按壓，因此應用程式需透過快捷鍵、系統匣圖示或另一個視窗將它恢復。由 `Access` 持有的程式碼需要 `core.AccessOverlay`。

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

在 macOS 與 Windows 上，繪製視窗中的圖片可將 `Image.HitTestAlpha`設為大於 0 且不超過 1 的值。例如，0.5 會讓至少半不透明的圖片像素接收指標。此門檻值也適用於圖片的 `OnPress`。檢視的背景或邊框仍算作已繪製。零表示使用整個圖片檢視，Linux 上的圖片也是如此。

在 macOS 的繪製視窗中，`Video.HitTestAlpha`會對解碼後的影片影格套用相同的門檻值。它在 `Controls` 關閉且影片軌未經變形時有效，例如作為桌面寵物、帶有 alpha 的 HEVC。零、無法取得影格的情況以及其他桌面主機，則使用影片檢視的邊界。

## 面板

`desktop.OpenPanel` 會開啟這類快捷鍵或系統匣圖示所顯示的面板：一個位於其他視窗之上的無邊框視窗。如同 `desktop.OpenWindow`、`desktop.NewTray`、`mobile.OpenOverlay`、`audio.NewPlayer`、`audio.LoadSound` 與 `core.NewHolder`，它直接屬於你傳入的 `cx`，而非正在執行之處理常式的擁有者，因此從按鈕的 `OnPress` 傳入應用程式的作用域，可讓視窗、面板或播放器在該按鈕的作用域消失後繼續存在；反應式基本元件（`Effect`、`Cleanup`、`AfterFunc`、`OnKey`）則屬於正在執行的擁有者，而 `cx.Run` 會切換該擁有者。彈出卡片會在設定了 `Transparent` 的面板上繪製自己，該面板沒有自己的背景、外框或陰影，因此只會顯示卡片的圓角與 `BoxShadow`，並在面板內為陰影保留空間；`FitContent` 會在面板首次顯示前及內容變更時，將面板大小調整為其內容大小，上限為 `Width` 與 `Height`。`desktop.Transparent` 會說明面板目前是否沒有繪製任何自己的內容，就像透明視窗一樣，而 `desktop.CanMakeWindowsTransparent` 只說明視窗是否可以透明：在其為 false 的地方（例如沒有合成器的 Linux），請為內容加上背景。

在 macOS 上，未設定 `Transparent` 的面板在任一尺寸小於 24 點時會使用直角，並在正常大小時恢復圓角。

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock` 會透過 `Show`、`Focus`、`Toggle` 與內容大小調整，讓面板沿著顯示器可用邊緣保持置中。將 `Edge` 設為 `core.PlaceTop`、`PlaceBottom`、`PlaceLeft` 或 `PlaceRight`，將 `Display` 設為 `Env.Displays` 的 ID（留空表示主要顯示器），並將 `Margin` 設為與該邊緣的距離（以點為單位）。停靠的面板無法使用 `ShowAt` 或 `MoveTo`；`SetWindowFrame` 只會變更其大小。系統匣圖示會在停靠位置顯示它，而不是在圖示下方。

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` 會與任意視窗定位分開回報停靠支援。macOS、Windows 與 X11 支援停靠；Wayland 需要可選的執行階段函式庫 `libgtk4-layer-shell.so.0`，以及實作 `zwlr_layer_shell_v1` 的合成器。NSGo 會在 GTK 之前載入該函式庫；已經載入 Wayland 的嵌入主機必須在啟動主機前預先載入 gtk4-layer-shell。缺少函式庫、協定或所選的顯示器時，面板會保持隱藏並呼叫 `OnPlacementError`。Wayland 停靠使用頂層（top layer），且不保留工作區空間：`NoActivate` 會讓鍵盤留在目前的視窗，而沒有設定它的面板會在隱藏前取得獨佔的鍵盤焦點。一般的 Wayland 視窗則保留合成器平常的定位方式。

## 系統匣圖示

`desktop.NewTray` 在 macOS、Windows 與 Linux 上可透過 `TrayOptions.View` 繪製即時圖示。Windows 會將檢視的透明呈現結果調整為通知區域的圖示大小，Linux 則以 KDE Plasma、GNOME 的 AppIndicator 擴充功能等 StatusNotifierItem 主機使用的圖示尺寸繪製；兩者都會在檢視變更或圖片載入完成時更新。其動作請使用 `TrayOptions.OnClick`、`Panel` 與 `Menu`。

`desktop.NewTray` 在 macOS 上會於其圖片或繪製的檢視旁顯示 `TrayOptions.Title`。若要自訂彈出視窗，請在 `OnClick` 或 `Menu` 中讀取 `tray.ClickBounds()`，並將可用的矩形傳給 `panel.ShowAt(bounds, core.PlaceBottom)`。它使用與 `Env.Displays` 相同的螢幕點座標，並包含標題。在首次點擊之前、移除之後、在 Linux 上，以及 Windows shell 無法提供時，邊界皆無法取得。每次點擊都會取代先前的邊界，因此無法取得的結果絕不會重複使用舊的矩形。設定 `TrayOptions.Panel` 則會保留內建的點擊切換行為。

## 全域快捷鍵

`desktop.RegisterHotKey` 會繫結全域快捷鍵，無論哪個應用程式位於最前方都能作用，支援 macOS、Linux，以及以 `nsgo.Run(App)` 執行的 Windows 應用程式。其控制代碼的 `State` 會說明系統是否接受：在系統回應前為 `HotKeyPending`，之後為 `HotKeyRegistered`；當另一個註冊已佔用該組合鍵時為 `HotKeyTaken`；對於不支援的按鍵或沒有全域快捷鍵的平台則為 `HotKeyUnsupported`，讓快捷鍵錄製器能要求使用者換一個組合鍵。在 macOS 上，只有當應用程式本身已持有該組合鍵，或另一個應用程式以獨佔方式註冊了它時，才算被佔用。在 Wayland 上，合成器會請使用者繫結該快捷鍵：使用者繫結後即為已註冊，若使用者或合成器略過它則為已佔用。在測試中，`nsgotest.HotKeyTaken` 與 `nsgotest.HotKeyUnsupported` 可讓組合鍵產生對應的回應。

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## 指標與閒置時間

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` 在 macOS、Windows 與 X11 上可讀取指標位置，即使指標位於應用程式視窗之外也可以。每次呼叫取一次樣本。該點使用與 `desktop.Monitors(cx)` 和 `Window.ShowAt` 相同的螢幕座標。在 Wayland 與其他不支援的目標上，或作用域缺少 `core.AccessCursorPoint` 時，`available` 為 false。

## 全螢幕

`desktop.SetFullScreen(cx, true, displayID)` 在 macOS、Windows 與 Linux 上會填滿由 `cx.Env().Displays()` 指定的顯示器。省略 ID 則使用視窗目前所在的顯示器。未知的 ID 會讓視窗維持原位。重複相同的請求不會有任何效果。`desktop.SetFullScreen(cx, false)` 會離開全螢幕並還原視窗先前的框架。在網頁上，請從按壓處理常式進入全螢幕。由瀏覽器選擇顯示器，而 `cx.Env().FullScreen()` 會追蹤進入與離開，包括按下 Esc。

## 顯示器

`cx.Env().Display()` 會回傳視窗目前的 `core.DisplayInfo`，並在視窗移到另一個顯示器時更新繫結。`cx.Env().Displays()` 會列出平台回報的顯示器。`RefreshRate` 與 `MaxRefreshRate` 以 Hz 為單位，無法取得時為零。iOS 回報面板的最大值。HarmonyOS 回報視窗所在的顯示器、其目前的更新率與其支援的最高更新率。網頁回報目前的螢幕，並以 `RefreshRateEstimated` 標記其影格回呼的量測值。在測試中，透過 `nsgotest.Environment` 設定 `Displays` 與 `DisplayID`。
