---
title: Componentes e estado
description: Elementos, componentes, sinais e estilos.
group: Conceitos principais
order: 20
---

## Elementos

A tela é uma árvore de elementos, que são structs Go simples. `core` tem as primitivas, como `View`, `Text`, `Image`, `Scroll` e `Input`. `ui` tem os controles estilizados, como `Button` e `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Outros elementos mostram [páginas web, vídeo e a câmera](web-views.md).

## Componentes

Um componente é uma função que recebe um escopo e retorna um elemento. Ele roda **uma vez**; sinais conduzem o que muda depois.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

Um componente com props é um tipo com um método `Render`:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Sinais

Um sinal guarda um valor. Uma função que o lê, como `ContentFunc`, roda de novo quando ele muda, e só essa parte da tela se atualiza.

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

Para uma lista, `core.NewCollection` guarda cada item em seu próprio sinal, então mudar um item atualiza uma linha:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

Mais estado construído sobre sinais:

- `core.NewSelector`: qual chave está selecionada, atualizando só as linhas que mudam.
- `core.NewHistory`: um valor com desfazer e refazer.
- `core.NewPersisted`: um valor salvo no armazenamento do app.
- `core.From`: um valor de fora, como uma assinatura em outra goroutine.

## Estilos

`core.Style` segue o CSS: flexbox e grid, espaçamento interno, cantos, bordas, sombras e mais. Elementos também aceitam classes Tailwind:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

Veja [Layout](layout.md) e [Estilos e temas](styles.md).

## Apps de desktop

`nsgo.Run(Root)` mostra uma janela. Um app de desktop que abre suas próprias janelas, painéis e ícones de bandeja passa uma função do app: veja [Janelas e painéis](windows.md).

## Terminal

`base/terminal` executa um terminal: veja [Terminal](terminal.md).
