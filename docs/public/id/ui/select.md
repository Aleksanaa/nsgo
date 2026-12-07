---
title: Select
description: Satu nilai dari daftar, dalam dropdown atau sheet.
group: Komponen
order: 46
---

`ui.Select` memilih satu nilai dari daftar, dibuka sebagai sheet di jendela kecil dengan [`ui.SetAdapt`](../ui.md).

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Opsi dan pencarian

- Setiap `ui.Option` punya `Value` dan `Label`, serta opsional `Group`, `Icon`, atau `Disabled`.
- `OptionsFunc` mengikuti sinyal.
- `Searchable` memfilter saat mengetik; `OnClear` menambahkan tombol hapus.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## Ukuran

Select selebar 200 poin kecuali `Style` menyatakan lain. Tinggi dan font-nya mengikuti `Style`, sehingga bisa sejajar dengan tombol kecil:

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## Keyboard

Return, Space, dan tombol panah membukanya; mengetik melompat ke opsi. Escape menutupnya tanpa perubahan.

Butuh pemicu atau tampilan sendiri? Gunakan [`base.Select`](../authoring/base.md#select).
