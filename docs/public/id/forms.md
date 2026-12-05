---
title: Formulir
description: Kolom teks, fokus, keyboard, pilihan, dan validasi.
group: Konsep inti
order: 28
---

## Kolom teks

`ui.Input` adalah kolom teks platform. Dengan `Value` dan `OnChange`, aplikasi yang menyimpan teksnya:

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

- `Masked` menyembunyikan karakter; `Multiline` membungkus dan membesar.
- `Readonly` memungkinkan memilih tetapi tidak mengedit; `Disabled` menonaktifkannya.
- `KeyboardType` memilih keyboard ponsel, seperti `core.KeyboardEmail`.
- `AutoComplete` memberi tahu sistem apa yang diisi otomatis.
- `MaxLength` membatasi panjang.
- `OnKeyPress` dan `OnPaste` mendengar tombol dan tempel.
- `Suggest` dengan `ui.SuggestList` menawarkan pelengkapan setelah `@` atau pemicu lain.

## Fokus dan keyboard

`Ref.Focus()` memfokuskan kolom; `cx.DismissKeyboard()` menutup keyboard ponsel. `OnFocus` dan `OnBlur` mengikuti fokus.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Jaga konten di atas keyboard ponsel dengan `core.EnvKeyboard`; ia bergerak mengikuti animasi keyboard:

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

Scroll view bisa menyembunyikan keyboard saat diseret:

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Pilihan

- `ui.Switch`: pengaturan yang langsung berlaku.
- `ui.Checkbox`: tercentang, tidak tercentang, atau campuran.
- `ui.RadioGroup` dan `ui.Radio`: satu dari beberapa.
- `ui.Select`: satu dari banyak, dalam dropdown atau sheet.
- `ui.NumberInput`: angka dengan `Min`, `Max`, `Step`, dan `Precision`.
- `ui.DatePicker`, `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput`, dan `ui.OtpInput`.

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

## Baris berkelompok

`ui.FormSection` menaruh baris di sebuah kartu, dengan judul di atas, footer di bawah, dan pemisah di antara baris. `ui.FormRow` adalah satu baris: judul, detail, ikon, atau kontrol.

- `CardStyle` mengubah kartu; `DividerInset` menyesuaikan pemisah.
- `LeadingWidth`, `TileSize`, dan `MinHeight` mengatur ukuran baris.
- Untuk pilihan tunggal, bungkus bagian dalam `base.RadioGroup` dan beri baris `Role: core.RoleRadio`.

## Validasi

Aplikasi yang memiliki aturannya: simpan galat dalam sinyal, atur di `OnSubmit` atau `OnBlur`, dan tampilkan dengan `core.Show`:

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

`cx.AnimateLayout` menganimasikan munculnya pesan.
