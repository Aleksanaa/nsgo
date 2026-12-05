---
title: "Beispiel: Eine Todo-App"
description: Eine kleine Todo-App mit Signalen, einer Liste und einem Test bauen.
group: Erste Schritte
order: 11
---

Baue eine Todo-App: Einträge hinzufügen, abhaken, löschen. Etwa zehn Minuten, nach der [Einrichtung](../getting-started.md).

## Die App erstellen

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Die App schreiben

Ersetze `app.go` durch:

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

Speichern, und die App startet neu. Tippe eine Aufgabe, drücke **Add** und hake sie ab.

## So funktioniert es

- **Signale halten den Zustand.** `items`, `draft` und `nextID` sind Signale. Ändert sich eines, aktualisiert sich nur, was es liest. Ein Slice braucht `core.NewSignalFunc`, da `core.NewSignal` mit `==` vergleicht.
- **Updates erzeugen einen neuen Slice.** `items.Update` gibt einen neuen Slice zurück, und die `id` jedes Todos ist der `Key` seiner Zeile, sodass Zeilen bei ihren Einträgen bleiben.
- **Views ordnen sich per Flexbox an.** Die Wurzel-`core.View` füllt das Fenster mit `FlexGrow: 1`; die Eingabezeile setzt `Direction: core.Row`.
- **Das Eingabefeld ist kontrolliert.** `draft.Get` ist sein Wert und `draft.Set` nimmt jede Änderung. `OnSubmit` fügt die Aufgabe mit Return hinzu.
- **Die Liste baut nur sichtbare Zeilen.** `core.List` fragt nach `Count` und baut Zeilen, wenn sie hereinscrollen. `Empty` erscheint, wenn es keine gibt.
- **`ui` liefert das Aussehen.** Seine Steuerelemente folgen dem Theme, hell oder dunkel. `ui.ColorsOf(cx)` liefert dieselben Farben für das, was die App selbst zeichnet.

## Testen

Ersetze `app_test.go` durch:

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

Der Test startet die App ohne Fenster, findet Elemente über Text oder Test-ID und handelt wie ein Nutzer. `nsgo test -target ios_simulator` führt ihn im Simulator aus.

## Ausliefern

```sh
nsgo build
```

Das baut ein Release für jedes Ziel in `nsgo.yaml` nach `dist/`. Installer, Signieren und Stores stehen unter [Erstellen](../building/index.md).

## Weiter

- [Eine Notizen-App](notes.md) und [beliebte GitHub-Repositorys](repos.md): zwei weitere Apps.
- [Komponenten und Zustand](../components.md), [Layout](../layout.md) und [Stile](../styles.md).
- [Testen](../testing.md).
