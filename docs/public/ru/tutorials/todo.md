---
title: "Пример: приложение задач"
description: Небольшое приложение задач с сигналами, списком и тестом.
group: Начало работы
order: 11
---

Сделайте приложение задач: добавлять пункты, отмечать их и удалять. Около десяти минут после [установки](../getting-started.md).

## Создать приложение

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Написать приложение

Замените `app.go` на:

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

Сохраните, и приложение перезапустится. Введите задачу, нажмите **Add** и отметьте её.

## Как это работает

- **Сигналы хранят состояние.** `items`, `draft` и `nextID` — сигналы. Когда один меняется, обновляется только то, что его читает. Срезу нужен `core.NewSignalFunc`, так как `core.NewSignal` сравнивает через `==`.
- **Обновления создают новый срез.** `items.Update` возвращает новый срез, а `id` каждой задачи — это `Key` её строки, поэтому строки остаются со своими пунктами.
- **Представления раскладываются flexbox.** Корневой `core.View` заполняет окно с `FlexGrow: 1`; строка ввода задаёт `Direction: core.Row`.
- **Поле управляемое.** `draft.Get` — его значение, а `draft.Set` принимает каждое изменение. `OnSubmit` добавляет задачу по Return.
- **Список строит только видимые строки.** `core.List` спрашивает `Count` и строит строки по мере прокрутки. `Empty` показывается, когда строк нет.
- **`ui` даёт оформление.** Его элементы управления следуют теме, светлой или тёмной. `ui.ColorsOf(cx)` даёт те же цвета для того, что приложение рисует само.

## Протестировать

Замените `app_test.go` на:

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

Тест запускает приложение без окна, находит элементы по тексту или ID теста и действует как пользователь. `nsgo test -target ios_simulator` запускает его в симуляторе.

## Выпустить

```sh
nsgo build
```

Это собирает выпуск для каждой цели из `nsgo.yaml` в `dist/`. Установщики, подпись и магазины — в разделе [Сборка](../building/index.md).

## Дальше

- [Приложение заметок](notes.md) и [популярные репозитории GitHub](repos.md): ещё два приложения.
- [Компоненты и состояние](../components.md), [раскладка](../layout.md) и [стили](../styles.md).
- [Тестирование](../testing.md).
