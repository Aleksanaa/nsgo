---
title: "예제: 할 일 앱"
description: 시그널, 리스트, 테스트로 작은 할 일 앱을 만듭니다.
group: 시작하기
order: 11
---

할 일 앱을 만듭니다. 항목을 추가하고, 완료를 체크하고, 삭제합니다. [설정](../getting-started.md) 후 약 10분 걸립니다.

## 앱 만들기

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## 앱 작성

`app.go`를 다음으로 바꿉니다.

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

저장하면 앱이 재시작됩니다. 할 일을 입력하고 **Add**를 눌러 체크해 보세요.

## 동작 원리

- **상태는 시그널에**: `items`, `draft`, `nextID`는 시그널입니다. 바뀌면 그것을 읽는 부분만 업데이트됩니다. 슬라이스에는 `core.NewSignalFunc`가 필요합니다. `core.NewSignal`은 `==`로 비교하기 때문입니다.
- **업데이트는 새 슬라이스를 만든다**: `items.Update`는 새 슬라이스를 반환하고, 각 할 일의 `id`가 행의 `Key`가 되어 행이 항목을 따라갑니다.
- **뷰는 flexbox로 배치**: 루트 `core.View`는 `FlexGrow: 1`로 창을 채우고, 입력 행은 `Direction: core.Row`를 씁니다.
- **입력은 제어된다**: `draft.Get`이 값이고 `draft.Set`이 변경을 받습니다. Return을 누르면 `OnSubmit`이 할 일을 추가합니다.
- **리스트는 보이는 행만 만든다**: `core.List`는 `Count`를 묻고, 스크롤로 들어온 행을 만듭니다. 항목이 없으면 `Empty`가 보입니다.
- **외형은 `ui`가 담당**: 컨트롤이 테마의 라이트와 다크를 따릅니다. 앱이 직접 그리는 부분에는 `ui.ColorsOf(cx)`가 같은 색을 줍니다.

## 테스트

`app_test.go`를 다음으로 바꿉니다.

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

테스트는 창 없이 앱을 실행하고, 텍스트나 테스트 ID로 요소를 찾아 사용자처럼 조작합니다. `nsgo test -target ios_simulator`는 시뮬레이터에서 같은 테스트를 실행합니다.

## 배포

```sh
nsgo build
```

`nsgo.yaml`의 각 타깃용 릴리스를 `dist/`에 빌드합니다. 설치 프로그램, 서명, 스토어는 [빌드](../building/index.md)를 보세요.

## 다음

- [메모 앱](notes.md)과 [인기 GitHub 저장소](repos.md): 앱 두 개 더.
- [컴포넌트와 상태](../components.md), [레이아웃](../layout.md), [스타일](../styles.md).
- [테스트](../testing.md).
