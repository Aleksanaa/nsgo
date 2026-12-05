---
title: 外观与主题
description: 从主题取色，并为组件提供变体和尺寸。
group: 编写组件
order: 102
---

带样式的组件包装一个无样式组件，放在自己的包中（比如 `chipsui`），只负责选择样式。

## 从主题取色

在 `StyleFunc` 中读取颜色，主题或外观变化时它会重新运行。不要写死颜色：在深色模式下会出问题。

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

## 自定义角色

调色板中没有的颜色，以你自己的名称放进 `Palette.Colors`，浅色和深色都要设置。应用可以覆盖它：

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

用 `cx.Palette().Color("chip")` 读取，它会说明主题中是否有这个颜色，没有时可以退回某个角色。

## 变体

多种外观用 `Variant`，它是组件自己的类型，零值是默认外观，不要用布尔字段或共享的颜色类型：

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

大多数组件只需要一种尺寸。需要多种时用 `Size`，即默认、小、大三种 `ui.Size`，与 `ui.Button` 一致；`Size.Height()` 给出高度。头像这样的形状用以点为单位的 `Size`。
