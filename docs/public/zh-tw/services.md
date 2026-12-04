---
title: 平台服務
description: 警告框、剪貼簿、開啟連結與檔案、選單圖示、應用生命週期、電池、螢幕方向與系統手勢。
group: 平台功能
order: 64
---

## 警告對話框與剪貼簿

`cx.ShowAlert` 會顯示平台的警告對話框或動作表單。其 `Actions` 會以索引回傳，而角色（role）會讓取消與破壞性按鈕以平台自己的方式繪製。在 macOS 上，當視窗可見時，警告對話框與檔案選擇器會以工作表（sheet）呈現。若視窗已隱藏、最小化或位於螢幕外，或是沒有視窗的系統匣應用程式，對話框則會改為獨立開啟。關閉發出請求的視窗會取消其對話框。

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

`SetClipboard` 寫入文字，`SetClipboardImage` 寫入圖片。`ReadClipboard`、`ReadClipboardImage` 與 `ReadClipboardFiles` 以非同步方式回應，而 `HasClipboardText` 與 `HasClipboardImage` 可讀取剪貼簿目前的內容類型，且不會觸發貼上通知。`core.FileFromURL` 會將 `ReadClipboardFiles` 與 `View.OnFileDrop` 提供的 URL 開啟為 `core.File`：包含 `file:` URL，以及在網頁上的 `blob:` URL。

tvOS 沒有公開的貼上板。寫入剪貼簿會被忽略，讀取不會回傳任何內容，而存在檢查一律回傳 false。

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

在 macOS 與 Windows 上，`ReadClipboardItems` 會提供所有可用位元組表示形式的快照，上限為 48 MiB。每個項目都帶有依序排列的 `ClipboardRepresentation` 值，包含原生的 `Type` 與其原始 `Data`，也包含資料為空、僅表示存在的格式。`ClipboardFormats` 會列出原生格式名稱，而不複製其內容。若要還原快照，請將它傳給 `WriteClipboardItems`，並可附上一個接收寫入錯誤的回呼函式。傳入空切片會清空剪貼簿。比較 `ClipboardChangeCount` 回傳的值是否相等，即可偵測到新的複製動作，即使複製的文字完全相同也一樣。

macOS 會保留項目邊界與貼上板類型名稱。Windows 使用單一項目，並保留以位元組為基礎的 Win32 名稱（如 `CF_HDROP`）與已註冊的格式（如 `Rich Text Format`）。寫入時它會合併具有不同格式的項目，並以一個零位元組表示空內容。GDI 控制代碼、擁有者顯示格式與私有的數字格式 ID 會被略過。在其他平台上，讀取與寫入的回呼函式會收到 `CodeUnavailable`，而計數回呼函式會收到 `-1`。

## 開啟連結與檔案

