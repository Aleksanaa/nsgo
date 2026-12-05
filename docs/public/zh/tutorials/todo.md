---
title: 示例：待办应用
description: 用 signal、列表和测试做一个小小的待办应用。
group: 入门
order: 11
---

做一个待办应用：添加条目、勾选完成、删除。完成[环境准备](../getting-started.md)后，大约十分钟。

## 创建应用

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## 编写应用

把 `app.go` 替换为：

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
			ui.Text("待办", 28, ui.Bold, colors.Text),
			core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
				ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "要做什么？",
					OnSubmit: func(string) { add() }, TestID: "draft", Style: core.Style{FlexGrow: 1}},
				ui.Button{Text: "添加", Icon: lucide.Plus, OnPress: add, TestID: "add"},
			}},
			ui.Textf(func() string { return fmt.Sprintf("%d 项未完成", left()) }, 13, ui.Regular, colors.Muted),
			core.List{
				Count:         func() int { return len(items.Get()) },
				Key:           func(i int) any { return items.Get()[i].id },
				EstimatedSize: 44,
				Style:         core.Style{FlexGrow: 1},
				Empty:         ui.Text("还没有待办，在上方添加一项。", 13, ui.Regular, colors.Muted),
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
							ui.IconButton{Icon: lucide.Trash, Label: "删除", Variant: ui.IconButtonGhost,
								TestID: fmt.Sprintf("delete-%d", it.id), OnPress: func() { remove(it.id) }},
						}}
				},
			},
		},
	}
}
```

保存后应用会重新启动。输入一项任务，点击**添加**，再勾选它。

## 原理

- **状态放在 signal 里**：`items`、`draft` 和 `nextID` 都是 signal。某个 signal 变化时，只有读取它的地方会更新。切片要用 `core.NewSignalFunc`，因为 `core.NewSignal` 用 `==` 比较。
- **更新会生成新切片**：`items.Update` 返回新切片，每个待办的 `id` 作为行的 `Key`，所以行始终跟着自己的条目。
- **视图按 flexbox 布局**：根 `core.View` 用 `FlexGrow: 1` 填满窗口；输入行设置 `Direction: core.Row`。
- **输入框是受控的**：`draft.Get` 是它的值，`draft.Set` 接收每次变化。按回车时 `OnSubmit` 添加任务。
- **列表只构建可见的行**：`core.List` 按 `Count` 取行数，滚动到时才构建行。没有条目时显示 `Empty`。
- **外观来自 `ui`**：它的控件跟随主题的浅色或深色。`ui.ColorsOf(cx)` 给应用自己绘制的部分提供同样的颜色。

## 测试

把 `app_test.go` 替换为：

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
	app.Find("text:还没有待办，在上方添加一项。")
	app.Type("id:draft", "买牛奶")
	app.Press("id:add")
	app.WaitFor("text:买牛奶", time.Second)
	app.Press("id:todo-1")
	app.WaitFor("text:0 项未完成", time.Second)
	app.Press("id:delete-1")
	app.WaitFor("text:还没有待办，在上方添加一项。", time.Second)
}
```

```sh
nsgo test
```

测试在无窗口模式下启动应用，按文本或测试 ID 找到元素，像用户一样操作。`nsgo test -target ios_simulator` 在模拟器中运行同样的测试。

## 发布

```sh
nsgo build
```

它为 `nsgo.yaml` 中的每个目标构建发布包，放在 `dist/` 下。安装程序、签名和应用商店见[构建](../building/index.md)。

## 下一步

- [笔记应用](notes.md)和[GitHub 热门仓库](repos.md)：另外两个应用。
- [组件与状态](../components.md)、[布局](../layout.md)和[样式](../styles.md)。
- [测试](../testing.md)。
