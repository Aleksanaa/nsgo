---
title: Dibandingkan framework lain
description: Posisi NSGo di samping NSH, MyGo, dan framework antarmuka lain, serta apa yang dilepasnya.
order: 2
---

NSGo membuat tiga pilihan: aplikasi ditulis dalam Go, setiap platform menggambarnya dengan view sendiri, dan satu basis kode mencakup ponsel, desktop, dan web.

## Sekilas

| Framework | Bahasa | Menggambar dengan | Target |
| --- | --- | --- | --- |
| NSGo | Go; TSX dengan NSGo TSX | View setiap platform | iOS, App Clip, tvOS, watchOS, Android, macOS, Windows, Linux, web; HarmonyOS, mini program, dan mini game secara eksperimental |
| [NSH](https://nsh.dev) | Rust, TSX | View setiap platform | iOS, Android, macOS, Windows, Linux, web, aplikasi GPUI, terminal; HarmonyOS dan mini program WeChat lewat platform komunitas |
| [MyGo](https://github.com/egoist/mygo) | Go, halaman web | Renderer GPU sendiri, atau webview sistem | macOS, Windows, Linux, web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Renderer sendiri | Desktop, ponsel, web |
| [Wails](https://wails.io) | Go, halaman web | Webview sistem | Desktop |
| [Flutter](https://flutter.dev) | Dart | Renderer sendiri | Ponsel, desktop, web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Renderer sendiri; Compose di Android | Ponsel, desktop, web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | View setiap platform | iOS, Android; lainnya lewat platform komunitas |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | Kontrol setiap platform | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Renderer sendiri | Desktop, ponsel, web |
| [Qt](https://www.qt.io) | C++, QML | Renderer sendiri | Desktop, ponsel, perangkat embedded |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Halaman web; Rust untuk Tauri | Chromium bawaan; webview sistem untuk Tauri | Desktop; ponsel untuk Tauri |

## Kelebihan

- **View native.** Teks, input, seleksi, gulir, aksesibilitas, dan menu adalah milik platform.
- **Kecil dan cepat.** Dalam [benchmark](https://nsgo.dev/benchmarks/), aplikasi penghitung berukuran sekitar 8 MB di desktop dan paling cepat dimulai.
- **Hanya Go.** Tanpa C, tanpa cgo, dan tanpa mesin JavaScript.
- **Semua platform dari satu Mac.** Go dan Xcode mem-build setiap target, tanpa Android SDK atau toolchain Windows.
- **Satu perintah untuk setiap file rilis**: installer bertanda tangan, paket toko, dan [pembaruan](building/publishing.md#pembaruan) ([build](building/index.md)).
- **Bisa disematkan** di aplikasi iOS, Android, desktop, dan web yang sudah ada ([penyematan](embedding.md)).
- **Siklus cepat.** Menyimpan akan mem-build ulang dan memulai ulang aplikasi ([menjalankan dan debugging](debugging.md)).
- **Satu set tes** yang bertindak seperti pengguna, tanpa jendela atau di setiap platform ([pengujian](testing.md)).
- **Bawaan**: [lokalisasi](localization.md), [shader dalam Go](canvas.md#shader), dan TSX lewat [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Kekurangan

- **Masih muda.** API belum stabil; lihat [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
- **Ekosistem kecil** untuk komponen, contoh, dan jawaban.
- **Platform sedikit berbeda**, seperti halnya view native, jadi periksa aplikasi Anda di setiap platform.
- **TSX diinterpretasikan**, lebih lambat daripada mesin React Native atau Electron.

## NSH

NSGo membawa desain NSH ke Go ([status](index.md#status)).

- **Pilih NSGo** untuk Go alih-alih Rust atau TSX, mem-build semuanya dari Mac, atau untuk tambahan NSGo: shader Go, ikon, terminal, jendela, ikon tray, dan `ui` bergaya.
- **Pilih NSH** untuk proyek yang lebih matang, backend GPUI-nya, atau Android 32-bit.

## MyGo

Keduanya adalah Go tanpa cgo. MyGo menggambar antarmukanya sendiri di GPU setiap frame; NSGo memperbarui view native.

- **Pilih MyGo** untuk aplikasi desktop yang tampil sama di mana pun, atau jendela halaman web yang memanggil Go.
- **Pilih NSGo** jika juga butuh ponsel, serta teks, input, dan aksesibilitas native.

## Lainnya

- **Fyne dan Gio** (Go) menggambar semuanya sendiri dan tidak terlihat native.
- **Wails** (Go) menampilkan halaman web di webview sistem, hanya di desktop.
- **Flutter dan Compose Multiplatform** menggambar setiap piksel: matang dan sama di mana pun, tetapi tidak native.
- **React Native** juga mengendalikan view native, dengan ekosistem terbesar, berfokus pada ponsel dan JavaScript.
- **.NET MAUI** membungkus kontrol native dalam C#, tanpa Linux dan web. **Avalonia** menggambar sendiri.
- **Qt** matang dan menjangkau perangkat embedded, dalam C++ atau QML.
- **Electron dan Tauri** menampilkan halaman web, dengan biaya memori dan nuansa web.

## Cara memilih

Pilih NSGo untuk aplikasi native di ponsel, desktop, dan web dari satu basis kode Go, jika proyek yang masih muda tidak masalah. Untuk rilis cepat di atas API yang stabil, pilih framework yang matang: Flutter atau React Native untuk ponsel, Wails atau Tauri untuk desktop.
