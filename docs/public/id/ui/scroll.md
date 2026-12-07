---
title: Scroll
description: Scroll view platform, dengan paging, snapping, zoom, dan penyegaran.
group: Komponen
order: 49
---

`core.Scroll` adalah scroll view milik platform. Ia mengisi wadahnya dan isinya digulir.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

Taruh padding di konten, agar bilah gulir tetap di tepi.

## Perilaku

`Behavior` mengatur paging, snapping, pantulan, dan kapan keyboard disembunyikan:

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal` menggulir mendatar.
- `MinZoomScale` dan `MaxZoomScale` memungkinkan zoom cubit.
- `HideIndicator` menyembunyikan bilah gulir; `Bar` menggambar milik Anda sendiri.

## Tarik untuk menyegarkan

Atur `OnRefresh`, dan `Refreshing` selama pekerjaan berjalan:

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## Menggulir dari kode

`Ref` menggulir dengan `ScrollTo` dan `ScrollToEnd`. `ScrollBy` menggeser offset sebesar selisih dan membiarkan seretan atau luncuran tetap berjalan, untuk menutup selisih baris di atas yang terukur lebih tinggi dari perkiraannya. View di dalamnya menggulir dirinya ke tampilan dengan `Reveal`:

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` melaporkan offset; `OffsetValues` mengikutinya setiap frame, untuk header yang menciut saat digulir.

`AnchorContent` menjaga posisi pembaca saat konten ditambahkan di atas, seperti saat pesan chat lama dimuat.

## Tepi

Setiap platform mempertahankan efek tepinya sendiri: karet di macOS dan iOS, regangan di Android, berhenti di Windows dan Linux.
