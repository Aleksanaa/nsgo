---
title: Pengantar
description: Apa itu NSGo, berjalan di mana, dan dari mana memulai.
order: 1
---

NSGo adalah framework antarmuka native lintas platform yang ditulis dalam Go. Anda menulis aplikasi sekali, dalam Go, dan setiap platform menggambarnya dengan view miliknya sendiri.

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

Aplikasi adalah paket main Go. Komponen mengembalikan elemen, seperti view, teks, dan kontrol dari `ui`. State tinggal di sinyal, dan hanya bagian yang membaca sinyal yang diperbarui saat sinyal berubah. Aplikasi yang sama juga bisa ditulis dalam TSX dengan kelas Tailwind, lewat [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Berjalan di mana

| Platform | Menggambar dengan |
| --- | --- |
| iOS dan App Clip | UIKit dan Core Text |
| tvOS | UIKit, dikendalikan fokus remote |
| watchOS | SwiftUI dan Core Graphics |
| Android | View Android |
| macOS | AppKit dan Core Text |
| Windows | Direct2D dan DirectWrite |
| Linux | GTK 4, Pango, dan Cairo |
| Web | Elemen DOM, dari WebAssembly |
| HarmonyOS, eksperimental | ArkUI |
| [Mini program](building/mini-programs.md), eksperimental | View WeChat, QQ, Alipay, dan Douyin |
| [Mini game](building/mini-games.md), eksperimental | Kanvas tempat Go melukis view-nya |

Setiap target di-build di Mac dengan Go; target Apple juga butuh Xcode. Alat `nsgo` membuat, menjalankan, menguji, dan mengemas aplikasi. Pada mini program, `nsgo build` secara otomatis memecah modul WebAssembly besar ke beberapa subpaket agar tetap dalam batas paket utama 2 MB.

Untuk game 2D dan 3D, [NSGo Game](https://nsgo.dev/game/) membangun game multi-platform dalam Go untuk macOS, iOS, Windows, Linux, Android, web, serta [mini game](building/mini-games.md) WeChat dan Douyin.

Mesin Go memiliki aplikasi: state, gaya, tata letak, dan teksnya. Setiap pembaruan menghasilkan satu kumpulan perubahan, yang diterapkan backend tipis ke view platform.

## Status

Rencana berikutnya tercantum di [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md). NSGo membawa desain [Native Shell](https://github.com/longbridge/nsh) ke Go.

## Dari mana memulai

Baca dengan urutan ini; setiap langkah hanya butuh langkah sebelumnya.

1. **[Persiapan](getting-started.md)**: pasang `nsgo`, buat aplikasi, dan jalankan.
2. **[Aplikasi daftar tugas](tutorials/todo.md)**: state, daftar, dan tes, sekitar sepuluh menit. Lalu [aplikasi catatan](tutorials/notes.md) dan [daftar yang dimuat dari jaringan](tutorials/repos.md).
3. **Konsep inti**: dahulukan [komponen dan state](components.md), [tata letak](layout.md), dan [gaya](styles.md), sisanya sesuai kebutuhan.
4. **[Komponen](ui.md)**: kontrol `ui`, dengan demo langsung. `base` berisi kontrol yang sama tanpa tampilan, untuk penulis komponen.
5. **[Menjalankan dan debugging](debugging.md)** serta **[pengujian](testing.md)**.
6. **Fitur platform**, seperti [file](files.md), [jaringan](networking.md), dan [notifikasi](notifications.md), saat aplikasi Anda membutuhkannya.
7. **[Build dan rilis](building/index.md)**: paket, penandatanganan, toko, dan web.

Menulis komponen untuk aplikasi orang lain ada di [Menulis komponen](authoring/index.md), dan mengerjakan NSGo sendiri ada di [Berkontribusi](contributing.md). [Demo langsung](https://nsgo.dev/gallery/) menampilkan setiap komponen di browser.

Dalam contoh kode, `cx` adalah `*core.Scope` yang diterima komponen, dan sebuah blok adalah potongan komponen kecuali halaman menyatakan lain.
