---
title: Checkbox
description: "Kotak centang: tercentang, tidak tercentang, atau tak tentu."
group: Komponen
order: 44
---

`ui.Checkbox` adalah kotak dengan label. Aplikasi menyimpan apakah ia tercentang dan memperbaruinya di `OnChange`.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## State

- `Indeterminate` menampilkan state campuran, seperti "pilih semua" di atas seleksi sebagian.
- `Disabled` menghentikan tekanan dan fokus.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Shift untuk memilih rentang

`OnChangeEvent` menggantikan `OnChange` dan juga menerima tekanan, beserta tombol pengubahnya:

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Aksesibilitas

Dibaca sebagai kotak centang beserta state-nya, dinamai oleh `Text` atau `Label`. Space mengubahnya.

Butuh tampilan sendiri? Gunakan [`base.Checkbox`](../authoring/base.md#checkbox).
