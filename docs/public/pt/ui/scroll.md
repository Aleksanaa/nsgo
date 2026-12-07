---
title: Scroll
description: A scroll view da plataforma, com paginação, encaixe, zoom e atualização.
group: Componentes
order: 49
---

`core.Scroll` é a scroll view da própria plataforma. Ela preenche seu contêiner, e seu conteúdo rola.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

Coloque o espaçamento interno no conteúdo, para a barra de rolagem ficar na borda.

## Comportamento

`Behavior` define paginação, encaixe, ricochete e quando o teclado se esconde:

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal` rola na horizontal.
- `MinZoomScale` e `MaxZoomScale` permitem zoom com pinça.
- `HideIndicator` esconde a barra de rolagem; `Bar` desenha a sua.

## Puxar para atualizar

Defina `OnRefresh`, e `Refreshing` enquanto o trabalho roda:

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## Rolar pelo código

`Ref` rola com `ScrollTo` e `ScrollToEnd`. `ScrollBy` move o deslocamento por uma diferença e deixa um arrasto ou inércia continuar, para compensar uma linha acima que mediu mais do que o estimado. Uma view dentro dela se traz à vista com `Reveal`:

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` informa o deslocamento; `OffsetValues` o acompanha a cada quadro, para um cabeçalho que se recolhe ao rolar.

`AnchorContent` mantém a posição do leitor quando conteúdo é adicionado acima, como quando mensagens antigas de chat carregam.

## Bordas

Cada plataforma mantém seu efeito de borda: um elástico no macOS e iOS, um esticamento no Android, uma parada no Windows e Linux.
