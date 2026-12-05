---
title: "Ví dụ: Ứng dụng ghi chú"
description: Xây ứng dụng ghi chú với ngăn xếp điều hướng, trình soạn và ghi chú lưu trên thiết bị.
group: Bắt đầu
order: 12
---

Xây ứng dụng ghi chú: một danh sách, một trang sửa ghi chú, và ghi chú còn nguyên sau khi khởi động lại. Hãy [cài đặt](../getting-started.md) trước.

## Tạo ứng dụng

```sh
nsgo init -module example.com/notes notes
cd notes
nsgo dev
```

`nsgo init -template notes notes` thay vào đó tạo ứng dụng hoàn chỉnh: mỗi ghi chú có tiêu đề và nội dung, được lưu bằng `core.NewPersisted`, cùng các bài kiểm thử khởi động ứng dụng với ghi chú đã lưu trước đó. Trang này xây dựng từng bước một phiên bản nhỏ hơn.

## Viết ứng dụng

Thay `app.go` bằng:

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

Nhấn **+** và gõ; dòng đầu tiên thành tiêu đề ghi chú. Khởi động lại ứng dụng: ghi chú vẫn còn.

## Cách hoạt động

- **Ngăn xếp trang.** `base.NewNav` giữ ngăn xếp các route: ID ghi chú, với `0` cho danh sách. `Push` mở ghi chú, `Pop` quay lại, và danh sách bên dưới giữ vị trí cuộn.
- **Trang có thanh tiêu đề.** `ui.NavPage` cho trang một `ui.NavHeader` với tiêu đề, nút quay lại và hành động. iOS và Android vẽ thanh tiêu đề native.
- **Lưu trữ trên thiết bị.** `cx.Storage()` giữ chuỗi theo khóa. Ứng dụng đọc ghi chú khi khởi động và lưu dạng JSON sau mỗi thay đổi. Tệp đặt trong `cx.DataDir()`.
- **Một signal cho tất cả.** Trình soạn, tiêu đề và dòng danh sách đều đọc cùng signal `notes`, nên cập nhật ngay khi bạn gõ.

## Kiểm thử

Thay `app_test.go`. `nsgotest.Storage` khởi động ứng dụng với dữ liệu đã lưu, như thể nó đã chạy trước đó:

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

## Tiếp theo

- [Kho GitHub phổ biến](repos.md): tải từ mạng.
- [Điều hướng](../navigation.md): modal, menu và thanh tab.
