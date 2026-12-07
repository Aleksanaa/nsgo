---
title: 元件與狀態
description: 元素、元件、訊號 和樣式。
group: 核心概念
order: 20
---

## 元素

螢幕是一棵元素樹，元素就是普通的 Go 結構體。`core` 提供基礎元素，比如 `View`、`Text`、`Image`、`Scroll` 和 `Input`；`ui` 提供帶樣式的控制項，比如 `Button` 和 `Select`。

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

其他元素可以顯示[網頁、影片和相機畫面](web-views.md)。

## 元件

元件是一個接收 scope、返回元素的函式。它只執行**一次**，之後的變化由 訊號 驅動。

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

帶屬性的元件是一個有 `Render` 方法的型別：

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Signal

訊號 儲存一個值。讀取它的函式（比如 `ContentFunc`）會在它變化時重新執行，螢幕上只有這一部分更新。

```go
count := core.NewSignal(cx, 0)

core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
}}

ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }}
```

對於清單，`core.NewCollection` 把每個條目放在各自的 訊號 裡，改一個條目只更新一行：

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

基於 訊號 的其他狀態：

- `core.NewSelector`：哪個 key 被選中，只更新變化的行。
- `core.NewHistory`：帶撤銷和重做的值。
- `core.NewPersisted`：儲存在應用程式儲存中的值。
- `core.From`：來自外部的值，比如另一個 goroutine 上的訂閱。

## 查詢上下文值

`core.NewKey` 建立一個上下文 key。`key.Provide(cx, value)` 把值提供給目前執行的 scope 及其下方的一切；`key.Use(cx)` 傳回目前執行的 scope 往上最近的值，沒有 scope 在執行時從 `cx` 往上找，都沒有就傳回 key 的預設值。

拿到另一個 scope 的函式（例如擴充功能的 scope）可能在樹的其他部分渲染時執行。要從那個 scope 查詢，在它的 `Run` 裡呼叫 `Use`：

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` 不追蹤讀取：key 存的是訊號時，在 `Run` 傳回後再呼叫它的 `Get`，呼叫端才會隨它的變化更新。

## 樣式

`core.Style` 參照 CSS：flexbox 和 grid、內邊距、圓角、邊框、陰影等。元素也接受 Tailwind 類名：

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

見[版面配置](layout.md)和[樣式與主題](styles.md)。

## 桌面應用程式

`nsgo.Run(Root)` 顯示一個視窗。要自己開啟視窗、面板和托盤圖示的桌面應用程式，改為傳入一個應用程式函式：見[視窗與面板](windows.md)。

## 終端機

`base/terminal` 執行終端機：見[終端機](terminal.md)。
