---
title: Penyiapan
description: Pasang apa yang dibutuhkan NSGo, buat aplikasi, dan jalankan di setiap target.
group: Mulai
order: 10
---

## Persyaratan

- [Go](https://go.dev/dl/) 1.27.4 atau lebih baru.
- Untuk membangun aplikasi iOS, tvOS, dan watchOS, dibutuhkan Mac dengan Xcode. Semua target lainnya dapat dibangun dari macOS dengan Go saja; emulator Android x86_64 juga membutuhkan Android NDK.
- Untuk menjalankan di iPhone, dibutuhkan Apple ID di Accounts Xcode dan iPhone tersebut harus dipercaya (*trusted*), dengan Developer Mode aktif.
- Untuk menjalankan di Android, dibutuhkan `adb` dari platform-tools Android SDK.
- Untuk menjalankan di Windows, cukup Go saja, yang juga membangun paket Windows dan web.
- Di Linux, dibutuhkan GTK 4.14 atau lebih baru, Pango, dan Cairo. Gambar jaringan menggunakan libsoup 3, web view menggunakan WebKitGTK 6.0, dan audio serta video menggunakan plug-in GStreamer. Pada sistem dengan pembatasan user namespace AppArmor, [WebKitGTK membutuhkan profil bubblewrap](debugging.md#web-view-linux).

## Membuat aplikasi

Buat sebuah modul, tambahkan NSGo beserta tool-nya, lalu biarkan tool tersebut membuatkan aplikasi:

```sh
mkdir hello && cd hello
go mod init example.com/hello
go get github.com/nsgo-dev/nsgo
go get -tool github.com/nsgo-dev/nsgo/cmd/nsgo
go tool nsgo init
```

`go get -tool` menambahkan `nsgo` ke modul satu kali saja, sehingga `go tool nsgo` dapat menjalankannya tanpa memasang apa pun. `init` menghasilkan:

| File | Isinya |
| --- | --- |
| `app.go` | Aplikasi penghitung: komponen `Root` dan `main`, yang memanggil `nsgo.Run(Root)` |
| `app_test.go` | Pengujian yang menekan tombol |
| `nsgo.yaml` | Nama, id, versi, dan target aplikasi |
| `.gitignore` | Mengabaikan `.nsgo/` dan `dist/`, yang ditulis `nsgo`; `.gitignore` yang sudah ada di direktori dipertahankan |

`nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx` menghasilkan aplikasi TSX dari [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) sebagai gantinya, dan `init` menambahkan plugin yang diaktifkannya ke `go.mod`. `nsgo init -template server-todolist` menghasilkan daftar tugas dalam Go dengan server sendiri, dari modul NSGo pada versi `init` itu sendiri (`main` untuk build pengembangan; `server-todolist@v0.6.0` menyebut versi lain, tag atau commit, yang kemudian dibutuhkan aplikasi sebagai ganti versi `init`), yang di-deploy terpisah dari aplikasi: API [gin](https://gin-gonic.com) di atas [GORM](https://gorm.io) dan Postgres di `server` dan `cmd/server`, tipe dan batas yang dipakai bersama kedua sisi di `api`, `Dockerfile` untuk server, `compose.yaml` yang menjalankannya bersama Postgres dan dijalankan `nsgo dev` di samping aplikasi ([layanan](debugging.md)), serta tes yang menjalankan aplikasi terhadap API sungguhan di atas SQLite dalam memori. `nsgo dev` tidak memerlukan semua itu: di bawahnya aplikasi menjalankan API yang sama di prosesnya sendiri di atas file SQLite (`devserver.go`), dan `SERVER_URL=http://localhost:8080 nsgo dev` memanggil server yang sedang berjalan sebagai gantinya. Di dalam modul milik Anda sendiri, `go get` menambahkan modul yang diimpor template tetapi belum dibutuhkan `go.mod`, seperti gin dan GORM, tanpa merapikan sisanya, yang dapat menaikkan versi modul yang dipakai bersama. Di sana `Dockerfile` tetap membangun server dari direktori aplikasi, yang tidak punya `go.mod` sendiri, jadi bangun image-nya dari root modul.

Dua argumen adalah template dan direktori: `nsgo init platformer2d hello` sama dengan `nsgo init -template platformer2d hello`. Nama template yang bukan bawaan maupun path modul, seperti `platformer2d`, adalah template bernama sama dari [NSGo Game](https://github.com/nsgo-dev/game), yaitu modul `github.com/nsgo-dev/game/template/<name>`, dengan `@version` opsional: `nsgo init platformer2d mygame`.

Tambahkan pustaka dengan `nsgo add <modul>` alih-alih `go get`: perintah ini menampilkan apa yang akan diterima `go.mod` dan `go.sum` sebelum menulisnya, dan tidak pernah memindahkan NSGo proyek keluar dari rilisnya ([Menambahkan pustaka](libraries.md#menambahkan-pustaka)).

### Templat dari modul Go

Berikan path modul templat beserta versi opsionalnya. Versi yang dikosongkan akan merujuk ke versi terbaru yang dapat ditemukan oleh proxy modul Go.

```sh
go tool nsgo init -template example.com/my-template@v1.2.0 -module example.com/hello hello
```

Publikasikan proyek awal di dalam direktori `template/` milik modul. Sertakan `nsgo.yaml` dan `main.go`. Tool akan merender keduanya, ditambah file apa pun yang berakhiran `.tmpl`, menggunakan `text/template` milik Go, lalu menghapus `.tmpl` dari nama file keluaran. File lainnya, termasuk aset biner, disalin apa adanya.

Templat menerima `.Name` (nama tampilan aplikasi), `.ID` (ID aplikasi yang dihasilkan), `.Slug` (nama huruf kecil yang dipisahkan tanda hubung), dan `.Module` (nilai dari `-module`, atau slug). Sertakan `go.mod.tmpl` untuk mendeklarasikan modul dan dependensi aplikasi yang dihasilkan, karena Go mengecualikan file `go.mod` bersarang dari pengunduhan modul. Tanpa file tersebut, `-module` akan menulis `go.mod` minimal yang sama seperti untuk templat bawaan.

## Menjalankannya

```sh
go tool nsgo dev
```

`dev` membangun aplikasi untuk mesin ini dan membukanya. Setiap kali Anda menyimpan perubahan, ia membangun ulang dan memulai ulang aplikasi. Kegagalan build ditampilkan di atas aplikasi, lengkap dengan tombol untuk menyalin pesan error dan membangun ulang.

Jalankan di tempat lain dengan `-target`:

```sh
go tool nsgo dev -target web                # in the browser
go tool nsgo dev -target ios_simulator      # in the iOS simulator
go tool nsgo dev -target tvos_simulator     # in the Apple TV simulator
go tool nsgo dev -target watchos_simulator  # in the Apple Watch simulator
go tool nsgo dev -target android            # on a connected device or emulator
```

`go tool nsgo doctor` mencantumkan setiap target beserta informasi apakah mesin ini dapat membangun dan menjalankannya, serta apa yang kurang untuk target yang belum bisa, seperti Xcode, `adb`, perangkat yang terhubung, atau GTK.

[Menjalankan dan men-debug](debugging.md) membahas perangkat, pelacakan pembaruan, monitor performa, dan bahasa lainnya.

## Dengan agen pemrograman

Skill NSGo mengajarkan agen pemrograman, seperti Claude Code, Codex, dan Cursor, cara menulis, menguji, dan mendistribusikan aplikasi NSGo. Tambahkan ke direktori aplikasi, atau gunakan `-g` untuk setiap proyek:

```sh
bunx skills add nsgo-dev/nsgo
```

Agen yang membaca dokumentasi sendiri dapat memulai dari <https://nsgo.dev/llms.txt>, yang mencantumkan setiap halaman dalam format Markdown di `https://nsgo.dev/docs/<page>.md`; <https://nsgo.dev/llms-full.txt> berisi semuanya. Agen juga dapat menggunakan aplikasi yang sedang berjalan ([Menjalankan dan men-debug](debugging.md#agen)).

## Selanjutnya

- [Contoh: Aplikasi todo](tutorials/todo.md): state, daftar, dan pengujian, dalam sekitar sepuluh menit.
- [Contoh: Aplikasi catatan](tutorials/notes.md): tumpukan navigasi dan catatan yang disimpan di perangkat.
- [Contoh: Repositori GitHub populer](tutorials/repos.md): memuat dari jaringan beserta penanganan error dan coba ulang.
