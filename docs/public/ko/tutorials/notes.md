---
title: "예제: 메모 앱"
description: 내비게이션 스택, 에디터, 기기에 저장되는 메모로 메모 앱을 만듭니다.
group: 시작하기
order: 12
---

메모 앱을 만듭니다. 목록, 메모를 편집하는 페이지, 재시작해도 남는 메모입니다. 먼저 [설정](../getting-started.md)을 마치세요.

## 앱 만들기

```sh
nsgo init -module example.com/notes notes
cd notes
nsgo dev
```

`nsgo init -template notes notes`는 대신 완성된 앱을 만듭니다. 각 메모에 제목과 본문이 있고 `core.NewPersisted`로 저장되며, 이전에 저장한 메모로 앱을 시작하는 테스트도 있습니다. 이 페이지에서는 더 작은 앱을 단계별로 만듭니다.

## 앱 작성

`app.go`를 다음으로 바꿉니다.

```go program height=480
package main

import (
	"encoding/json"
	"strings"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// title is a note's first line.
func (n note) title() string {
	line, _, _ := strings.Cut(strings.TrimSpace(n.Text), "\n")
	if line == "" {
		return "New note"
	}
	return line
}

func main() { nsgo.Run(Root) }

func Root(cx *core.Scope) core.Node {
	store := cx.Storage()
	var saved []note
	if data, ok := store.GetItem("notes"); ok {
		json.Unmarshal([]byte(data), &saved)
	}
	notes := core.NewSignalFunc(cx, saved, nil)
	save := func(list []note) {
		notes.Set(list)
		data, _ := json.Marshal(list)
		store.SetItem("notes", string(data))
	}

	// A route is the ID of the note it edits, and 0 the list.
	nav := base.NewNav(cx, 0)

	find := func(id int) note {
		for _, n := range notes.Get() {
			if n.ID == id {
				return n
			}
		}
		return note{ID: id}
	}
	add := func() {
		id := 1
		for _, n := range notes.Get() {
			id = max(id, n.ID+1)
		}
		save(append([]note{{ID: id}}, notes.Get()...))
		nav.Push(id)
	}
	edit := func(id int, text string) {
		list := append([]note(nil), notes.Get()...)
		for i := range list {
			if list[i].ID == id {
				list[i].Text = text
			}
		}
		save(list)
	}
	remove := func(id int) {
		var list []note
		for _, n := range notes.Get() {
			if n.ID != id {
				list = append(list, n)
			}
		}
		save(list)
		nav.Pop(1)
	}

	return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, id int, _ func() int) base.NavPage {
		if id == 0 {
			return listPage(cx, notes.Get, nav.Push, add)
		}
		return ui.NavPage(cx, base.NavPage{
			TitleFunc: func() string { return find(id).title() },
			Children: []core.Node{core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(16)}, Children: []core.Node{
				ui.Input{
					Multiline:   true,
					Value:       func() string { return find(id).Text },
					OnChange:    func(text string) { edit(id, text) },
					Placeholder: "Write something",
					TestID:      "editor",
					Style:       core.Style{FlexGrow: 1},
				},
			}}},
		}, ui.NavHeader{
			OnBack:    func() { nav.Pop(1) },
			BackLabel: "Notes",
			Trailing: []core.Node{ui.IconButton{Icon: lucide.Trash, Label: "Delete", Variant: ui.IconButtonGhost,
				TestID: "delete", OnPress: func() { remove(id) }}},
		})
	})
}

func listPage(cx *core.Scope, notes func() []note, open func(int), add func()) base.NavPage {
	colors := ui.ColorsOf(cx)
	return ui.NavPage(cx, base.NavPage{
		Title: "Notes",
		Children: []core.Node{core.List{
			Count:         func() int { return len(notes()) },
			Key:           func(i int) any { return notes()[i].ID },
			EstimatedSize: 48,
			Style:         core.Style{FlexGrow: 1},
			Empty: core.View{Style: core.Style{Padding: core.All(16)}, Children: []core.Node{
				ui.Text("No notes yet.", 13, ui.Regular, colors.Muted),
			}},
			Row: func(cx *core.Scope, row core.ListRow) core.Node {
				n := notes()[row.Index()]
				return core.View{
					Role:    core.RoleButton,
					OnPress: func(core.PressEvent) { open(n.ID) },
					Style:   core.Style{Padding: core.Symmetric(12, 16), Borders: core.Edges{Bottom: 1}},
					StyleFunc: func() core.Style {
						return core.Style{BorderColor: colors.Border()}
					},
					Children: []core.Node{ui.Text(n.title(), 15, ui.Regular, colors.Text)},
				}
			},
		}},
	}, ui.NavHeader{
		Trailing: []core.Node{ui.IconButton{Icon: lucide.Plus, Label: "New note", Variant: ui.IconButtonGhost,
			TestID: "new", OnPress: add}},
	})
}
```

**+**를 누르고 입력하면 첫 줄이 메모의 제목이 됩니다. 앱을 재시작해도 메모가 남아 있습니다.

## 동작 원리

- **페이지 스택**: `base.NewNav`는 라우트 스택을 갖습니다. 라우트는 메모 ID이고 `0`이 목록입니다. `Push`로 메모를 열고 `Pop`으로 돌아가며, 아래의 목록은 스크롤 위치를 유지합니다.
- **헤더가 있는 페이지**: `ui.NavPage`는 페이지에 제목, 뒤로 버튼, 액션이 있는 `ui.NavHeader`를 붙입니다. iOS와 Android에서는 시스템이 헤더를 그립니다.
- **기기에 저장**: `cx.Storage()`는 키별로 문자열을 저장합니다. 앱은 시작할 때 메모를 읽고, 바뀔 때마다 JSON으로 저장합니다. 파일은 `cx.DataDir()`에 둡니다.
- **하나의 시그널로 모두**: 에디터, 헤더 제목, 목록 행이 모두 같은 `notes` 시그널을 읽으므로 입력하는 대로 함께 업데이트됩니다.

## 테스트

`app_test.go`를 바꿉니다. `nsgotest.Storage`는 전에 실행했던 것처럼 저장된 데이터로 앱을 시작합니다.

```go
package main

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestWriteANote(t *testing.T) {
	app := nsgotest.Start(t, Root)
	app.Find("text:No notes yet.")
	app.Press("id:new")
	app.Type("id:editor", "Groceries\nMilk")
	app.WaitFor("role:header Groceries", time.Second)
	if data, _ := app.Storage().GetItem("notes"); !strings.Contains(data, "Milk") {
		t.Fatalf("saved %q", data)
	}
}

func TestSavedNotes(t *testing.T) {
	app := nsgotest.Start(t, Root, nsgotest.Storage(map[string]string{
		"notes": `[{"id":1,"text":"Ideas\nA notes app"}]`,
	}))
	app.Press("text:Ideas")
	app.Press("id:delete")
	app.WaitFor("text:No notes yet.", time.Second)
}
```

```sh
nsgo test
```

## 다음

- [인기 GitHub 저장소](repos.md): 네트워크에서 불러오기.
- [내비게이션](../navigation.md): 모달, 메뉴, 탭 바.
