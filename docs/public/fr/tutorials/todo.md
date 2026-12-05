---
title: "Exemple : une application de tâches"
description: Construire une petite application de tâches avec des signaux, une liste et un test.
group: Démarrer
order: 11
---

Construisez une application de tâches : ajouter des éléments, les cocher, les supprimer. Une dizaine de minutes, après l'[installation](../getting-started.md).

## Créer l'application

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Écrire l'application

Remplacez `app.go` par :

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

Enregistrez, et l'application redémarre. Tapez une tâche, appuyez sur **Add** et cochez-la.

## Comment ça marche

- **Les signaux gardent l'état.** `items`, `draft` et `nextID` sont des signaux. Quand l'un change, seul ce qui le lit se met à jour. Une slice demande `core.NewSignalFunc`, car `core.NewSignal` compare avec `==`.
- **Les mises à jour créent une nouvelle slice.** `items.Update` renvoie une nouvelle slice, et l'`id` de chaque tâche est la `Key` de sa ligne, pour que les lignes restent avec leurs éléments.
- **Les vues se disposent en flexbox.** La `core.View` racine remplit la fenêtre avec `FlexGrow: 1` ; la ligne de saisie fixe `Direction: core.Row`.
- **Le champ est contrôlé.** `draft.Get` est sa valeur et `draft.Set` reçoit chaque changement. `OnSubmit` ajoute la tâche avec Entrée.
- **La liste ne construit que les lignes visibles.** `core.List` demande `Count` et construit les lignes à mesure qu'elles défilent. `Empty` s'affiche quand il n'y en a aucune.
- **`ui` donne l'apparence.** Ses contrôles suivent le thème, clair ou sombre. `ui.ColorsOf(cx)` donne les mêmes couleurs pour ce que l'application dessine elle-même.

## La tester

Remplacez `app_test.go` par :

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

Le test lance l'application sans fenêtre, trouve les éléments par texte ou identifiant de test, et agit comme un utilisateur. `nsgo test -target ios_simulator` le lance dans le simulateur.

## La publier

```sh
nsgo build
```

Cela compile une version pour chaque cible de `nsgo.yaml`, dans `dist/`. Voir [Compilation](../building/index.md) pour les installeurs, la signature et les stores.

## Ensuite

- [Une application de notes](notes.md) et [dépôts GitHub populaires](repos.md) : deux autres applications.
- [Composants et état](../components.md), [mise en page](../layout.md) et [styles](../styles.md).
- [Tests](../testing.md).
