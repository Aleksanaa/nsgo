---
title: 文字、測試與發佈
description: 翻譯元件的文字，像使用者一樣測試它，並提供給其他應用程式。
group: 撰寫元件
order: 104
---

## 文字

元件透過包的文字目錄說出自己的文字（比如螢幕閱讀器的標籤），不要用字串字面量：

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` 為每條文字生成一個函式：`locales.Clear(cx)` 以應用程式的語言說出它。請提交 `catalog_gen.go`，讓應用程式只用 Go 就能建置，併為你翻譯的每種語言新增一個檔案。應用程式可以提供其他語言（[NSGo 自己的文字](../localization.md#nsgo-自己的文字)）。

## 測試

把元件掛在一個小小的根上，按角色和文字使用它：

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

在程式庫的根目錄執行 `nsgo test` 測試所有套件；`-target macos` 在視窗中執行同樣的測試。請測試兩種外觀和 `-lang en-XA`，找出寫死的顏色和文字。

## 發佈

元件程式庫就是一個 Go 模組；應用程式用 `nsgo add <module>` 新增。無樣式和帶樣式的形式請放在不同的套件中，讓有自己外觀的應用程式不必匯入樣式。

要列入 NSGo 的索引，讓 `nsgo add <name>` 能找到它，請提交拉取請求，把它加入 [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml)。它需要一個帶標籤的發佈版本、不重定向的模組路徑、讓應用程式保持在 NSGo 正式版本上的依賴，以及 SPDX 許可證。每週有工作流檢查每個條目。團隊也可以執行自己的[索引](../libraries.md#自定義索引)。

### 模組清單

`go.mod` 旁可選的 `nsgo-module.yaml` 告訴 `nsgo add` 和 `nsgo check` 應用程式需要知道什麼：

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`：應用程式匯入的套件；`nsgo add` 會列印它們的匯入語句。
- `targets`：程式庫支援的目標；`nsgo check` 對其他目標給出警告。
- `notes`：`nsgo add` 顯示的純文字，比如許可證義務。
- `components`：應用程式可以[複製](../copying-components.md)的套件。

### 可複製的元件

`nsgo check` 按 `nsgo add` 複製時的規則檢查每個宣告的元件：

- **檔案**：根目錄和 `locales/` 中的 Go 檔案、文字、圖片、字型、聲音、許可證和 README。不允許彙編、C、WebAssembly 或巢狀模組。
- **限制**：最多 256 個檔案，每個 1 MiB，總共 4 MiB，文字使用 UTF-8。
- **Go**：不用 cgo，不匯入副本無法訪問的 `internal` 包，除 `locales/` 中的 `go tool nsgo i18n` 外沒有 `//go:generate`。
- **會被標記**（`nsgo add -y` 會拒絕）：不可見的控制字元、非 ASCII 識別符號，以及匯入 `unsafe`、`syscall`、`purego`、`os/exec` 或 `plugin`。
