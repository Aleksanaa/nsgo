---
title: Görünümler ve temalar
description: Renkleri temadan alın ve bir bileşene varyantlar ve boyutlar verin.
group: Bileşen yazma
order: 102
---

Stilli bir bileşen, `chipsui` gibi kendi paketinde stilsiz bir bileşeni sarar ve yalnızca stil seçer.

## Temadan renkler

Renkleri, tema veya görünüm değiştiğinde yeniden çalışan bir `StyleFunc` içinde okuyun. Bir rengi asla koda sabitlemeyin: koyu modda bozulur.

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

## Kendi rolleriniz

Palette olmayan bir renk, iki görünümde de kendi adınızla `Palette.Colors`'a gider. Uygulamalar onu değiştirebilir:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Onu, temanın ona sahip olup olmadığını söyleyen `cx.Palette().Color("chip")` ile okuyun; böylece bir role geri dönebilirsiniz.

## Varyantlar

Birkaç görünüm, sıfır değeri varsayılan olan, bileşene ait bir tür olan `Variant`'ı alır; asla boolean'lar veya paylaşılan bir renk türü değil:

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

## Boyutlar

Çoğu bileşen tek bir boyuta ihtiyaç duyar. Daha fazlasına ihtiyaç duyan, `ui.Button`'a uyan, varsayılan, küçük veya büyük bir `ui.Size` olan `Size`'ı alır; `Size.Height()` yüksekliğini verir. Avatar gibi bir şekil `Size`'ı nokta olarak alır.
