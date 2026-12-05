---
title: 컴포넌트와 상태
description: 요소, 컴포넌트, 시그널, 스타일.
group: 핵심 개념
order: 20
---

## 요소

화면은 요소의 트리이며, 요소는 평범한 Go 구조체입니다. `core`에는 `View`, `Text`, `Image`, `Scroll`, `Input` 같은 기본 요소가 있고, `ui`에는 `Button`, `Select` 같은 스타일 있는 컨트롤이 있습니다.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

다른 요소로 [웹 페이지, 비디오, 카메라](web-views.md)를 표시할 수 있습니다.

## 컴포넌트

컴포넌트는 스코프를 받아 요소를 반환하는 함수입니다. **한 번만** 실행되며, 이후의 변화는 시그널이 이끕니다.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

속성이 있는 컴포넌트는 `Render` 메서드가 있는 타입입니다.

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## 시그널

시그널은 값을 담습니다. 그것을 읽는 함수(`ContentFunc` 등)는 값이 바뀌면 다시 실행되고, 화면의 그 부분만 업데이트됩니다.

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

리스트에서는 `core.NewCollection`이 각 항목을 개별 시그널에 두므로, 항목 하나를 바꾸면 행 하나만 업데이트됩니다.

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

시그널 위에 만든 다른 상태:

- `core.NewSelector`: 어떤 키가 선택되었는지. 바뀐 행만 업데이트합니다.
- `core.NewHistory`: 실행 취소와 다시 실행이 있는 값.
- `core.NewPersisted`: 앱 저장소에 저장되는 값.
- `core.From`: 다른 고루틴의 구독처럼 외부에서 오는 값.

## 스타일

`core.Style`은 CSS를 따릅니다. flexbox와 grid, 패딩, 모서리, 테두리, 그림자 등입니다. 요소는 Tailwind 클래스도 받습니다.

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

[레이아웃](layout.md)과 [스타일과 테마](styles.md)를 보세요.

## 데스크톱 앱

`nsgo.Run(Root)`는 창 하나를 보여 줍니다. 직접 창, 패널, 트레이 아이콘을 여는 데스크톱 앱은 대신 앱 함수를 넘깁니다. [창과 패널](windows.md)을 보세요.

## 터미널

`base/terminal`은 터미널을 실행합니다. [터미널](terminal.md)을 보세요.
