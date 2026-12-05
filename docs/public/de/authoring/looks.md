---
title: Aussehen und Themes
description: Farben aus dem Theme nehmen und einer Komponente Varianten und Größen geben.
group: Komponenten schreiben
order: 102
---

Eine gestylte Komponente umschließt eine ungestylte, in einem eigenen Paket wie `chipsui`, und wählt nur Stile.

## Farben aus dem Theme

Lies Farben in einer `StyleFunc`, die erneut läuft, wenn sich Theme oder Erscheinungsbild ändern. Codiere nie eine Farbe fest: Sie bricht im Dunkelmodus.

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

## Eigene Rollen

Eine Farbe, die der Palette fehlt, gehört unter eigenem Namen in `Palette.Colors`, in beiden Erscheinungsbildern. Apps können sie überschreiben:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Lies sie mit `cx.Palette().Color("chip")`, das sagt, ob das Theme sie hat, damit du auf eine Rolle zurückfallen kannst.

## Varianten

Mehrere Aussehen nehmen `Variant`, einen eigenen Typ der Komponente, dessen Nullwert der Standard ist, nie Booleans oder einen geteilten Farbtyp:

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

## Größen

Die meisten Komponenten brauchen eine Größe. Eine, die mehr braucht, nimmt `Size`, eine `ui.Size` mit Standard, klein oder groß, passend zu `ui.Button`; `Size.Height()` liefert ihre Höhe. Eine Form wie ein Avatar nimmt `Size` in Punkten.
