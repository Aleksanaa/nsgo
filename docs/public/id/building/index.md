---
title: Build
description: Build paket rilis aplikasi untuk setiap target dan temukan apa yang dibagikan.
group: Build dan rilis
order: 30
---

```sh
go tool nsgo build
```

`build` menulis paket rilis yang telah di-strip untuk setiap target yang tercantum di `nsgo.yaml`, ke dalam `dist/<name>-<version>-<target>`: berupa `.app`, `.ipa`, `.apk`, direktori Windows dan Linux, atau situs web. `-target` menggantikan daftar tersebut, dan `all` berarti semua target yang hanya memerlukan Go dan Xcode; tambahkan `android_x64` apabila Android NDK terpasang, dan `miniprogram`, atau `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay`, maupun `miniprogram_douyin` saja untuk [program mini](../extensions.md), `minigame`, atau `minigame_wechat` maupun `minigame_douyin` saja untuk [game mini](../extensions.md), serta `harmonyos` untuk [HarmonyOS](../extensions.md), semuanya eksperimental. `-run` menjalankan paket yang dibangun untuk mesin ini, atau memasangnya di iPhone, simulator, atau perangkat Android yang dipilih `-device`.

Semua hasil yang siap didistribusikan berakhir di `dist/releases`, satu-satunya direktori yang perlu Anda periksa:

