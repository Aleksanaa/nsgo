---
title: Tabs
description: Listas de abas, controles segmentados e barras de abas.
group: Componentes
order: 50
---

`ui.Tabs` escolhe um entre poucos valores, como controle segmentado ou lista de abas. O app mostra o conteúdo do valor escolhido.

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "settings", Label: "Settings"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "Sections",
}
```

## Variantes e tamanhos

- `Variant`: `TabsSegmented` (padrão) ou `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall` ou `SizeLarge`.
- `Equal` dá a mesma largura às abas.
- Uma opção pode ter um `Icon`, `Disabled` ou seu próprio `Content`.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Barras de abas

`ui.TabShell` mantém as seções de nível superior de um app ao lado de uma barra de abas, embaixo ou em uma lateral. Com ícones do sistema, usa a barra do sistema no iOS e Android, e desenha a sua nos demais. Trocar de seção mantém o estado de cada uma.

`mobile.TabBar` é só a barra de abas do sistema no iOS e Android; nos demais, não ocupa espaço.

Veja [Navegação](../navigation.md#abas).

## Teclado

A lista de abas é uma parada de Tab; as setas passam de uma aba para outra.

Precisa de aparência própria? Use [`base.Tabs`](../authoring/base.md#tabs).
