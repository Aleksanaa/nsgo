---
title: 測試
description: 像使用者一樣測試應用程式，可無視窗執行，也可在原生視窗中執行。
group: 工具鏈
order: 56
---

## 一個測試

`nsgotest` 在沒有視窗的情況下啟動應用程式。測試按文字、角色或測試 ID 找到控制項，像人一樣使用它們：

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

`TestMain` 必須呼叫 `nsgotest.Main`，這樣同樣的測試才能在真實平台上執行。測試前後需要初始化和清理時，用 `MainFunc`：

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

用函式啟動的應用程式 `nsgo.Run(func(app *core.Scope) {...})` 用 `nsgotest.StartApp` 測試。智慧體也能為你[錄製測試](debugging.md#錄製測試)。

## 查詢檢視

| 選擇器 | 找到 |
| --- | --- |
| `text:Save` | 顯示這段文字的檢視 |
| `id:save` | 檢視的 `TestID` |
| `role:header Inbox` | 某個角色，帶名稱 |
| `label:Delete` | 無障礙標籤 |
| `id:list >> text:Milk` | 在另一個匹配項內部查詢 |

`app.Find` 返回唯一的匹配項，`app.Exists` 檢查是否存在，`app.Texts` 列出文字。

## 步驟

- **按下與輸入**：`Press`、`DoublePress`、`LongPress`、`Type`、`Clear`、`Key("mod+a")`。
- **指標**：`Hover`、`RightClick`、`Drag`、`DragTo`、`Pan`、`Pinch`、`Scroll`、`ScrollIntoView`。
- **焦點**：`Focus`，然後 `Key("Return")`。
- **選單與提醒框**：`ChooseMenu`、`ChoosePopup`；`Alerts()` 列出提醒框，`Answer` 選擇操作。未回答的提醒框會得到它的取消操作。
- **視窗**：`Surfaces()` 列出視窗、面板和托盤圖示；`Surface("title:Settings")` 操作其中一個。`CloseWindow` 和 `RequestQuit` 測試關閉。
- **系統**：`OpenLinks`、`ReceiveShare`、`DropFiles`、`DragFilesOut`，以及應用程式發出的請求，比如 `app.Shares`。
- **遊戲手柄**：`ConnectGamepad`、`SetGamepadButton` 和 `SetGamepadAxis`。
- **在應用程式一側執行**：`app.Post(fn)` 在應用程式的 goroutine 上執行程式碼。

每一步都會等應用程式穩定、動畫結束。

### 模擬

- `nsgotest.NewHTTPTransport` 在程序內應答 HTTP 請求，無視窗模式和 Web 上都能用。
- `nsgotest.Storage` 帶著已儲存的資料啟動；`nsgotest.Environment` 設定平台、外觀、裝置形態等；`nsgotest.Locale` 和 `nsgotest.Idiom` 單獨設定一項。
- 無視窗執行預設是手機形態；測試桌面版面配置請傳 `nsgotest.Idiom(core.IdiomDesktop)`。

## 時間

應用程式執行在測試時鐘上，從 2026-01-01 開始，只有測試推動時才前進。`app.Advance(d)` 在計時器到期時執行它們。`app.FastForward(d)` 直接跳過一段時間。

- 應用程式計時請用 `cx.Now()` 和 `cx.WallTime()`，不要用 `time.Now()`，這樣測試才能推動它。
- 用 `app.WaitFor`、`WaitForGone` 或 `WaitUntil` 等待來自其他 goroutine 的工作；它們的超時是真即時間。
- `nsgotest.WallTime(t0)` 設定今天的日期，用於依賴日期的介面。
- `nsgotest.ManualFrames()` 停住動畫，用 `Advance` 檢查中途的狀態。

## 執行測試

```sh
nsgo test
```

- `-run` 選擇測試；`-failfast` 在第一個失敗時停止。
- `-junit report.xml` 寫出報告；`-trace` 列印每一步的更新。
- `-bench` 執行基準測試；`-json` 透傳 `go test` 的輸出。
- `nsgo test . ./cmd/...` 接受包路徑模式；不給時測試當前目錄下的全部套件。
- `--` 之後的參數交給 `go test`：`nsgo test ./pkg -- -count=3`。
- 在路徑前加上 `-timeout 20m` 可設定 Go 每個套件的時限；`-timeout 0` 會停用時限。省略時採用 Go 的預設值，路徑後的 `-- -timeout=30m` 則優先。
- 模糊測試：`nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`。

只在應用程式的 goroutine 上訪問 訊號 和 scope；在工作 goroutine 中用 `cx.Post`。測試會發現違規。

## 在平台上執行

同樣的測試可以在真實視窗中執行，使用平台自己的輸入：

```sh
nsgo test -target macos
```

目標：`macos`、`windows`、`linux`、`web`、`ios`、`ios_simulator`、`tvos_simulator`、`watchos_simulator`、`android` 或 `all`。

- `app.Screenshot("en/library")` 把 PNG 儲存到 `.nsgo/test/screenshots/<target>/` 下。`app.Capture()` 返回影象。
- 測試視窗不會搶走你正在使用的應用程式的焦點。測試需要時，`-activate` 允許它搶焦點。
- 在手機上，測試安裝在你的應用程式旁邊，結束後移除。
- `-timeout` 設定每個測試的時限，預設三分鐘。
- `-env KEY=VALUE` 向測試傳遞環境變數，手機上也可以。
- `nsgotest.Measure()` 使用真即時鐘以測量效能；`app.Mark` 標註讀數，`nsgotest.ProcessMemory()` 讀取記憶體。
- 在網頁檢視中，`page.SendInput(core.WebClick(...))` 傳送真實的點選和按鍵；`Env.CanSendWebInput` 說明平台支援哪些。

NSGo 的參數要放在目錄之前：`nsgo test -target web ./app`。

## 無視窗繪製

`nsgotest.Render` 不需要視窗就把畫布記錄的繪製轉成影象，用於比較畫素：

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` 在桌面上使用系統真實的文字度量。
- `GPUReadPixels` 讀取 GPU 檢視的畫素；軟體 GPU 在同一架構上結果完全一致，跨機器比較時請留出少量容差。
- `nsgotest.NoGPU()` 測試沒有 GPU 時的回退。
- `nsgotest.TranslateShader` 檢查著色器能為每個後端編譯。

## 小工具與即時動態

`nsgotest.Widgets(true)` 記錄應用程式發佈的內容；`app.Widgets()` 讀取時間線。`nsgotest.LiveActivities(true)` 記錄即時動態；`app.LiveActivities()` 讀取它們。傳入 `false` 測試不可用的情況。

## 媒體報告

`app.Play(selector, core.VideoInfo{Duration: time.Second})` 報告影片已載入。`app.NowPlaying()` 讀取應用程式發佈到系統媒體控制項的內容，`app.MediaCommand` 向它傳送命令。

## TSX 測試

NSGo TSX 應用程式的 `*.test.tsx` 檔案與 Go 測試一起執行；見 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)。
