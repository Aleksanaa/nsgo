---
title: "Ví dụ: Ứng dụng việc cần làm"
description: Xây một ứng dụng việc cần làm nhỏ với signal, danh sách và kiểm thử.
group: Bắt đầu
order: 11
---

Xây một ứng dụng việc cần làm: thêm mục, đánh dấu xong, xóa. Khoảng mười phút, sau khi [cài đặt](../getting-started.md).

## Tạo ứng dụng

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Viết ứng dụng

Thay `app.go` bằng:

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

Lưu lại, ứng dụng khởi động lại. Gõ một việc, nhấn **Add** và đánh dấu nó.

## Cách hoạt động

- **Signal giữ trạng thái.** `items`, `draft` và `nextID` là signal. Khi một signal đổi, chỉ phần đọc nó cập nhật. Slice cần `core.NewSignalFunc`, vì `core.NewSignal` so sánh bằng `==`.
- **Cập nhật tạo slice mới.** `items.Update` trả về slice mới, và `id` của mỗi việc là `Key` của dòng, nên dòng luôn đi cùng mục của nó.
- **View bố cục theo flexbox.** `core.View` gốc lấp đầy cửa sổ với `FlexGrow: 1`; dòng nhập đặt `Direction: core.Row`.
- **Ô nhập được kiểm soát.** `draft.Get` là giá trị của nó và `draft.Set` nhận mỗi thay đổi. `OnSubmit` thêm việc khi nhấn Return.
- **Danh sách chỉ dựng dòng đang thấy.** `core.List` hỏi `Count` và dựng dòng khi chúng cuộn vào. `Empty` hiện khi chưa có dòng nào.
- **`ui` lo giao diện.** Các điều khiển của nó theo chủ đề, sáng hoặc tối. `ui.ColorsOf(cx)` cho cùng các màu đó cho những gì ứng dụng tự vẽ.

## Kiểm thử

Thay `app_test.go` bằng:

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

Bài kiểm thử chạy ứng dụng không cửa sổ, tìm phần tử theo văn bản hoặc test ID và thao tác như người dùng. `nsgo test -target ios_simulator` chạy nó trong trình giả lập.

## Phát hành

```sh
nsgo build
```

Lệnh này build bản phát hành cho từng target trong `nsgo.yaml`, vào `dist/`. Xem [Build](../building/index.md) cho trình cài đặt, ký và cửa hàng.

## Tiếp theo

- [Ứng dụng ghi chú](notes.md) và [kho GitHub phổ biến](repos.md): thêm hai ứng dụng.
- [Thành phần và trạng thái](../components.md), [bố cục](../layout.md) và [kiểu dáng](../styles.md).
- [Kiểm thử](../testing.md).
