---
title: Tabs
description: Daftar tab, kontrol tersegmentasi, dan bilah tab.
group: Komponen
order: 50
---

`ui.Tabs` memilih satu dari beberapa nilai, sebagai kontrol tersegmentasi atau daftar tab. Aplikasi menampilkan konten untuk nilai yang dipilih.

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "settings", Label: "Settings"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "Sections",
}
```

## Varian dan ukuran

- `Variant`: `TabsSegmented` (bawaan) atau `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall`, atau `SizeLarge`.
- `Equal` membuat tab sama lebar.
- Sebuah opsi bisa punya `Icon`, `Disabled`, atau `Content` sendiri.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Bilah tab

`ui.TabShell` menjaga bagian tingkat atas aplikasi di samping bilah tab, di bawah atau di sisi. Dengan ikon sistem, ia memakai bilah sistem di iOS dan Android, dan menggambar sendiri di tempat lain. Berpindah bagian mempertahankan state masing-masing.

`mobile.TabBar` hanyalah bilah tab sistem di iOS dan Android; di tempat lain ia tidak memakan ruang.

Lihat [Navigasi](../navigation.md#tab).

## Keyboard

Daftar tab adalah satu perhentian Tab; tombol panah berpindah antar-tab.

Butuh tampilan sendiri? Gunakan [`base.Tabs`](../authoring/base.md#tabs).
