---
title: Navegação
description: Pilhas de navegação, cabeçalhos, modais, menus e barras de abas.
group: Conceitos principais
order: 27
---

## Uma pilha

`base.NewNav` guarda uma pilha de páginas: `Push` abre uma, `Pop` volta, `PopToRoot` retorna à primeira, `Replace` troca a do topo. As páginas de baixo continuam montadas com seu estado. `ui.NavPage` dá a uma página um fundo e um `ui.NavHeader`.

```go
nav := base.NewNav(cx, "inbox")

return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, depth func() int) base.NavPage {
	if route == "inbox" {
		return ui.NavPage(cx, base.NavPage{Title: "Inbox", Children: []core.Node{
			ui.Button{Text: "Open a message", OnPress: func() { nav.Push("message") }},
		}}, ui.NavHeader{})
	}
	return ui.NavPage(cx, base.NavPage{Title: "Message"}, ui.NavHeader{
		OnBack: func() { nav.Pop(1) }, BackLabel: "Inbox",
		Trailing: []core.Node{ui.IconButton{Icon: lucide.Archive, Label: "Archive", Variant: ui.IconButtonGhost, OnPress: archive}},
	})
})
```

No iOS e Android, o sistema desenha o cabeçalho, seu botão de voltar e sua transição. Nos demais, o `ui` o desenha.

- O `Header` próprio de uma página substitui o título, por exemplo por um campo de busca.
- `HeaderLargeTitle` mostra um título grande que se recolhe quando a página rola.
- `HeaderTitleStyle` define a fonte do título.
- `cx.OnBackPress` roda antes de voltar, para mudanças não salvas. `NoPopOnSwipe` desativa o gesto de voltar do iOS.

## Tela cheia

`mobile.Immersive(cx, true)` esconde as barras do sistema em celulares, e `false` as traz de volta. Uma página ou diálogo pode pedir isso enquanto aparece com `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}`.

## Modais

`ui.Dialog` mostra uma superfície sobre o app; `ui.Sheet` desliza um painel para cima. Ambos fecham com Escape ou um toque fora.

```go
ui.Dialog{
	Open:         dialog.Get,
	OnOpenChange: func(open bool, _ base.Reason) { dialog.Set(open) },
	Title:        "Rename",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { dialog.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

`ui.AlertDialog` pede confirmação, e `cx.ShowAlert` mostra o alerta do sistema ([Dialog](ui/dialog.md)).

## Menus

`ui.Menu` abre itens a partir de um botão. `ui.ContextMenu` os abre com clique direito ou toque longo. `ui.Popover`, `ui.HoverCard` e `ui.Tooltip` mostram outro conteúdo ao lado de um controle.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

O `OnPress` de um popover pode retornar false para continuar fechado, para uma ação que só às vezes pergunta antes:

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## Abas

- `ui.Tabs` é um controle segmentado ou uma lista de abas.
- `ui.Sidebar` contém as seções de uma barra lateral de desktop.
- `ui.TabShell` mantém as seções de nível superior ao lado de uma barra de abas. Com ícones do sistema, usa a barra do sistema no iOS e Android, e desenha a sua nos demais. `BarHidden` a esconde em páginas de detalhe.
- `mobile.TabBar` é a barra de abas do sistema no iOS e Android, com aparência Liquid Glass ou Material. `Badge` mostra um número ou um ponto.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` diz se a barra do sistema aparece; nos demais, use `ui.Tabs`.
