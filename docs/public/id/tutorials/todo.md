---
title: "Contoh: Aplikasi daftar tugas"
description: Bangun aplikasi daftar tugas kecil dengan sinyal, daftar, dan tes.
group: Mulai
order: 11
---

Bangun aplikasi daftar tugas: tambah item, centang, hapus. Sekitar sepuluh menit, setelah [persiapan](../getting-started.md).

## Membuat aplikasi

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Menulis aplikasi

Ganti `app.go` dengan:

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

Simpan, dan aplikasi dimulai ulang. Ketik tugas, tekan **Add**, lalu centang.

## Cara kerjanya

- **Sinyal menyimpan state.** `items`, `draft`, dan `nextID` adalah sinyal. Saat satu berubah, hanya yang membacanya yang diperbarui. Slice butuh `core.NewSignalFunc`, karena `core.NewSignal` membandingkan dengan `==`.
- **Pembaruan membuat slice baru.** `items.Update` mengembalikan slice baru, dan `id` setiap tugas adalah `Key` barisnya, sehingga baris tetap bersama item-nya.
- **View ditata dengan flexbox.** `core.View` akar mengisi jendela dengan `FlexGrow: 1`; baris input mengatur `Direction: core.Row`.
- **Input dikendalikan.** `draft.Get` adalah nilainya dan `draft.Set` menerima setiap perubahan. `OnSubmit` menambah tugas saat Return.
- **Daftar hanya membangun baris yang terlihat.** `core.List` menanyakan `Count` dan membangun baris saat digulir masuk. `Empty` tampil saat belum ada baris.
- **`ui` memberi tampilan.** Kontrolnya mengikuti tema, terang atau gelap. `ui.ColorsOf(cx)` memberi warna yang sama untuk apa yang digambar aplikasi sendiri.

## Mengujinya

Ganti `app_test.go` dengan:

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

Tes menjalankan aplikasi tanpa jendela, menemukan elemen lewat teks atau test ID, dan bertindak seperti pengguna. `nsgo test -target ios_simulator` menjalankannya di simulator.

## Merilisnya

```sh
nsgo build
```

Perintah ini mem-build rilis untuk setiap target di `nsgo.yaml`, ke `dist/`. Lihat [Build](../building/index.md) untuk installer, penandatanganan, dan toko.

## Selanjutnya

- [Aplikasi catatan](notes.md) dan [repositori GitHub populer](repos.md): dua aplikasi lagi.
- [Komponen dan state](../components.md), [tata letak](../layout.md), dan [gaya](../styles.md).
- [Pengujian](../testing.md).
