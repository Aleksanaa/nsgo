---
title: 外觀與主題
description: 從主題取色，併為元件提供變體和尺寸。
group: 撰寫元件
order: 102
---

帶樣式的元件包裝一個無樣式元件，放在自己的套件中（比如 `chipsui`），只負責選擇樣式。

## 從主題取色

在 `StyleFunc` 中讀取顏色，主題或外觀變化時它會重新執行。不要寫死顏色：在深色模式下會出問題。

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

## 自定義角色

調色盤中沒有的顏色，以你自己的名稱放進 `Palette.Colors`，淺色和深色都要設定。應用程式可以覆蓋它：

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

用 `cx.Palette().Color("chip")` 讀取，它會說明主題中是否有這個顏色，沒有時可以退回某個角色。

## 變體

多種外觀用 `Variant`，它是元件自己的型別，零值是預設外觀，不要用布林欄位或共享的顏色型別：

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

## 尺寸

大多陣列件只需要一種尺寸。需要多種時用 `Size`，即預設、小、大三種 `ui.Size`，與 `ui.Button` 一致；`Size.Height()` 給出高度。頭像這樣的形狀用以點為單位的 `Size`。
