---
title: List
description: Berapa pun baris, hanya dibangun saat terlihat, dengan seleksi.
group: Komponen
order: 48
---

`ui.List` menampilkan baris di scroll view native dan hanya membangun yang dekat layar.

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		item := items[row.Index()]
		return ui.Text(item.Title, 13, ui.Regular, colors.Text)
	},
}
```

## Baris

`Count` memberi jumlahnya, `Row` membangun satu baris, dan `Key` memberi setiap baris identitas. Gunakan ID, bukan indeks, bila baris bisa berpindah:

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

Baris boleh berbeda tinggi; `EstimatedSize` adalah perkiraan untuk baris yang belum dibangun.

`Header`, `Footer`, dan `Empty` menambahkan konten di sekitar baris; `Gap` dan `Columns` menatanya.

## Seleksi

`ui.NewSelection(cx, multiple)` membuat seleksi. Tombol panah memindahkannya, Shift memperluasnya, dan Return atau klik ganda memanggil `OnActivate`.

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
ui.List{
	Count: count, Key: func(i int) any { return items[i].ID },
	Selection: selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   func(i int) string { return items[i].Title },
	Row: func(cx *core.Scope, row core.ListRow) core.Node { return rowContent(cx, items[row.Index()]) },
}
```

- `OnSelectionChange` berjalan saat pengguna mengubah seleksi, bukan saat aplikasi mengubahnya.
- `TapSelects` membuat ketukan memilih alih-alih membuka, di ponsel.
- `RowLabel` menamai baris untuk pembaca layar dan pencarian saat mengetik.

## Memuat dan menggulir

`OnLoadMore` berjalan di dekat akhir. `Ref` menggulir dengan `ScrollToIndex` dan `ScrollToEnd`. Selengkapnya di [Daftar dan gulir](../lists.md).
