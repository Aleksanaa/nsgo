---
title: 撰寫元件
description: 像 NSGo 自己的 base 和 ui 那樣，編寫給別人的應用程式使用的元件。
group: 撰寫元件
order: 100
---

這些頁面寫給元件程式庫、設計系統或複雜檢視的作者，供應用程式以 Go 包匯入。請先閱讀[元件與狀態](../components.md)和[樣式與主題](../styles.md)。

## 元件

元件是一個有 `Render` 方法的型別。應用程式通常不設定欄位，所以讓每個欄位的零值就是常見情況：

```go
package chips

import "github.com/nsgo-dev/nsgo/core"

// Chip is a short label in a pill.
type Chip struct {
	Text string
}

// Render implements core.Node.
func (c Chip) Render(*core.Scope) core.Node {
	return core.View{Class: "self-start rounded-full px-3 py-1", Children: []core.Node{
		core.Text{Content: c.Text, Class: "text-sm"},
	}}
}
```

應用程式像使用其他元素一樣使用它：`chips.Chip{Text: "New"}`。

## 行為與外觀

NSGo 把每個控制項分成兩層，元件程式庫也可以這樣做：

- **無樣式**元件負責按下、鍵盤、焦點和無障礙，每個部分的樣式由應用程式提供，就像 `base.Switch`（[部分與狀態](parts.md)）。
- **帶樣式**元件包裝它，只負責從主題選擇樣式，就像 `ui.Switch`（[外觀與主題](looks.md)）。

沒有行為的元件（比如徽標）可以只做帶樣式的形式。

## 包

- 每個元件一個檔案，以元件命名（`chip.go`）。
- 複雜元件有自己的套件，API 中省去元件名，比如 `base/dock` 中的 `dock.Area`。
- 文字放在包的 `locales/` 中（[文字、測試與發佈](shipping.md)）。
- 不要自行按裝置改變任何東西：手機上的尺寸是應用程式設定的欄位。
