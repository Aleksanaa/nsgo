---
title: Select
description: Um valor de uma lista, em um menu suspenso ou sheet.
group: Componentes
order: 46
---

`ui.Select` escolhe um valor de uma lista, aberta como sheet em janelas pequenas com [`ui.SetAdapt`](../ui.md).

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Opções e busca

- Cada `ui.Option` tem um `Value` e um `Label`, e opcionalmente um `Group`, `Icon` ou `Disabled`.
- `OptionsFunc` segue um sinal.
- `Searchable` filtra enquanto você digita; `OnClear` adiciona um botão de limpar.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## Tamanho

Um select tem 200 pontos de largura, a menos que `Style` diga outra coisa. Sua altura e fonte seguem `Style`, para alinhar com um botão pequeno:

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## Teclado

Return, Espaço e as setas o abrem; digitar pula para uma opção. Escape o fecha sem mudança.

Precisa de gatilho ou aparência próprios? Use [`base.Select`](../authoring/base.md#select).
