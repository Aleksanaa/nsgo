---
title: コンポーネントと状態
description: 要素、コンポーネント、シグナル、スタイル。
group: コアコンセプト
order: 20
---

## 要素

画面は要素のツリーで、要素は普通の Go の構造体です。`core` には `View`、`Text`、`Image`、`Scroll`、`Input` などの基本要素があり、`ui` には `Button` や `Select` などのスタイル付きコントロールがあります。

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

ほかの要素で[Web ページ、動画、カメラ](web-views.md)を表示できます。

## コンポーネント

コンポーネントはスコープを受け取り要素を返す関数です。実行は**一度だけ**で、その後の変化はシグナルが駆動します。

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

プロパティを持つコンポーネントは `Render` メソッドを持つ型です。

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## シグナル

シグナルは値を保持します。それを読む関数（`ContentFunc` など）は値が変わると再実行され、画面のその部分だけが更新されます。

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

リストでは `core.NewCollection` が各項目を個別のシグナルに置くので、1 項目の変更で 1 行だけが更新されます。

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

シグナルの上に作られたほかの状態：

- `core.NewSelector`：どのキーが選択されているか。変わった行だけを更新します。
- `core.NewHistory`：取り消しとやり直しのある値。
- `core.NewPersisted`：アプリのストレージに保存される値。
- `core.From`：外部からの値。たとえば別のゴルーチンでの購読。

## コンテキストの値を参照する

`core.NewKey` はコンテキストのキーを作ります。`key.Provide(cx, value)` は実行中の scope とその下のすべてに値を提供し、`key.Use(cx)` は実行中の scope から上で最も近い値を返します。実行中の scope がなければ `cx` から上を探し、どこにもなければキーの既定値を返します。

別の scope（拡張機能のものなど）を渡された関数は、ツリーの別の部分の描画中に実行されることがあります。その scope から参照するには、その `Run` の中で `Use` を呼びます：

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` は読み取りを追跡しません。キーがシグナルを持つ場合は、`Run` から戻った後でその `Get` を呼ぶと、呼び出し側が変化に合わせて更新されます。

## スタイル

`core.Style` は CSS に倣っています。flexbox と grid、パディング、角丸、ボーダー、影などです。要素は Tailwind のクラスも受け付けます。

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

[レイアウト](layout.md)と[スタイルとテーマ](styles.md)を参照してください。

## デスクトップアプリ

`nsgo.Run(Root)` は 1 つのウィンドウを表示します。自分でウィンドウ、パネル、トレイアイコンを開くデスクトップアプリは、代わりにアプリの関数を渡します。[ウィンドウとパネル](windows.md)を参照してください。

## ターミナル

`base/terminal` はターミナルを動かします。[ターミナル](terminal.md)を参照してください。
