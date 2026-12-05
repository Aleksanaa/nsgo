---
title: 입력
description: 플랫폼의 텍스트 필드와 포커스, 키보드.
group: 컴포넌트
order: 43
---

`ui.Input`은 플랫폼의 텍스트 필드입니다. `Value`와 `OnChange`를 쓰면 텍스트는 앱이 갖습니다.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit`은 Return에서 실행됩니다. 값을 `""`로 하면 필드가 비워집니다.

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

`Value` 대신 `DefaultValue`를 쓰면 필드가 직접 텍스트를 갖습니다.

## 옵션

- `Multiline`은 줄바꿈하며 늘어나고, `Masked`는 글자를 숨깁니다.
- `Readonly`는 선택은 되지만 편집은 안 되고, `Disabled`는 끕니다.
- `MaxLength`는 길이를 제한합니다.
- `KeyboardType`, `ReturnKeyType`, `AutoComplete`는 휴대폰 키보드와 자동 완성을 조정합니다.
- `InputSource`는 포커스 중에 키보드 레이아웃을 바꿉니다. 코드 필드를 영문으로 하는 등입니다.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## 스타일

`Style`은 설정한 것(높이, 글꼴, 색)만 바꿉니다. `ui.Field`는 테두리 없는 필드로, 평범한 글자처럼 보이지만 편집됩니다.

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## 포커스와 이벤트

`Ref`로 필드에 포커스를 주고 뺍니다. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste`, `OnSelectionChange`로 사용자의 동작을 추적합니다.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

`core.EnvKeyboard`로 내용을 휴대폰 키보드 위에 둡니다([폼](../forms.md#포커스와-키보드)).

## 검증

규칙은 앱이 정합니다([폼](../forms.md#검증)).

```go preview=input/validation
err := core.NewSignal(cx, "")
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{Value: email.Get, OnChange: email.Set, Label: "Email",
		OnSubmit: func(string) {
			if !strings.Contains(email.Get(), "@") {
				err.Set("Enter an email address.")
			} else {
				err.Set("")
			}
		}},
	ui.Textf(err.Get, 12, ui.Regular, colors.Danger),
}}
```

## 접근성

보이는 레이블이 없는 필드에는 `Label`을 주세요. 자리표시자는 레이블이 아닙니다.
