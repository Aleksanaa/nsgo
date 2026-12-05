---
title: 폼
description: 텍스트 필드, 포커스, 키보드, 선택지, 검증.
group: 핵심 개념
order: 28
---

## 텍스트 필드

`ui.Input`은 플랫폼의 텍스트 필드입니다. `Value`와 `OnChange`를 쓰면 텍스트는 앱이 가집니다.

```go
name, email := core.NewSignal(cx, ""), &core.Ref{}

ui.Input{
	Value:         name.Get,
	OnChange:      name.Set,
	Placeholder:   "Your name",
	ReturnKeyType: core.ReturnKeyNext,
	OnSubmit:      func(string) { email.Focus() },
}
```

- `Masked`는 글자를 숨기고, `Multiline`은 줄바꿈하며 늘어납니다.
- `Readonly`는 선택은 되지만 편집은 안 되고, `Disabled`는 끕니다.
- `KeyboardType`은 휴대폰 키보드를 고릅니다(`core.KeyboardEmail` 등).
- `AutoComplete`는 자동 완성할 내용을 시스템에 알립니다.
- `MaxLength`는 길이를 제한합니다.
- `OnKeyPress`와 `OnPaste`는 키와 붙여넣기를 받습니다.
- `Suggest`와 `ui.SuggestList`로 `@` 등의 뒤에 제안을 띄웁니다.

## 포커스와 키보드

`Ref.Focus()`는 필드에 포커스를 주고, `cx.DismissKeyboard()`는 휴대폰 키보드를 닫습니다. `OnFocus`와 `OnBlur`로 포커스를 추적합니다.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

`core.EnvKeyboard`로 내용을 휴대폰 키보드 위에 두고, 키보드 애니메이션에 맞춰 움직입니다.

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

스크롤 뷰는 드래그할 때 키보드를 닫을 수 있습니다.

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## 선택지

- `ui.Switch`: 바로 적용되는 설정.
- `ui.Checkbox`: 켜짐, 꺼짐, 혼합.
- `ui.RadioGroup`과 `ui.Radio`: 몇 개 중 하나.
- `ui.Select`: 많은 것 중 하나, 드롭다운이나 시트로.
- `ui.NumberInput`: `Min`, `Max`, `Step`, `Precision`이 있는 숫자.
- `ui.DatePicker`, `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput`, `ui.OtpInput`.

```go
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}

size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options:  []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:    size.Get,
	OnChange: size.Set,
	Label:    "Size",
}
```

```go
gravity := core.NewSignal(cx, 9.81)
ui.NumberInput{Value: gravity.Get, OnChange: gravity.Set, Min: 0, Max: 100, Step: 0.1, Precision: 0.01, Label: "Gravity"}
```

## 그룹 행

`ui.FormSection`은 행을 카드에 올리고, 위에 제목, 아래에 바닥글, 행 사이에 구분선을 둡니다. `ui.FormRow`는 한 행으로, 제목, 세부 정보, 아이콘, 컨트롤을 가집니다.

- `CardStyle`로 카드를 바꾸고, `DividerInset`으로 구분선을 조정합니다.
- `LeadingWidth`, `TileSize`, `MinHeight`로 행 크기를 정합니다.
- 단일 선택은 섹션을 `base.RadioGroup`으로 감싸고 행에 `Role: core.RoleRadio`를 줍니다.

## 검증

규칙은 앱이 정합니다. 오류를 시그널에 두고, `OnSubmit`이나 `OnBlur`에서 설정하고, `core.Show`로 보여 줍니다.

```go
address := core.NewSignal(cx, "")
err := core.NewSignal(cx, "")
colors := ui.ColorsOf(cx)
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{
		Value:    address.Get,
		OnChange: func(v string) { address.Set(v); err.Set("") },
		Label:    "Email",
		OnSubmit: func(string) {
			if !strings.Contains(address.Get(), "@") {
				err.Set("Enter an email address.")
			}
		},
	},
	core.Show{
		When: func() bool { return err.Get() != "" },
		Then: func(*core.Scope) core.Node { return ui.Textf(err.Get, 12, ui.Regular, colors.Danger) },
	},
}}
```

`cx.AnimateLayout`으로 메시지를 애니메이션과 함께 띄웁니다.