| Di `dist/releases` | Keterangan |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Penginstal](installers.md) untuk macOS, Windows, dan Linux |
| `*.AppImage.zsync` | Kontrol pembaruan delta untuk AppImageUpdate dan peluncur yang kompatibel |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | Paket iOS, tvOS, dan Android, untuk toko aplikasi atau perangkat |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` dan `flatpak/` | [Paket toko aplikasi](stores.md) dari build `store` |
| `install.sh`, `install.ps1` | Skrip yang memasang aplikasi dari [rilis GitHub](publishing.md#publikasikan-di-github) |
| `appcast-<target>.xml` | Umpan yang dibaca aplikasi untuk [memperbarui diri](publishing.md#pembaruan) |
| `homebrew/<name>.rb`, `winget/` | [Homebrew cask dan manifes winget](publishing.md#saluran) untuk rilis langsung |
| `*-web.zip` | Situs web, siap diekstrak dan disajikan apa adanya |
| `miniprogram/<platform>/` | Proyek masing-masing program mini, untuk diunggah dari alat pengembangnya |

Setiap file dinamai `<name>-<version>-<system>-<arch>`, seperti `hello-1.2.0-windows-x64-setup.exe`, sehingga pengguna mudah menemukan versi untuk sistem mereka di halaman rilis, dan memiliki `.sha256` di sebelahnya. Build versi lain akan mengosongkan direktori tersebut terlebih dahulu; build untuk versi yang sama, termasuk di mesin lain, akan ditambahkan ke dalamnya. Paket simulator dan watchOS tetap berada di direktori `dist/<name>-<version>-<target>` masing-masing.

Situs web menyertakan `.wasm.br` dan `.wasm.gz` apabila ukurannya lebih kecil daripada modul aslinya. Aktifkan file terkompresi awal (*precompressed files*) di host yang mendukungnya. Sajikan pada URL `.wasm` asli dengan `Content-Type: application/wasm`, `Content-Encoding` yang sesuai, dan `Vary: Accept-Encoding`. Modul aslinya dapat berjalan di host statis mana pun. [Publikasi di web](../web.md) membahas tajuk semantik, tautan peramban, metadata per halaman, dan pemuatan CDN.

## Terminal

Jalankan aplikasi di terminal interaktif dengan `go tool nsgo dev -target tui`. `go tool nsgo test -target tui` menjalankan pengujiannya di sana melalui `nsgotest.Main`, satu aplikasi per proses pengujian. Terminal mengendalikan ukurannya: satu sel mewakili 8 × 16 poin tata letak. Pilih gaya aplikasi Anda secara eksplisit; komponen mempertahankan bentuk dan ukurannya yang biasa. `examples/tui` mendemonstrasikan kolom input, tombol, pintasan, dan pengubahan ukuran.

Bangun berkas eksekusi konsol dengan `go tool nsgo build -target tui_macos_arm64`, atau `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64`, maupun `tui_linux_x64` yang sesuai. Grup build/check `tui` mencakup keenamnya, dan `all` juga menyertakannya. Setiap direktori paket berisi berkas eksekusi dan sumber daya; tidak ada penginstal GUI. Keenamnya dibangun dengan Go saja, kecuali build terminal macOS yang menautkan paket yang mendeklarasikan pustaka macOS: di Mac pustaka itu ditandatangani secara ad hoc; di sistem lain pustaka dikirim apa adanya dan pustaka arm64 harus sudah ditandatangani.

Backend mendukung teks sel, latar belakang, batas padat (*solid borders*), pemotongan (*clipping*), pengguliran, fokus, dan penyuntingan teks. Backend ini menggunakan font dan warna milik terminal; Control menjadi `mod`, termasuk di Mac. Ctrl+C menyalin di dalam editor dan keluar apabila tidak ada ikatan (*binding*) atau editor yang menanganinya. Tempel berurung (*bracketed paste*) menyisipkan teks tanpa menjalankan pintasan, dan papan klip bersifat lokal per proses. Kanvas, gambar, media, komponen yang dihosting secara native, menu/peringatan sistem, animasi, zoom, pembentukan dua arah (*bidirectional shaping*), elipsis awal/tengah, dan jembatan papan klip sistem belum diimplementasikan. `base/terminal` tetap menjadi kontrol terminal yang disematkan dalam aplikasi GUI.

Selama `nsgo dev` menguasai terminal, diagnostik alat dan aplikasi masuk ke `.nsgo/tui.log`. Saat keluar, layar, kursor, dan mode terminal dipulihkan sebelum kembali ke shell. Tangkapan layar pengujian terminal merasterisasi sel menggunakan font portabel tetap alih-alih menangkap emulator; gunakan asersi teks untuk glif Unicode yang tidak ada di font tersebut.

## Pemberitahuan lisensi

`nsgo build` menempatkan `THIRD_PARTY_NOTICES.txt` di dalam sumber daya paket mandiri. File ini memuat teks lisensi dari modul Go yang digunakan oleh target tersebut, runtime Go, serta runtime Java atau JavaScript yang dibundel NSGo. Build web menamai file tersebut berdasarkan kontennya, sama seperti sumber daya lainnya. Gunakan `core.ThirdPartyNotices()` untuk menampilkan teks yang sama di layar kredit dalam aplikasi. Fungsi ini mengembalikan string kosong saat pengembangan, pengujian, dan build pustaka tersemat. [Deklarasi pustaka native](../native-libraries.md) menambahkan teks lisensi aslinya ke pemberitahuan yang sama.

Secara default, lisensi pihak ketiga yang tidak dikenal atau hilang menggagalkan build, dan lisensi copyleft yang terdeteksi memunculkan peringatan. Modul yang tercantum dalam workspace Go aplikasi (`go.work`) diperlakukan sebagai kode pihak pertama bersama modul aplikasi itu sendiri: file lisensi apa pun di dalamnya disertakan, dan tidak memicu pemeriksaan pihak ketiga. Atur masing-masing aturan ke `error` atau `warn`. Daftar `allow` mengecualikan jalur modul persis dari kedua aturan dan tetap menyimpan teks lisensi yang ditemukan saat build.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Menyematkan di aplikasi lain

`-embed` memaketkan aplikasi untuk aplikasi iOS atau Android milik Anda sendiri: berupa XCFramework, dari framework dinamis dengan `-dynamic`, atau AAR yang `NSGoView` atau `NsgoView`-nya menampilkan aplikasi tersebut. Program desktop Go menampilkan aplikasi dengan `nsgo.NewView`, dan halaman web dengan `nsgo.js` milik situs, yang host-nya adalah milik halaman tersebut atau yang disebutkan `web.host` di `nsgo.yaml`. `examples/embed-*` di repositori memperlihatkan masing-masing; [Menyematkan](../embedding.md) membahas sisi host-nya.
