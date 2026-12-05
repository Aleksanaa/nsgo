---
title: "Örnek: Yapılacaklar uygulaması"
description: Sinyaller, bir liste ve bir testle küçük bir yapılacaklar uygulaması oluşturun.
group: Başlarken
order: 11
---

Bir yapılacaklar uygulaması oluşturun: öğe ekleyin, işaretleyin, silin. [Kurulumdan](../getting-started.md) sonra yaklaşık on dakika.

## Uygulamayı oluşturmak

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Uygulamayı yazmak

`app.go` dosyasını şununla değiştirin:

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

Kaydedin; uygulama yeniden başlar. Bir görev yazın, **Add**'e basın ve işaretleyin.

## Nasıl çalışır

- **Durumu sinyaller tutar.** `items`, `draft` ve `nextID` sinyaldir. Biri değişince yalnızca onu okuyan kısım güncellenir. Bir dilim `core.NewSignalFunc` gerektirir, çünkü `core.NewSignal` `==` ile karşılaştırır.
- **Güncellemeler yeni bir dilim oluşturur.** `items.Update` yeni bir dilim döndürür ve her görevin `id`'si satırının `Key`'idir; böylece satırlar öğeleriyle birlikte kalır.
- **Görünümler flexbox ile yerleşir.** Kök `core.View`, `FlexGrow: 1` ile pencereyi doldurur; giriş satırı `Direction: core.Row` ayarlar.
- **Giriş alanı denetimlidir.** `draft.Get` değeridir ve `draft.Set` her değişikliği alır. `OnSubmit`, Return ile görevi ekler.
- **Liste yalnızca görünen satırları oluşturur.** `core.List` `Count`'u sorar ve satırları kaydırıldıkça oluşturur. Hiç satır yoksa `Empty` görünür.
- **Görünümü `ui` verir.** Denetimleri açık veya koyu temayı izler. `ui.ColorsOf(cx)`, uygulamanın kendi çizdiği şeyler için aynı renkleri verir.

## Test etmek

`app_test.go` dosyasını şununla değiştirin:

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

Test, uygulamayı pencere olmadan çalıştırır, öğeleri metin veya test kimliğiyle bulur ve bir kullanıcı gibi davranır. `nsgo test -target ios_simulator` onu simülatörde çalıştırır.

## Yayınlamak

```sh
nsgo build
```

Bu, `nsgo.yaml` içindeki her hedef için `dist/` altına bir sürüm derler. Yükleyiciler, imzalama ve mağazalar için [Derleme](../building/index.md) bölümüne bakın.

## Sonraki adımlar

- [Not uygulaması](notes.md) ve [popüler GitHub depoları](repos.md): iki uygulama daha.
- [Bileşenler ve durum](../components.md), [yerleşim](../layout.md) ve [stiller](../styles.md).
- [Test](../testing.md).
