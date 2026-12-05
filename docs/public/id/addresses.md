---
title: Alamat aplikasi
description: Baca dan perbarui alamat aplikasi web lewat riwayat browser.
group: Konsep inti
order: 34
---

## Membaca dan mengatur alamat

`cx.AppURL()` membaca alamat aplikasi, seperti `/films/42`. Di web, itu adalah URL halaman, sehingga memuat ulang atau tautan yang dibagikan bisa membuka layar yang sama. Aplikasi yang menentukan layar mana yang ditampilkan sebuah alamat.

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // Show the error in the app's usual way.
            }
        }},
    }}
}
```

- `SetAppURL` mengganti entri browser saat ini; `HistoryPush` menambahkan entri.
- `cx.OnAppURLChange` mendengar kembali, maju, dan pengeditan alamat.
- Tombol kembali browser tetap menutup modal dan mengeluarkan halaman dari tumpukan.

Di platform lain, `AppURL` menyimpan tautan terakhir yang membuka aplikasi.

## Melayani deep link

Untuk path seperti `/films/42`, atur lokasi penerapan aplikasi, dan buat server menjawab rute aplikasi dengan `index.html`:

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
