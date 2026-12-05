---
title: Input
description: Kolom teks platform, dengan fokus dan keyboard.
group: Komponen
order: 43
---

`ui.Input` adalah kolom teks platform. Dengan `Value` dan `OnChange`, aplikasi yang menyimpan teksnya.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` berjalan saat Return. Atur nilainya ke `""` untuk mengosongkan kolom:

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

Dengan `DefaultValue` alih-alih `Value`, kolom menyimpan teksnya sendiri.

## Opsi

- `Multiline` membungkus dan membesar; `Masked` menyembunyikan karakter.
- `Readonly` memungkinkan memilih tetapi tidak mengedit; `Disabled` menonaktifkannya.
- `MaxLength` membatasi panjang.
- `KeyboardType`, `ReturnKeyType`, dan `AutoComplete` menyetel keyboard ponsel dan isi otomatis.
- `InputSource` mengganti tata letak keyboard selama fokus, seperti ke bahasa Inggris untuk kolom kode.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Gaya

`Style` hanya mengganti yang diaturnya: tinggi, font, warna. `ui.Field` adalah kolom tanpa bingkai sendiri, untuk teks yang tampak polos tetapi bisa diedit:

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Fokus dan event

`Ref` memfokuskan dan melepas fokus kolom. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste`, dan `OnSelectionChange` mengikuti apa yang dilakukan pengguna.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Jaga konten di atas keyboard ponsel dengan `core.EnvKeyboard` ([Formulir](../forms.md#fokus-dan-keyboard)).

## Validasi

Aplikasi yang memiliki aturannya ([Formulir](../forms.md#validasi)):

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

## Aksesibilitas

Beri kolom tanpa label terlihat sebuah `Label`: placeholder bukan label.
