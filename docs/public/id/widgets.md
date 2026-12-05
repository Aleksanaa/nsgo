---
title: Widget
description: Tampilkan view aplikasi di Layar Utama, Layar Kunci, desktop Mac, dan launcher Android.
group: Fitur platform
order: 74
---

Widget memberi sekilas tampilan aplikasi, baik sedang berjalan atau tidak, di iPhone, iPad, Mac, dan Android.

## Satu jenis widget

Deklarasikan setiap jenis di `nsgo.yaml`:

```yaml
widgets:
  - kind: counter
    name: Counter                 # shown in the system's gallery of widgets
    description: Shows the count.
    families: [small, medium, circular]  # also large, extra_large, rectangular and inline
# apple: { app_group: group.dev.example.hello }  # the shared App Group, group.<id> by default
```

`build` mengompilasi ekstensi widget Apple dengan compiler Swift dari Xcode; Android menggambar konten yang sama sebagai App Widget. `name` dan `description` bisa berupa kunci katalog, untuk diterjemahkan.

Build Mac App Store butuh `apple.app_group` dan profil `sign.macos_profile` dan `sign.widgets_profile` ([toko](building/stores.md)).

## Linimasa

`widget.Update` mengatur apa yang ditampilkan suatu jenis, sebagai entri yang dipertukarkan sistem pada tanggalnya, tanpa aplikasi:

```go
err := widget.Update("counter", widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Count", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Text{Content: strconv.Itoa(n), Style: widget.Style{FontSize: 44, FontWeight: core.FontWeightBold}},
	}},
})
```

- `Date` bernilai nol berarti sekarang.
- `Entry.Families` memberi satu family view-nya sendiri; `Entry.URL` membuka aplikasi saat diketuk.
- Di latar belakang, iOS mengizinkan beberapa lusin pembaruan per hari.
- `widget.Available` memberi tahu apakah widget berfungsi; ia bisa dijalankan sebelum `nsgo.Run`.

## View

View widget ditata seperti SwiftUI: `Text`, `Symbol`, `Image`, `Column`, `Row`, `Stack`, `Spacer`, `Divider`, `Rectangle`, `Progress`, `Gauge`, dan `Date`, yang format `Timer` dan `Relative`-nya menghitung sendiri:

```go
widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Next hour in", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Date{Time: hour, Format: widget.Timer, Style: widget.Style{TextStyle: widget.Title2, FontVariant: core.FontTabularNums}},
		widget.Progress{Value: 0.4, Style: widget.Style{Color: widget.Accent}},
	}},
}
```

`widget.Primary`, `Secondary`, dan `Accent` mengikuti mode tampilan.

## Tombol

`widget.Button` menjalankan `widget.OnAction` tanpa membuka aplikasi, di iOS 17 dan macOS 14 atau lebih baru. Daftarkan handler di `main`, sebelum `nsgo.Run`, dan panggil `widget.Update` sebelum handler kembali:

```go
widget.Button{Action: "refresh", Children: []widget.View{
    widget.Text{Content: "Refresh"},
}}
```

## Android

Launcher memilih family dari ukuran widget. Tautan membuka aplikasi lewat skema di `url_schemes`. Entri mendatang bisa tiba terlambat di latar belakang. Gunakan `Image` untuk ilustrasi, karena hanya simbol umum yang digambar. Host yang disematkan tidak mendapat widget.
