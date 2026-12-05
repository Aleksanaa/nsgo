---
title: 部品と状態
description: アプリが持つ状態を持たず、すべての部品にスタイルを付けられるようにし、支援技術に何であるかを伝える。
group: コンポーネントを書く
order: 101
---

このページでは、`base` のコントロールと同じ方法で、オンかオフの錠剤形 `Toggle` を作ります。

## 制御された値

コントロールはアプリの値を持ちません。アプリは関数で渡し、コールバックで設定します。

```go
// Toggle is a pill that is on or off. Its parts are the pill and a dot
// inside it, then its children, the label.
type Toggle struct {
	On       func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of On's.
	OnChange func(on bool)

	Class        string
	Style        core.Style
	StyleFunc    func() core.Style
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	Children     []core.Node
	Label        string
}
```

アプリは値をシグナルに置きます：`chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`。

## 部品

各部品はその名前の付いた `Class`、`Style`、`StyleFunc`（`DotClass`、`DotStyle`、`DotStyleFunc`）を取ります。部品は `PartStates` でコントロールの状態を受け取るので、`checked:` のクラスが効き、スクリーンリーダーには 1 つのコントロールに見えます。

```go
func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	off := func() bool { return t.Disabled != nil && t.Disabled() }
	shows := func() core.PartStates { return core.PartStates{Checked: on(), Disabled: off()} }
	dot := core.View{Class: t.DotClass, Style: t.DotStyle, StyleFunc: t.DotStyleFunc, PartStates: shows}
	return core.View{
		Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Role: core.RoleSwitch, Label: t.Label, Checked: on, Disabled: t.Disabled,
		OnPress: func(core.PressEvent) {
			if t.OnChange != nil {
				t.OnChange(!on())
			}
		},
		Children: append([]core.Node{dot}, t.Children...),
	}
}
```

アプリはクラスだけでスタイルを付けられます。

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## アクセシビリティ

コントロールのルートが何であるかを伝えます。`Role`、`Label`、`Hint`、そして `Checked`、`Selected`、`Disabled`、`Invalid`、`Expanded` です。部品は黙っています。矢印キーで移動するコントロールは 1 つの Tab 停止位置です。[アクセシビリティ](../accessibility.md)を参照してください。

## 渡すもの

ルートのビューの `OnLayout`、`Tooltip`、`TestID` を渡し、アプリが測り、説明し、テストできるようにします。コールバックは任意にし、`OnChange` が nil なら値を表示するだけにします。
