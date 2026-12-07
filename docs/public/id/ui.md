---
title: Referensi komponen
description: Komponen yang paling sering dipakai, varian, state, dan aksesibilitasnya.
group: Komponen
order: 40
---

Ini adalah komponen `ui`: bergaya, bertema, dan aksesibel. Setiap halaman dimulai dengan contoh terpendek. [Galeri](https://nsgo.dev/gallery/) memperagakan setiap komponen di browser.

## Ukuran dan bentuk sentuh

Komponen punya satu ukuran dan bentuk di setiap perangkat. `ui.SetAdapt` di root memberi perangkat sentuh kontrol yang lebih besar dan sheet:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- `ui.AdaptNone`, bawaannya, mempertahankan bentuk desktop di mana pun; `ui.AdaptAuto` memakai bentuk sentuh di ponsel dan tablet, di browser juga; `ui.AdaptTouch` memakainya di setiap perangkat.
- Bentuk sentuh membuat tombol setinggi 40, 44, dan 48 poin, field setinggi tombol bawaan, dan baris formulir minimal 48 poin, serta membuka dialog, menu, dan pemilih sebagai sheet dari bawah.
- `SetAdapt` yang lebih dalam berlaku untuk subtree-nya sendiri.

## Aksi

- [Button](ui/button.md): tombol, tombol ikon, dan tautan.

## Teks dan input

- [Text](ui/text.md): paragraf, span, dan tautan.
- [Input](ui/input.md): kolom teks.
- [Checkbox](ui/checkbox.md), [Switch](ui/switch.md), [Select](ui/select.md), dan [Slider](ui/slider.md).

## Koleksi

- [List](ui/list.md): berapa pun baris, dengan seleksi.
- [Scroll](ui/scroll.md): scroll view dengan paging, snapping, zoom, dan penyegaran.

## Navigasi

- [Tabs](ui/tabs.md): daftar tab, kontrol tersegmentasi, dan bilah tab sistem.

## Lapisan atas

- [Dialog](ui/dialog.md): modal, sheet, dan peringatan.
- [Menu](ui/menu.md): menu dan menu konteks.

## Toast

`ui.Toaster` menampilkan pesan singkat yang hilang sendiri. `Limit` mengantrekannya, `ToastContent.Action` menambahkan tombol, dan `Toasts.Style` mengubah gaya semuanya.

## Lainnya di galeri

Tabel, grafik, editor kode, teks kaya, terminal, dock, palet perintah, serta pemilih warna, tanggal, dan emoji.

Beberapa komponen besar bisa disalin ke aplikasi Anda untuk diedit: chat, editor kode, grafik commit, tampilan diff, pemilih file, diagram alur, editor kaya, dan terminal. Lihat [Menyalin komponen](copying-components.md).
