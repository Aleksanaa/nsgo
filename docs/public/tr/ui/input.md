---
title: Input
description: Odak ve klavye ile platformun metin alanı.
group: Bileşenler
order: 43
---

`ui.Input` platformun metin alanıdır. `Value` ve `OnChange` ile metnini uygulama tutar.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` Return'de çalışır. Alanı temizlemek için değeri `""` yapın:

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

`Value` yerine `DefaultValue` ile alan kendi metnini tutar.

## Seçenekler

- `Multiline` sarar ve büyür; `Masked` karakterleri gizler.
- `Readonly` seçmeye izin verir ama düzenlemeye izin vermez; `Disabled` onu kapatır.
- `MaxLength` uzunluğu sınırlar.
- `KeyboardType`, `ReturnKeyType` ve `AutoComplete` telefon klavyesini ve otomatik doldurmayı ayarlar.
- `InputSource`, odaktayken klavye düzenini değiştirir; örneğin bir kod alanı için İngilizceye.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Stil

`Style` yalnızca ayarladığını değiştirir: yükseklik, yazı tipi, renkler. `ui.Field`, kendi çerçevesi olmayan bir alandır; düz görünen ama düzenlenen metin içindir:

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Odak ve olaylar

`Ref` alana odaklanır ve odağı kaldırır. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste` ve `OnSelectionChange` kullanıcının yaptıklarını izler.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

İçeriği `core.EnvKeyboard` ile telefon klavyesinin üstünde tutun ([Formlar](../forms.md#odak-ve-klavye)).

## Doğrulama

Kurallar uygulamaya aittir ([Formlar](../forms.md#doğrulama)):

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

## Erişilebilirlik

Görünür etiketi olmayan bir alana bir `Label` verin: yer tutucu bir etiket değildir.
