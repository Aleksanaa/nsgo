---
title: "例：ToDo アプリ"
description: シグナル、リスト、テストで小さな ToDo アプリを作る。
group: はじめに
order: 11
---

ToDo アプリを作ります。項目を追加し、完了にチェックし、削除します。[セットアップ](../getting-started.md)のあと約 10 分です。

## アプリを作る

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## アプリを書く

`app.go` を次の内容に置き換えます。

```go program height=480
package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type todo struct {
	id   int
	text string
	done bool
}

func main() { nsgo.Run(Root) }

func Root(cx *core.Scope) core.Node {
	items := core.NewSignalFunc(cx, []todo{}, nil)
	draft := core.NewSignal(cx, "")
	nextID := core.NewSignal(cx, 1)
	colors := ui.ColorsOf(cx)

	add := func() {
		text := strings.TrimSpace(draft.Get())
		if text == "" {
			return
		}
		id := nextID.Get()
		nextID.Set(id + 1)
		items.Update(func(list []todo) []todo {
			return append(list, todo{id: id, text: text})
		})
		draft.Set("")
	}
	setDone := func(id int, done bool) {
		items.Update(func(list []todo) []todo {
			next := append([]todo(nil), list...)
			for i := range next {
				if next[i].id == id {
					next[i].done = done
				}
			}
			return next
		})
	}
	remove := func(id int) {
		items.Update(func(list []todo) []todo {
			out := list[:0:0]
			for _, it := range list {
				if it.id != id {
					out = append(out, it)
				}
			}
			return out
		})
	}
	left := func() int {
		n := 0
		for _, it := range items.Get() {
			if !it.done {
				n++
			}
		}
		return n
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, Padding: core.All(24), PaddingEnv: core.EnvAll(core.EnvSafeArea), Gap: 16},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background()}
		},
		Children: []core.Node{
			ui.Text("Todos", 28, ui.Bold, colors.Text),
			core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
				ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "What needs doing?",
					OnSubmit: func(string) { add() }, TestID: "draft", Style: core.Style{FlexGrow: 1}},
				ui.Button{Text: "Add", Icon: lucide.Plus, OnPress: add, TestID: "add"},
			}},
			ui.Textf(func() string { return fmt.Sprintf("%d left", left()) }, 13, ui.Regular, colors.Muted),
			core.List{
				Count:         func() int { return len(items.Get()) },
				Key:           func(i int) any { return items.Get()[i].id },
				EstimatedSize: 44,
				Style:         core.Style{FlexGrow: 1},
				Empty:         ui.Text("Nothing yet. Add one above.", 13, ui.Regular, colors.Muted),
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					index := row.Index()
					it := items.Get()[index]
					return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(8, 0)},
						Children: []core.Node{
							ui.Checkbox{
								Checked: func() bool {
									for _, x := range items.Get() {
										if x.id == it.id {
											return x.done
										}
									}
									return false
								},
								OnChange: func(done bool) { setDone(it.id, done) },
								Text:     it.text,
								TestID:   fmt.Sprintf("todo-%d", it.id),
								Style:    core.Style{FlexGrow: 1},
							},
							ui.IconButton{Icon: lucide.Trash, Label: "Delete", Variant: ui.IconButtonGhost,
								TestID: fmt.Sprintf("delete-%d", it.id), OnPress: func() { remove(it.id) }},
						}}
				},
			},
		},
	}
}
```

保存するとアプリが再起動します。タスクを入力し、**Add** を押してチェックしてみてください。

## しくみ

- **状態はシグナルに置く**：`items`、`draft`、`nextID` はシグナルです。変わると、それを読む部分だけが更新されます。スライスには `core.NewSignalFunc` を使います。`core.NewSignal` は `==` で比較するためです。
- **更新は新しいスライスを作る**：`items.Update` は新しいスライスを返し、各 ToDo の `id` が行の `Key` になるので、行は自分の項目についていきます。
- **ビューは flexbox で並ぶ**：ルートの `core.View` は `FlexGrow: 1` でウィンドウを満たし、入力行は `Direction: core.Row` にします。
- **入力は制御される**：`draft.Get` が値で、`draft.Set` が変更を受け取ります。Return を押すと `OnSubmit` がタスクを追加します。
- **リストは見える行だけを作る**：`core.List` は `Count` を聞き、スクロールで入ってきた行を作ります。項目がないときは `Empty` が表示されます。
- **見た目は `ui` が担う**：コントロールはテーマのライトとダークに従います。アプリが自分で描く部分には `ui.ColorsOf(cx)` が同じ色を返します。

## テストする

`app_test.go` を次の内容に置き換えます。

```go
package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestAddCompleteAndDelete(t *testing.T) {
	app := nsgotest.Start(t, Root)
	app.Find("text:Nothing yet. Add one above.")
	app.Type("id:draft", "Buy milk")
	app.Press("id:add")
	app.WaitFor("text:Buy milk", time.Second)
	app.Press("id:todo-1")
	app.WaitFor("text:0 left", time.Second)
	app.Press("id:delete-1")
	app.WaitFor("text:Nothing yet. Add one above.", time.Second)
}
```

```sh
nsgo test
```

テストはウィンドウなしでアプリを動かし、テキストやテスト ID で要素を見つけ、ユーザーのように操作します。`nsgo test -target ios_simulator` はシミュレータで同じテストを実行します。

## 出荷する

```sh
nsgo build
```

`nsgo.yaml` の各ターゲット向けのリリースを `dist/` にビルドします。インストーラ、署名、ストアは[ビルド](../building/index.md)を参照してください。

## 次へ

- [メモアプリ](notes.md)と[人気の GitHub リポジトリ](repos.md)：さらに 2 つのアプリ。
- [コンポーネントと状態](../components.md)、[レイアウト](../layout.md)、[スタイル](../styles.md)。
- [テスト](../testing.md)。
