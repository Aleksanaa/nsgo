---
title: 외형과 테마
description: 테마에서 색을 가져오고, 컴포넌트에 변형과 크기를 줍니다.
group: 컴포넌트 작성
order: 102
---

스타일 있는 컴포넌트는 `chipsui` 같은 자신의 패키지에서 스타일 없는 것을 감싸고 스타일만 고릅니다.

## 테마의 색

색은 `StyleFunc` 안에서 읽습니다. 테마나 외형이 바뀌면 다시 실행됩니다. 색을 하드코딩하지 마세요. 다크 모드에서 깨집니다.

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

## 자신의 역할

팔레트에 없는 색은 자신의 이름으로 `Palette.Colors`에 라이트와 다크 모두 넣습니다. 앱이 덮어쓸 수 있습니다.

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

`cx.Palette().Color("chip")`으로 읽습니다. 테마에 있는지도 알려 주므로 없으면 역할로 돌아갈 수 있습니다.

## 변형

여러 외형에는 `Variant`를 씁니다. 컴포넌트 자체의 타입이며 0값이 기본 외형입니다. 불리언 필드나 공유 색 타입은 쓰지 않습니다.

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

## 크기

대부분의 컴포넌트는 크기 하나면 됩니다. 여러 개가 필요하면 `ui.Button`에 맞춘 기본, 작게, 크게의 `ui.Size`를 받고, `Size.Height()`로 높이를 압니다. 아바타 같은 모양은 포인트 단위의 `Size`를 받습니다.
