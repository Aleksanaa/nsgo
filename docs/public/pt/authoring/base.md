---
title: Componentes sem estilo
description: Os controles do NSGo sem aparência, para estilizar parte por parte ou construir uma biblioteca estilizada por cima.
group: Escrevendo componentes
order: 103
---

`base` tem cada controle de `ui`, com comportamento, estado e acessibilidade, mas sem aparência. Cada parte recebe um `Class`, `Style` e `StyleFunc` ([Partes e estados](parts.md)), para você dar seu próprio design, ou envolvê-lo como o `ui` faz ([Aparências e temas](looks.md)). A galeria mostra cada um ao lado da sua forma `ui`.

Os controles recebem `Invalid` para seguir um sinal de validação, estilizado com `aria-invalid:`.

## Button

`base.Button` pega sua aparência de `Style` e seu conteúdo de `Children`:

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected` e `Expanded` informam o estado aos estilos e aos leitores de tela. `OnPressDown` e `OnPressUp` dão retorno ao toque.

## Checkbox

Um estilo para a caixa, outro para o indicador, e sua marca:

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "Remember me",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "Remember me"}},
}
```

As classes `checked:` chegam ao indicador. `OnChangeEvent` também recebe as teclas modificadoras do toque, para seleção de intervalo com Shift.

## Switch

Um trilho e um botão, e depois o rótulo:

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "Dark appearance",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

## Slider

`base.Slider` recebe `base.SingleValue(v)` ou `base.RangeValue(low, high)`, e estiliza separadamente o trilho, o indicador e os botões:

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SingleValue(level.Get()) },
	OnChange:   func(v base.SliderValue) { level.Set(v.End) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "Level",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Axis` o deixa vertical, `Marks` adiciona marcas, e `OnChangeEnd` avisa quando um arrasto termina.

## Rating

`base.Rating` desenha cada estrela pelo quanto ela está cheia, de 0 a 1:

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "Rating",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

`Half` permite meias estrelas. É uma única parada de Tab ajustável.

## Select

`base.Select` recebe itens e um valor `*string`, `nil` para nenhum. Estilize o gatilho, o popup e as linhas:

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "Small"}, {Value: "m", Title: "Medium"}}
	},
	Value:      choice.Get,
	OnChange:   choice.Set,
	Label:      "Size",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

Itens com o mesmo `Group` compartilham um cabeçalho; `SearchField` adiciona busca; `Cleanable` adiciona um botão de limpar.

## Tabs

`base.Tabs` contém `base.Tab`s e desenha o indicador a partir de `IndicatorStyle`:

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` recebe estilos de fundo, camada e popup, uma `Animation` ou um `TransitionShader`, e seus filhos. `OnConfirm` roda com Return. `Presentation` escolhe uma apresentação do iOS. `base.Sheet` desliza de qualquer borda; `base.Popover` se ancora a um gatilho. `base.ShowAlertDialog` mostra o alerta do sistema:

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "Delete the note?",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "Delete" {
		remove()
	}
})
```

## Menu

`base.Menu` abre itens a partir do seu gatilho, e `base.ContextMenu` no ponteiro. `Checked` torna um item marcável, e `Indicator` desenha sua marca:

```go
base.Menu{Trigger: core.Text{Content: "Actions"}, Children: []core.Node{
	base.MenuItem{Label: "Show sidebar", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "Share", Children: []core.Node{
		base.MenuItem{Label: "Copy link", OnSelect: copyLink},
		base.MenuItem{Label: "Email", OnSelect: emailLink},
	}},
}}
```

## EmojiPicker

`base.EmojiPicker` busca cada emoji pelos nomes nos idiomas do app, com categorias, recentes e tons de pele:

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` é a forma com tema.
