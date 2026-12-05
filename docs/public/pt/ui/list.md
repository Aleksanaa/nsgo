---
title: List
description: Qualquer número de linhas, construídas só quando visíveis, com seleção.
group: Componentes
order: 48
---

`ui.List` mostra linhas em uma scroll view nativa e só constrói as próximas da tela.

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		item := items[row.Index()]
		return ui.Text(item.Title, 13, ui.Regular, colors.Text)
	},
}
```

## Linhas

`Count` diz quantas, `Row` constrói uma, e `Key` dá identidade a cada linha. Use um ID, não o índice, quando as linhas podem se mover:

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

As linhas podem ter alturas diferentes; `EstimatedSize` é uma estimativa para as ainda não construídas.

`Header`, `Footer` e `Empty` adicionam conteúdo em volta das linhas; `Gap` e `Columns` as organizam.

## Seleção

`ui.NewSelection(cx, multiple)` cria uma seleção. As setas a movem, Shift a estende, e Return ou um clique duplo chama `OnActivate`.

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
ui.List{
	Count: count, Key: func(i int) any { return items[i].ID },
	Selection: selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   func(i int) string { return items[i].Title },
	Row: func(cx *core.Scope, row core.ListRow) core.Node { return rowContent(cx, items[row.Index()]) },
}
```

- `OnSelectionChange` roda quando o usuário muda a seleção, não quando o app muda.
- `TapSelects` faz um toque selecionar em vez de abrir, em celulares.
- `RowLabel` nomeia uma linha para leitores de tela e busca ao digitar.

## Carregamento e rolagem

`OnLoadMore` roda perto do fim. `Ref` rola com `ScrollToIndex` e `ScrollToEnd`. Mais em [Listas e rolagem](../lists.md).
