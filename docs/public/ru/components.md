---
title: Компоненты и состояние
description: Элементы, компоненты, сигналы и стили.
group: Основные концепции
order: 20
---

## Элементы

Экран — это дерево элементов, обычных структур Go. В `core` есть примитивы, такие как `View`, `Text`, `Image`, `Scroll` и `Input`. В `ui` — стилизованные элементы управления, такие как `Button` и `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Другие элементы показывают [веб-страницы, видео и камеру](web-views.md).

## Компоненты

Компонент — функция, которая принимает scope и возвращает элемент. Она выполняется **один раз**; дальнейшие изменения ведут сигналы.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

Компонент со свойствами — это тип с методом `Render`:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Сигналы

Сигнал хранит значение. Функция, которая его читает, например `ContentFunc`, выполняется снова при его изменении, и обновляется только эта часть экрана.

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

Для списка `core.NewCollection` хранит каждый элемент в своём сигнале, поэтому изменение одного элемента обновляет одну строку:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

Другое состояние на основе сигналов:

- `core.NewSelector`: какой ключ выбран, с обновлением только изменившихся строк.
- `core.NewHistory`: значение с отменой и повтором.
- `core.NewPersisted`: значение, сохраняемое в хранилище приложения.
- `core.From`: значение извне, например подписка в другой горутине.

## Чтение значения контекста

`core.NewKey` создаёт ключ контекста. `key.Provide(cx, value)` передаёт значение выполняющемуся сейчас scope и всему, что под ним; `key.Use(cx)` возвращает ближайшее значение выше выполняющегося scope, или выше `cx`, если ничего не выполняется, а иначе значение ключа по умолчанию.

Функция, получившая другой scope, например scope расширения, может выполняться, пока рендерится другая часть дерева. Чтобы искать от этого scope, вызовите `Use` внутри его `Run`:

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` не отслеживает чтения: если ключ хранит сигнал, вызовите его `Get` после возврата из `Run`, чтобы вызывающий код обновлялся при его изменении.

## Стили

`core.Style` следует CSS: flexbox и grid, отступы, скругления, рамки, тени и прочее. Элементы принимают и классы Tailwind:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

См. [Раскладка](layout.md) и [Стили и темы](styles.md).

## Приложения для компьютеров

`nsgo.Run(Root)` показывает одно окно. Приложение, открывающее свои окна, панели и значки в трее, передаёт вместо этого функцию приложения: см. [Окна и панели](windows.md).

## Терминал

`base/terminal` запускает терминал: см. [Терминал](terminal.md).