`cx.OpenURL` 會在系統的瀏覽器或應用程式中開啟 URL，而 `core.CheckURL` 會說明它拒絕哪些 URL：沒有 scheme、超過 16 KiB、含有空白、沒有主機的網址，以及 `javascript:`、`data:`、`blob:`、`file:`、`about:` 與 `asset:`。

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` 會以與檔案類型關聯的應用程式開啟應用程式所擁有的檔案，而 `cx.Share` 會為檔案、文字或兩者顯示系統的分享表單，支援 macOS、iOS、Android、Windows、Linux（透過桌面 portal 或檔案管理員）與網頁（`navigator.share`）。`core.SharedFile` 是磁碟上的一個路徑——或者對於網頁上的 `Share`，以及任何檔案保存在記憶體中的情況，則是其 `Data` 位元組——並帶有另一個應用程式看到的名稱與類型。在桌面平台上，`desktop.RevealFile` 會在 Finder、檔案總管或檔案管理員中顯示並選取一個檔案或資料夾，而 `desktop.TrashFile` 會將它移到垃圾桶或資源回收筒；它絕不會永久刪除，當磁碟區沒有垃圾桶，或垃圾桶無法保留該項目（例如檔案大於資源回收筒的容量）時，它會回應 `core.ErrNoTrash` 並讓項目留在原處。

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` 會接收針對 [`android.share_types`](building/integration.md#android-接收分享) 或 [`apple.share_types`](building/integration.md#ios-接收分享) 分享而來的文字與檔案。Android 的分享可以啟動應用程式；iOS 則會將它們排入 App Group 中，直到應用程式處於作用中或使用者下次開啟它。待處理的分享會等待第一個處理常式。iOS 會保留收件匣批次，直到回呼函式返回；跨越行程結束時，傳遞保證至少一次。文字會放在 `Text` 中，檔案則以可讀取的快取副本送達，並帶有 `Path`、`Name` 與 `MIME`。若檔案需要在快取之外長久保存，請將它移動或複製到永久儲存空間。

`desktop.LookUp` 會為一段文字顯示系統的字典面板，就像在 macOS 上用三指輕點一樣，繪製在檢視中的某個方框上方：即選取範圍的文字與方框，以及其 `Selectable` 檢視的 `Ref`。`desktop.CanLookUp` 會說明是否可以使用，僅限 macOS 上的視窗；Windows、Linux 與網頁沒有這樣的面板。在測試中，`nsgotest.App.LookUps` 會列出在 `nsgotest.Environment` 設定了 `CanLookUp` 時所顯示的面板。

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` 會請求檔案預覽，從指定索引開始，並在面板開啟期間再次呼叫時更新檔案。`desktop.CanQuickLook` 會回報在 macOS 與 Windows 上應用程式自己的視窗中是否可用，在 Linux 上則是當工作階段提供 GNOME Sushi 正在執行或可啟動的 D-Bus 服務時可用。Windows 使用該檔案類型已註冊的預覽處理常式；支援的格式取決於已安裝的處理常式或預覽程式。回傳 true 表示已向平台提出請求，而不代表平台已成功呈現檔案。

按空白鍵或 Escape 會關閉面板。在 Windows 上，以及在 X11 上會回報選取狀態與擁有者的 Sushi 版本中，方向鍵可在請求的檔案間選取。在 Wayland 上，Linux 目前會開啟沒有父視窗的預覽；無法自動隨擁有者關閉，也無法以方向鍵選取。KDE 專屬的預覽程式與網頁不受支援。

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## 原生選單圖示

`desktop.MenuItem.Icon` 會在 macOS、Windows 與 Linux 的應用程式選單、Dock 選單、系統匣選單與彈出選單中，於項目旁顯示圖示。`desktop.MenuIcon` 接受已解析的向量圖示（`SVG`，例如 `lucide.Folder()`）、編碼後的圖片位元組（`Data`，PNG、JPEG、GIF、WebP 或 SVG），或是本機／資源／像素的 `core.ImageSource`（`Source`）。設定 `Template` 會以選單的文字顏色為單色圖片著色，並跟隨淺色與深色外觀（在 macOS 上還包含反白狀態）；單色的 `SVG` 圖示預設會被視為範本。

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

圖示會從本機來源同步載入；遠端 URL 與無效的圖片會讓項目不顯示圖示。選單標籤、快捷鍵與核取／單選指示器會保留其原生行為。

在測試中，`nsgotest.MenuItem.Icon` 會在 `app.Menu`、`app.DockMenu` 與 `app.PopupMenu` 中記錄每個項目的圖示。

## 生命週期與裝置

`cx.Env().Lifecycle()` 會說明應用程式處於作用中、非作用中或背景狀態：在桌面平台上指的是 `cx` 所在的視窗，因此最小化視窗中的內容可以暫停，而另一個視窗仍在顯示；在應用程式自己的作用域中則是指其所有視窗整體。`desktop.Minimized(cx)` 會說明該視窗是否已最小化，而 `desktop.FrontmostApp(cx)` 會說明桌面上位於最前方的是哪個應用程式（包含應用程式本身），以及其視窗是否處於全螢幕，就像桌面寵物或時間追蹤器會追蹤它一樣；`desktop.CanReadFrontmostApp(cx)` 會說明是否能追蹤它，支援 macOS、Windows、X11 與支援的 Wayland 合成器。`cx.OnQuit` 會在應用程式結束時進行清理，無論以何種方式結束，並給予其工作 200 ms。`desktop.OnQuitRequest` 可以取消或延後桌面的「結束」選單項目或 `desktop.RequestQuit(cx)`。在 macOS、Windows 與 Linux 上，當關閉視窗會結束應用程式時，它也會在 `OnClosing` 之後執行。`desktop.RequestRestart(cx)` 會在重新啟動前詢問相同的處理常式；`desktop.Restart(cx)` 仍為立即執行。Linux 與 Windows 上的更新程式重新啟動也會詢問，因此儲存作業可以取消或延後它們。當系統回報登出、重新開機或關機時，`q.Forced()` 為 true，應用程式會繼續執行 `OnQuit`。在詢問使用者做決定前，請先檢查 `Forced()`。`cx.SetAppearance` 會強制使用淺色或深色，`cx.SetLocale` 選擇語言，`cx.OnKey` 繫結鍵盤快捷鍵——當其擁有者顯示的內容被隱藏或位於對話框之下時，該快捷鍵會暫停作用，除非 `core.KeyOptions{OverModals: true}` 讓它保持作用；它會在應用程式選單之前取得按鍵，除非 `YieldsToMenu` 將按鍵讓給焦點所在處、採用相同快捷鍵的已啟用選單項目（當文字欄位或網頁檢視擁有焦點時，`MenuNotEditing` 項目會把按鍵留給該繫結，並讓後續具有相同快捷鍵的項目拿不到該按鍵；而 Linux 的選單不接受未按住 Control、Alt 或標誌鍵的按鍵，因此在那裡繫結會保有這類按鍵）；它在 `cx` 所在的視窗中作用，除非 `AllSurfaces` 將它繫結到應用程式的每個視窗與面板（包括之後開啟的），作為應用程式全域快捷鍵，此時當其擁有者在繫結所在的視窗中顯示的內容被隱藏時，它會在所有視窗中暫停作用；它還會將焦點控制項使用的按鍵留給該控制項——按鈕的 Return 與空白鍵，以及滑桿、分頁列或單選群組的方向鍵——除非以 `core.KeyAlways` 或 `core.KeyNotEditing` 繫結；`cx.OnOpenFiles` 會接收在 macOS、Windows、Linux 與 iOS 上開啟的文件。iOS 會將一般檔案匯入應用程式擁有的暫存空間；若要保留它們，請將它們移至 `cx.DataDir()`。在 macOS 上，關閉提供應用程式選單的視窗時，會還原最近一個仍存在之視窗的選單，若已無視窗則還原為預設選單。

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

在 Wayland 上，追蹤最前方應用程式需要合成器的 wlr foreign-toplevel 協定第 2 版或更新版本；其他合成器會回報 `CanReadFrontmostApp` 為 false。其 ID 為 Wayland 應用程式 ID，名稱在可取得時來自桌面項目（desktop entry），而 PID 為 0。封裝的 Windows 應用程式使用其 AUMID，而非 frame host 路徑。macOS 遵循 AppKit 的全螢幕呈現狀態，而非依視窗大小推斷。

`cx.Env().DeviceName()` 是使用者為裝置取的名稱，而 `cx.Env().DeviceModel()` 是其硬體型號，例如 `Mac15,7`、`iPhone15,2` 或 `Google Pixel 8`，讓應用程式能分辨兩台已配對的裝置。macOS、Android、Windows 與 Linux 兩者皆提供；iOS 提供型號，而名稱只提供給擁有 Apple 使用者指定裝置名稱權利的應用程式。watchOS 提供其硬體識別碼，HarmonyOS 提供其市場名稱或產品型號，小程式則提供平台的品牌與型號；這些目標會將使用者指定的名稱留空。網頁兩者皆不提供。測試可透過 `nsgotest.Environment` 設定它們。

`cx.Env().ThermalState()` 在 Apple 平台與 Android API 29 或更新版本上會回報 `core.ThermalNominal`、`ThermalFair`、`ThermalSerious` 或 `ThermalCritical`。`cx.Env().LowPowerMode()` 在 Apple 平台、Android、Windows 以及具備 power-profiles-daemon 的 Linux 工作階段上會回報 `core.LowPowerOn` 或 `LowPowerOff`。在系統未提供數值的地方，讀取會回傳 `ThermalUnknown` 與 `LowPowerUnknown`。每項讀取都會各自追蹤變更，讓應用程式能在執行時調整其工作量。在測試中，透過 `nsgotest.Environment` 或 `app.SetEnvironment` 在 `core.Environment` 上設定 `ThermalState` 與 `LowPowerMode`。

## 保持螢幕喚醒

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` 會讓螢幕保持開啟，直到回傳的釋放函式執行或目前的作用域被釋放為止。在 Android 上，此保持僅在應用程式可見時生效。在網頁上，它在具備 Screen Wake Lock 支援的安全環境中運作，且頁面在重新可見時會再次請求鎖定。Safari 可能要求在核准第一次請求前先有一次按壓或按鍵。僅針對電腦的保持在這兩個平台上沒有效果。

## 介面方向

在全螢幕播放器的作用域中呼叫 `cx.RequestOrientation(core.OrientationLandscape)`，即可要求 iOS、Android、HarmonyOS 或瀏覽器切換為橫向。作用域仍存續的最新請求會生效。當該作用域結束時，會恢復先前的請求，或讓應用程式回到其平常的方向政策。

在 iOS 16 及更新版本上，此請求可以立即旋轉介面。在較舊的 iOS 版本上，它會限制下一次系統旋轉。已呈現之強制回應視窗的 `IOS.SupportedOrientations` 優先。在 Android 與 HarmonyOS 上，系統無法表示的直向與橫向方向組合會被縮減為一個允許的方向，並優先採用目前已顯示的方向。Android 在大螢幕或多視窗模式下可能會忽略方向請求。

在網頁應用程式中，請從開啟播放器作用域的按壓處理常式呼叫 `desktop.ToggleFullScreen(cx)`。瀏覽器會因該次按壓進入全螢幕，然後 NSGo 會套用播放器的方向請求。離開全螢幕會釋放鎖定。瀏覽器主控台會回報不支援的操作與被拒絕的請求。

`nsgotest.App.Orientation` 會記錄最新請求的遮罩，零表示平常的方向政策。

## 系統邊緣手勢

在螢幕邊緣具有觸控操作的遊戲，可在這些操作啟用時呼叫 `mobile.DeferSystemGestures`。使用回傳的函式可提早釋放請求。當其作用域被清理時，請求也會結束。同一視窗中來自多個作用域的請求會合併。

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS 使用實體螢幕邊緣。Android 10 及更新版本使用以繪圖表面點為單位、從左上角量測的矩形。請讓矩形只圍繞需要它們的操作控制項。Android 會保留其主畫面手勢，並限制應用程式可從「返回」手勢中排除的區域大小。`nsgotest.App.SystemGestures` 會提供測試其主要繪圖表面上目前合併後的請求。對於其他視窗，請使用 `Surface.SystemGestures()`。

## Android 上的覆蓋層

`mobile.OpenOverlay` 會在 Android 上將應用程式的一個檢視顯示在其他應用程式之上，這是一棵共用應用程式信號的獨立樹，並由前景服務讓應用程式在其顯示期間持續執行。應用程式需在 `android.permissions` 下列出 `SYSTEM_ALERT_WINDOW`，並由使用者在系統設定中授予，`mobile.RequestOverlayPermission` 會開啟該設定；沒有該權限時，覆蓋層會立即結束，而 `OnEnd` 會得知原因。它會接收觸控，但會將按鍵與其周圍的觸控留給位於前方的應用程式，除非它是 `Focusable` 或 `Passive`；它可從其內容透過 `desktop.SetWindowFrame` 移動。其他平台不會開啟任何覆蓋層。

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## 下一步

- [通知](notifications.md)：權限、角標與按壓。
- [表單](forms.md)：文字欄位與鍵盤。
- [嵌入](embedding.md)：主機應用程式提供給其嵌入應用程式的服務。
- [建置與發佈](building/index.md)：套件所需的權限與檔案。
