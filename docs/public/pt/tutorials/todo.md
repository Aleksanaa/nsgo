---
title: "Exemplo: um app de tarefas"
description: Construa um pequeno app de tarefas com sinais, uma lista e um teste.
group: Primeiros passos
order: 11
---

Construa um app de tarefas: adicionar itens, marcá-los como feitos, excluí-los. Cerca de dez minutos, depois da [configuração](../getting-started.md).

## Criar o app

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Escrever o app

Substitua `app.go` por:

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

Salve, e o app reinicia. Digite uma tarefa, pressione **Add** e marque-a.

## Como funciona

- **Sinais guardam o estado.** `items`, `draft` e `nextID` são sinais. Quando um muda, só o que o lê se atualiza. Uma slice precisa de `core.NewSignalFunc`, pois `core.NewSignal` compara com `==`.
- **Atualizações criam uma nova slice.** `items.Update` retorna uma nova slice, e o `id` de cada tarefa é a `Key` da sua linha, para que as linhas fiquem com seus itens.
- **Views se organizam em flexbox.** A `core.View` raiz preenche a janela com `FlexGrow: 1`; a linha de entrada define `Direction: core.Row`.
- **O campo é controlado.** `draft.Get` é seu valor e `draft.Set` recebe cada mudança. `OnSubmit` adiciona a tarefa com Return.
- **A lista só constrói as linhas visíveis.** `core.List` pede `Count` e constrói as linhas conforme elas entram na tela. `Empty` aparece quando não há nenhuma.
- **`ui` dá a aparência.** Seus controles seguem o tema, claro ou escuro. `ui.ColorsOf(cx)` dá as mesmas cores para o que o app desenha por conta própria.

## Testar

Substitua `app_test.go` por:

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

O teste executa o app sem janela, encontra elementos por texto ou ID de teste e age como um usuário. `nsgo test -target ios_simulator` o executa no simulador.

## Lançar

```sh
nsgo build
```

Isso compila uma versão para cada alvo do `nsgo.yaml`, em `dist/`. Veja [Compilação](../building/index.md) para instaladores, assinatura e lojas.

## Próximos passos

- [Um app de notas](notes.md) e [repositórios populares do GitHub](repos.md): mais dois apps.
- [Componentes e estado](../components.md), [layout](../layout.md) e [estilos](../styles.md).
- [Testes](../testing.md).
