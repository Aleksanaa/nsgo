---
title: Aspectos y temas
description: Toma los colores del tema y da variantes y tamaños a un componente.
group: Escribir componentes
order: 102
---

Un componente con estilo envuelve uno sin estilo, en su propio paquete como `chipsui`, y solo elige estilos.

## Colores del tema

Lee los colores dentro de un `StyleFunc`, que se vuelve a ejecutar cuando cambian el tema o la apariencia. Nunca fijes un color en el código: falla en modo oscuro.

```go
// Toggle is chips.Toggle in the theme's colors.
type Toggle struct {
	On       func() bool
	OnChange func(bool)
	Label    string
}

func (t Toggle) Render(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	on := func() bool { return t.On != nil && t.On() }
	return chips.Toggle{On: t.On, OnChange: t.OnChange, Label: t.Label,
		Class: "flex-row items-center gap-2 rounded-full px-3 py-1",
		StyleFunc: func() core.Style {
			if on() {
				return core.Style{Background: colors.Accent()}
			}
			return core.Style{Background: colors.Inset()}
		},
		DotClass: "size-2 rounded-full",
		DotStyleFunc: func() core.Style {
			if on() {
				return core.Style{Background: colors.OnAccent()}
			}
			return core.Style{Background: colors.Faint()}
		},
		Children: []core.Node{ui.Text(t.Label, 13, ui.Medium, colors.Text)},
	}
}
```

## Roles propios

Un color que falta en la paleta va en `Palette.Colors` con un nombre propio, en ambas apariencias. Las apps pueden sustituirlo:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Léelo con `cx.Palette().Color("chip")`, que dice si el tema lo tiene, para recurrir a un rol si no.

## Variantes

Varios aspectos toman `Variant`, un tipo propio del componente cuyo valor cero es el predeterminado, nunca booleanos ni un tipo de color compartido:

```go
// ToggleVariant is a toggle's look.
type ToggleVariant uint8

const (
	// ToggleSolid fills the pill with the accent when on.
	ToggleSolid ToggleVariant = iota
	// ToggleOutline draws its edge in the accent instead.
	ToggleOutline
)
```

## Tamaños

La mayoría de componentes necesitan un solo tamaño. Uno que necesita más toma `Size`, un `ui.Size` predeterminado, pequeño o grande, como `ui.Button`; `Size.Height()` da su altura. Una forma como un avatar toma `Size` en puntos.
