---
title: 组件与状态
description: 元素、组件、signal 和样式。
group: 核心概念
order: 20
---

## 元素

屏幕是一棵元素树，元素就是普通的 Go 结构体。`core` 提供基础元素，比如 `View`、`Text`、`Image`、`Scroll` 和 `Input`；`ui` 提供带样式的控件，比如 `Button` 和 `Select`。

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

其他元素可以显示[网页、视频和摄像头画面](web-views.md)。

## 组件

组件是一个接收 scope、返回元素的函数。它只运行**一次**，之后的变化由 signal 驱动。

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

带属性的组件是一个有 `Render` 方法的类型：

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Signal

signal 保存一个值。读取它的函数（比如 `ContentFunc`）会在它变化时重新运行，屏幕上只有这一部分更新。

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

对于列表，`core.NewCollection` 把每个条目放在各自的 signal 里，改一个条目只更新一行：

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

基于 signal 的其他状态：

- `core.NewSelector`：哪个 key 被选中，只更新变化的行。
- `core.NewHistory`：带撤销和重做的值。
- `core.NewPersisted`：保存在应用存储中的值。
- `core.From`：来自外部的值，比如另一个 goroutine 上的订阅。

## 查找上下文值

`core.NewKey` 创建一个上下文 key。`key.Provide(cx, value)` 把值提供给当前运行的 scope 及其下面的一切；`key.Use(cx)` 返回当前运行的 scope 往上最近的值，没有 scope 在运行时从 `cx` 往上找，都没有就返回 key 的默认值。

拿到另一个 scope 的函数（比如扩展的 scope）可能在树的其他部分渲染时运行。要从那个 scope 查找，在它的 `Run` 里调用 `Use`：

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` 不追踪读取：key 存的是 signal 时，在 `Run` 返回后再调用它的 `Get`，调用方才会随它的变化更新。

## 样式

`core.Style` 参照 CSS：flexbox 和 grid、内边距、圆角、边框、阴影等。元素也接受 Tailwind 类名：

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

见[布局](layout.md)和[样式与主题](styles.md)。

## 桌面应用

`nsgo.Run(Root)` 显示一个窗口。要自己打开窗口、面板和托盘图标的桌面应用，改为传入一个应用函数：见[窗口与面板](windows.md)。

## 终端

`base/terminal` 运行终端：见[终端](terminal.md)。
