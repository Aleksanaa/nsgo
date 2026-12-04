---
title: Penginstal
description: Image disk, penginstal Windows, dan paket Linux untuk desktop, serta program baris perintah yang dikirim bersama aplikasi.
group: Build dan rilis
order: 33
---

Untuk target desktop, `build` menulis berkas yang digunakan pengguna untuk memasang aplikasi ke dalam `dist/releases`, masing-masing dengan checksum `.sha256`:

| Target | Penginstal |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`, sebuah disk image yang menampilkan aplikasi, panah, dan tautan ke Applications untuk menyeretnya ke sana, ditandatangani dengan `sign.identity` dan [dinotarisasi](signing.md#notarisasi) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`, penginstal Windows native yang memasang untuk pengguna, lagi di folder yang dipilih pengguna sebelumnya, menutup aplikasi jika sedang berjalan, dengan pintasan Start menu, pintasan desktop opsional, dan uninstaller yang hanya menghapus apa yang dipasangnya, [ditandatangani dengan `sign.certificate`](signing.md#menandatangani-paket-windows) tempat aplikasi menandatangani paket Windows; `windows.command_line` juga memasang pendamping `.com` dan menambahkan folder aplikasi ke `Path` pengguna, sehingga konsol yang dibuka setelah pemasangan menjalankan perintah aplikasi, sementara Win+R—yang juga menemukan pendamping tersebut—menjalankan aplikasi dan menutup konsol yang dibukanya; uninstaller menghapus folder dari `Path` hanya jika penginstal yang menambahkannya, tidak pernah menghapus entri yang sudah Anda miliki |
| Linux | `<name>-<version>-linux-<arch>.deb` untuk Debian dan Ubuntu, serta `<name>-<version>-linux-<arch>.pkg.tar.gz` untuk Arch Linux, yang memasang aplikasi di `/opt/<slug>` beserta perintah, tautan ke [perintah-perintahnya](#perintah), entri desktop, dan ikon (paket Arch menyertakan `.MTREE` untuk `pacman -Qkk`), serta `<name>-<version>-linux-<arch>.AppImage`, yang berjalan di distribusi mana pun tanpa perlu instalasi |

Setup dan uninstaller Windows dibangun hanya dengan Go, di sistem apa pun, dan menggunakan dialog Windows native. Keduanya berbicara dalam bahasa-bahasa katalog aplikasi yang kosakatanya mereka miliki, termasuk Bahasa Mandarin Sederhana dan Tradisional, dengan memilih bahasa UI sistem; `/LANG=<LCID>` memilih satu bahasa untuk satu kali jalan, misalnya `/LANG=2052` untuk Bahasa Mandarin Sederhana. `/S` memasang atau mencopot pemasangan secara senyap, `/D=<folder>` di posisi terakhir memilih folder, termasuk yang berisi spasi, dan `/RELAUNCH` membuka aplikasi setelah pembaruan. Tanpa `/D`, peningkatan versi memasang di folder instalasi yang digantikannya. `-installers=false` atau `build.installers: false` hanya membangun paketnya saja.

Penginstal menerima gambar dan ikon milik aplikasi sendiri; jika tidak ada, masing-masing memakai ikon aplikasi atau gambar bawaan:

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

PNG latar belakang yang memiliki pasangan berukuran dua kali lipat, seperti `DMGBackground@2x.png`, tetap tajam pada layar Retina. Ikon aplikasi berada seperempat dari kiri, Applications seperempat dari kanan, masing-masing dengan namanya tepat di tengah secara vertikal, tempat gambar bawaan menggambar panahnya; sisakan ruang untuk keduanya pada latar belakang Anda sendiri. Paket Linux tidak memiliki gambar tersendiri; paket-paket itu memasang ikon aplikasi.

Paket Linux juga memasang metadata AppStream aplikasi, `/usr/share/metainfo/<id>.metainfo.xml`, yang dipakai pusat perangkat lunak untuk mendaftarkannya, ditulis dari `linux.summary`, `linux.license` jika diatur, dan nama-nama aplikasi, dengan `Utility` sebagai kategorinya jika `linux.categories` tidak menyebutkan apa pun; AppImage menyimpannya di `usr/share` milik AppDir-nya, di sebelah tautan ke entri desktopnya di `usr/share/applications`, yang disebut oleh metadata tersebut. File yang dibaca sistem dari `/usr/share`, seperti metadata yang lebih lengkap, entri desktop tambahan, pelengkapan shell (*shell completions*), atau halaman manual, diletakkan di direktori yang disebutkan `linux.share`, relatif terhadap `nsgo.yaml`: paket `.deb` dan Arch memasang pohon direktori itu di bawah `/usr/share`, dan AppImage di bawah `usr/share` milik AppDir-nya. `metainfo/<id>.metainfo.xml`-nya menggantikan yang ditulis NSGo, dan file di jalur yang ditulis sendiri oleh paket—seperti entri desktop atau ikon aplikasi—menggagalkan build. File di `resources/`, apa pun namanya, tetap berada di sebelah berkas eksekusi di `/opt/<slug>`, dan Flatpak pada build toko aplikasi hanya menggunakan metadata milik NSGo saja.

AppImage memerlukan FUSE, yang dimiliki sebagian besar distribusi, dan mengambil GTK 4 dari sistem, sebagaimana paket lainnya; runtime-nya diunduh satu kali ke dalam cache pengguna.

AppImage menyematkan pelokasi `gh-releases-zsync` menggunakan `release.github` atau remote GitHub `origin`, yang memilih rilis stabil terbaru dan arsitektur aplikasi ini. Unggah setiap `.AppImage` bersama file `.AppImage.zsync` yang dihasilkan. Untuk host lain, atur `linux.appimage_update` ke `zsync|https://example.com/latest.AppImage.zsync`, yaitu URL stabil yang disajikan dengan dukungan HTTP range; pengaturan ini juga menerima `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` untuk saluran prarilis. String kosong eksplisit menonaktifkan penemuan tersemat; tanpa repositori GitHub atau pelokasi yang dikonfigurasi, nilainya juga kosong. File `.zsync` tetap dihasilkan secara terpisah dari appcast yang ditandatangani.

## Perintah

Aplikasi dapat menyertakan program baris perintah (*command-line programs*) di sebelah berkas eksekusi desktopnya, seperti CLI yang bekerja pada data aplikasi. Cantumkan di bawah `commands`, masing-masing dibangun dari paket `main` Go:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

Nama hanya terdiri atas huruf, angka, `-`, dan `_`, dan tidak boleh sama (tanpa membedakan huruf besar/kecil) dengan berkas eksekusi aplikasi, perintah Linux-nya, `Uninstall`, `AppRun`, atau perintah lain. `macos_universal` menggabungkan dua build macOS dari setiap perintah, seperti halnya aplikasi utama.

Paket ditautkan dengan `build.ldflags` dan `-ldflags`, lalu `ldflags`-nya sendiri—yang nilai `-X`-nya menang—kemudian identitas aplikasi, sehingga `core.App()` memberi perintah tersebut nama, ID, versi, dan nomor build dari `nsgo.yaml`, seperti yang diberikannya kepada aplikasi. Perintah yang tidak mengimpor `core` menerima versi melalui `-X`, seperti `-ldflags "-X main.version=1.2.0"` pada `build`, yang diterima oleh aplikasi maupun perintah-perintahnya.

| Paket | Perintah |
| --- | --- |
| macOS | Di dalam `Contents/MacOS`, ditandatangani sebelum aplikasi sebagaimana adanya, sebagai `<id>.<command>`: ad hoc, atau dengan `sign.identity`, hardened runtime, dan cap waktu (*timestamp*), sehingga aplikasi lolos [notarisasi](signing.md#notarisasi), tetapi tanpa entitlement aplikasi. Disk image tidak menaruh apa pun ke `PATH`; [Homebrew cask](publishing.md#saluran) menautkan setiap perintah, dan pengguna dapat menautkan `/Applications/<name>.app/Contents/MacOS/<command>` sendiri |
| Windows | `<command>.exe` di sebelah `<name>.exe`, [ditandatangani](signing.md#menandatangani-paket-windows) sebagaimana adanya, yang dipasang oleh penginstal dan dihapus oleh uninstaller-nya; dengan `windows.path`, penginstal juga menambahkan folder tersebut ke `Path` pengguna, sebagaimana `windows.command_line` melakukannya, sehingga konsol yang dibuka setelah pemasangan menemukan perintah-perintah tersebut. Perintah yang diubah namanya atau dihapus pada pembaruan tetap berada di folder itu, seperti file yang tidak lagi dikirimkan aplikasi, karena uninstaller hanya menghapus apa yang dipasang oleh versinya |
| Linux | Di dalam `/opt/<slug>` dengan tautan `/usr/bin/<command>` yang dimiliki paket `.deb` dan Arch, sehingga menghapus paket akan menghapusnya, dan dpkg serta pacman menolak memasang di atas milik paket lain; AppImage menyimpannya di sebelah aplikasi dan tidak menaruh apa pun di `PATH` |

Penginstal, checksum-nya, dan appcast [pembaruan](publishing.md#pembaruan) membawa perintah-perintah tersebut seperti halnya file aplikasi lainnya, sehingga pembaruan menggantikannya bersama aplikasi. [Paket toko aplikasi](stores.md) tidak menyertakannya, karena sandbox Mac App Store, MSIX, dan Flatpak hanya menjalankan berkas eksekusi aplikasi itu sendiri.
