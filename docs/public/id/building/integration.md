---
title: Integrasi sistem
description: Jalankan saat login, buka dokumen dan tautan, terima berbagi, pratinjau QuickLook, dan App Clip.
group: Build dan rilis
order: 32
---

## Jalankan saat masuk

`desktop.SetLaunchAtLogin(cx, on)` mendaftarkan aplikasi ke mekanisme login platform, dan `desktop.LaunchAtLogin(cx, done)` membacanya. MSIX yang dibangun oleh alat saat ini menyertakan tugas startup yang dinonaktifkan secara otomatis; mengaktifkannya menghormati sakelar Startup apps pengguna dan kebijakan administrator. Instalasi Windows dan Linux biasa menyimpan nilai Run dan entri autostart XDG masing-masing. macOS menggunakan layanan login native aplikasi yang dibundel.

Flatpak meminta portal Background, yang dapat meminta persetujuan, tanpa memberikan akses ke file konfigurasi host. Pembacaan berikutnya menunggu balasan native. Portal tidak memiliki kueri startup hanya-baca: pembacaan Flatpak hanya mengembalikan balasan terkonfirmasi terakhir dalam sesi ini, bernilai false sebelum ada balasan, dan tidak dapat mendeteksi perubahan di luar aplikasi atau memulihkan pengaturan pada sesi berikutnya.

Snap yang dipaketkan secara eksternal mendeklarasikan nama file autostart pada aplikasinya:

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo menulis nama file tersebut di bawah `$SNAP_USER_DATA/.config/autostart`, yang diluncurkan snapd melalui pembungkus (*wrapper*) aplikasi. `desktop.LaunchedAtLogin(cx)` membedakan peluncuran saat masuk sebelum aplikasi dibangun, termasuk aktivasi StartupTask MSIX.

## Jenis file

`file_types` mendaftarkan dokumen yang dapat dibuka aplikasi: dari Finder, Dock, dan Open With di macOS; dari Open With Explorer melalui penginstal Windows atau MSIX di Windows; melalui entri desktop paket Debian, Arch, AppImage, dan Flatpak di Linux; serta melalui Open In di iOS:

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

Penginstal Windows menambahkan aplikasi ke Open With tanpa menggantikan bawaan pengguna, dan menghapus pendaftarannya saat pemutakhiran dan pencopotan. Linux menamai tipe MIME untuk ekstensi umum dari tabel tetap, dan memberi ekstensi yang tidak dikenal milik aplikasi sendiri tipe `application/x-<type id>` dengan definisi shared-MIME-info. `mime` menyebutkan tipe yang sudah ada sebagai gantinya; tipe yang diimpor yang ekstensinya tidak ada di tabel memerlukannya. Menjalankan AppImage tidak mendaftarkan apa pun: alat integrasi desktop memasang entri dan definisinya.

Aplikasi mendengar file-file tersebut dengan `desktop.OnOpenFiles`, termasuk peluncuran Windows atau Linux berikutnya saat aplikasi sedang berjalan serta pembukaan dokumen scene iOS. File yang meluncurkan aplikasi menunggu penangan pertama:

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

Di iOS, dokumen reguler diimpor ke dalam file sementara milik aplikasi dengan nama aslinya. Pembacaan penyedia file (*file-provider*) dikoordinasikan di luar utas UI, dan cakupan keamanannya berakhir sebelum penangan berjalan. Pindahkan hasil impor ke `cx.DataDir()` untuk menyimpannya; suntingan memengaruhi salinan tersebut. iOS menggunakan ikon dokumen aplikasi; `icon` berlaku di macOS. App Clip dan paket tvOS tidak mendaftarkan jenis dokumen apa pun. Pembukaan file tetap terpisah dari `OnOpenLinks`.

`desktop.AddRecentFile(cx, path)` mencatat dokumen yang dibuka pengguna: di menu Dock dan File › Open Recent di macOS, kategori Recent di Jump List di Windows, dan file yang baru digunakan desktop di Linux. Pilihan dari sana mencapai penangan yang sama. `desktop.ClearRecentFiles` melupakan pendaftaran aplikasi, sembari mempertahankan riwayat file bersama milik aplikasi lain di Linux; Linux juga menghormati pengaturan riwayat GTK.

`desktop.SetDockMenu(cx, items)` mengatur aksi pada ikon aplikasi: menu Dock di macOS, tugas Jump List di Windows, dan quicklist di dock Ubuntu, Plasma, serta Dash to Dock di Linux apabila quicklist didukung. Linux memerlukan entri desktop terpasang yang cocok dengan `id` aplikasi, dan mempertahankan submenu, pemisah, serta item yang dicentang dan dinonaktifkan. Menu tersebut dimiliki oleh cakupan yang mengaturnya, dan penyetel terakhir di seluruh jendela aplikasi menggantikannya.

## Tautan

`url_schemes` memberi aplikasi tautan tersendiri, seperti `myapp://settings`, yang membukanya dari peramban, aplikasi lain, `open`, `start`, atau `xdg-open`. Aplikasi macOS, iOS, dan Android mendaftarkannya, begitu pula penginstal Windows, paket MSIX, dan entri desktop Linux yang dibawa paket Debian, Arch, AppImage, serta Flatpak. Pencopotan akan menghapusnya.

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

Aplikasi mendengarnya melalui `desktop.OnOpenLinks`, termasuk saat sedang berjalan: di Windows dan Linux, peluncuran kedua menyerahkan tautannya ke aplikasi yang sedang berjalan lalu keluar. Tautan yang meluncurkan aplikasi menunggu penangan pertama. Siapa pun dapat membuat tautan semacam itu, dan di Windows serta Linux penangan menerima URL apa pun yang dipakai untuk memulai aplikasi, jadi periksa skemanya dan tanyakan pengguna sebelum tautan mengubah apa pun:

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

Di iOS dan Android, `mobile.OnOpenLinks` mendengar tautan saat peluncuran dan saat aplikasi berjalan. Buka satu tautan dengan `xcrun simctl openurl booted myapp://settings` di simulator iOS atau `adb shell am start -a android.intent.action.VIEW -d myapp://settings` di Android. `app.OpenLinks("myapp://settings")` mengirimkannya dalam pengujian.

Untuk universal link iOS, deklarasikan host HTTPS eksplisit dengan `app_links: [links.example.com]`. Setiap host adalah nama DNS tanpa skema, jalur, port, alamat IP, atau wildcard; nama diubah ke huruf kecil dan duplikat ditolak. Alat ini menulis `applinks:<host>` ke entitlement Associated Domains aplikasi penuh, termasuk penandatanganan yang dikelola Xcode; profil IPA harus mengizinkannya. App Clip mempertahankan klaim `appclips:` terpisah dari `app_clip.domains`.

Setiap host harus menyajikan file `apple-app-site-association` yang menamai aplikasi penuh di `https://<host>/.well-known/apple-app-site-association`; metadata paket saja tidak dapat mengotorisasi universal link. [Persyaratan asosiasi Apple](https://developer.apple.com/documentation/xcode/supporting-associated-domains) menjelaskan penyiapan servernya. Tanda tangan simulator ad hoc menghilangkan entitlement pengembang terbatas, sehingga pengujian delegate tidak membuktikan asosiasi server.

Di iOS, `mobile.OpenedURL(cx)` melacak pemanggilan App Clip, universal link, atau URL skema kustom terbaru, termasuk nilai awal sebelum root dipasang. Pengiriman skema kustom tetap mencapai `mobile.OnOpenLinks`; nilai pemanggilan sudah mutakhir saat penangan tersebut berjalan. Pembukaan file tetap berada di `OnOpenFiles` dan tidak menggantikan URL pemanggilan. Dukungan pemanggilan Android/Web dilacak secara terpisah di #1475.

## Android App Links

`app_links` menyebutkan host HTTPS eksplisit yang tautannya membuka aplikasi Android penuh:

```yaml
app_links: [example.com, shop.example.com]
```

APK dan App Bundle mendeklarasikan filter `ACTION_VIEW` yang dapat dijelajahi dengan `autoVerify` untuk setiap host. Gunakan host DNS tanpa skema, jalur, port, wildcard, atau alamat IP. Sajikan `https://<host>/.well-known/assetlinks.json` berisi ID paket aplikasi dan sidik jari sertifikat penandatanganan; Android memverifikasi asosiasi tersebut sebelum mengarahkan tautan ke aplikasi. Alat ini tidak menerbitkan file asosiasi; [panduan verifikasi Android](https://developer.android.com/training/app-links/verify-applinks) menjelaskan penyiapannya. Host Android yang disematkan mendeklarasikan filter intent-nya sendiri dan meneruskan tautan yang diterima ke `NsgoView`-nya.

`mobile.OpenedURL(cx)` membaca pemanggilan yang diterima sebelum render root pertama dan berubah ketika tautan lain membuka aplikasi yang sedang berjalan. `mobile.OnOpenLinks` tetap mendengar setiap tautan yang diterima. Aplikasi web satu halaman penuh membaca alamat halamannya saat ini melalui `mobile.OpenedURL`, termasuk riwayat peramban dan perubahan hash; aplikasi yang dipasang di dalam halaman lain tidak membaca alamat halaman induknya. Gunakan [`cx.AppURL`](../addresses.md) ketika aplikasi juga menulis alamatnya sendiri.

## Berbagi masuk di Android

Pilih tipe MIME yang ditangani aplikasi dari lembar berbagi (*share sheet*) Android:

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

Build APK dan App Bundle mendaftarkan tipe-tipe tersebut baik untuk item tunggal maupun ganda. Daftarkan [`mobile.OnShared`](../services.md#membuka-tautan-dan-file) untuk menerima setiap kiriman berbagi.

Untuk aplikasi web dengan alamat berbasis jalur, atur `web.base` ke direktori deployment-nya (`/` atau `/my-app/`) dan konfigurasikan server produksi Anda agar menyajikan `index.html` untuk rute-rute aplikasi. Server pengembangan sudah menyediakan fallback tersebut untuk permintaan navigasi HTML. Aset tetap relatif terhadap HTML base tetap itu ketika deep link dimuat ulang. Lihat [Alamat aplikasi](../addresses.md).

## Berbagi masuk di iOS

Deklarasikan Uniform Type Identifiers yang diterima ekstensi berbagi (*share extension*), dengan tipe URL dan teks sebelum tipe file yang lebih luas:

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` dan `dev` memaketkan ekstensi berbagi Go, `<id>.share`, bersama aplikasi. Xcode menandatanganinya dan mendaftarkan App Group-nya untuk dijalankan di perangkat. Untuk IPA, aktifkan App Group yang sama untuk `<id>` dan `<id>.share`; `sign.profile` dan `sign.share_profile` harus memberikannya. App Clip, tvOS, dan watchOS tidak memiliki ekstensi berbagi.

Ekstensi ini menyalin hingga 128 item dan 512 MiB file ke dalam App Group, lalu menyelesaikan lembar berbagi. `mobile.OnShared` menerima batch tersebut saat aplikasi aktif atau ketika pengguna membukanya kembali; data tetap bertahan meskipun ekstensi dan aplikasi keluar sebelum pengiriman. iOS tidak menyediakan API yang didukung bagi ekstensi Share untuk membawa aplikasi induknya ke latar depan atau meluncurkannya. Oleh karena itu, penyerahan ini tidak membuka aplikasi secara otomatis.

## App Clips

App Clip adalah bagian kecil dari aplikasi iOS yang berjalan dari tautan, kode, atau tag NFC tanpa memasang aplikasinya. `app_clip` membangun satu App Clip ke dalam paket iOS, dari paket `main` tersendiri sehingga hanya menautkan apa yang ditampilkannya:

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

Clip membaca tautan yang membukanya dengan `mobile.OpenedURL`, yang berubah saat tautan lain membukanya kembali, dan `mobile.IsAppClip` menyatakan apakah kode berjalan sebagai App Clip. Sistem mengunduh clip hingga 15 MB, atau 100 MB mulai iOS 17 jika hanya tautan yang membukanya, dan `build` menolak yang lebih besar; clip yang menautkan `ui` memakan sekitar 11 MB. `dev -target ios_simulator -clip https://example.com/order?table=12` menjalankan clip saja di simulator, dibuka dari tautan tersebut; `-target ios` menjalankannya di iPhone dan mencetak kode QR tautannya: tambahkan tautan di Settings > Developer > Local Experiences, lalu pindai dengan kamera. Gunakan `-release` jika simbol pengembangan mendorong ukuran clip melewati batas ukuran QR. Apple hanya menandatangani App Clip untuk tim Apple Developer Program, bukan tim personal.

`dev -target ios` dan `build -run -target ios` juga menyimpan clip di dalam aplikasi penuh: Xcode menandatanganinya sebagai target terpisah dan menyematkannya sebelum menandatangani aplikasi. Penandatanganan otomatis memerlukan akun tim berbayar yang terautentikasi di Xcode, dengan provisi untuk aplikasi maupun clip. Untuk App Store, aktifkan App Clips untuk `<id>`, tandatangani clip dengan `sign.clip_profile`, dan sajikan file `apple-app-site-association` milik domain tersebut. `examples/appclip` di repositori adalah contoh kafe yang clip-nya memesan di meja.

Untuk menyerahkan pesanan atau data lokal lainnya ke aplikasi penuh, tetapkan grup eksplisit bersama `app_clip`:

```yaml
apple:
  app_group: group.dev.example.hello
```

Clip dan aplikasi penuh kemudian berbagi `cx.DataDir()` dan `cx.Storage()` di dalam kontainer grup tersebut. File di bawah direktori data dan entri kunci-nilai yang ditulis clip tersedia saat aplikasi penuh dimulai; `cx.LogsDir()` mengikuti direktori tersebut, sedangkan setiap bundel tetap menyimpan cache masing-masing. Penandatanganan Xcode mengklaim grup tersebut untuk kedua target; saat menggunakan profil, aktifkan grup yang sama untuk kedua App ID dan berikan izinnya di `sign.profile` serta `sign.clip_profile`. Izin yang tidak ada menolak penandatanganan, dan grup yang tidak dapat diakses menghentikan startup. Direktori data eksplisit milik host tetap diutamakan.

Tanpa `apple.app_group`, setiap bundel menyimpan penyimpanan sandbox masing-masing. Mengaktifkan pengaturan ini tidak memigrasikan data yang sebelumnya tersimpan di sandbox tersebut, dan aplikasi khusus widget tetap menggunakan lokasi penyimpanannya yang sudah ada. Simpan rahasia bersama di keychain alih-alih penyimpanan biasa. Contoh kafe menyimpan pesanan clip-nya dan menampilkannya di aplikasi penuh.

Dari aksi pengguna eksplisit di dalam clip, panggil `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` untuk meminta StoreKit merekomendasikan aplikasi penuh yang sesuai. `AppClipOverlayBottomRaised` menyisakan ruang untuk bilah bawah. Fungsi yang dikembalikan menutup permintaan tersebut; pembersihan cakupan juga menutupnya, dan permintaan yang lebih lama tidak dapat menutup yang lebih baru. Pemanggilan di luar App Clip iOS native tidak melakukan apa pun. App Store menentukan apakah ia dapat memuat dan menampilkan rekomendasi, sehingga pemanggilan tersebut tidak melaporkan apakah penawaran ditampilkan maupun apakah pemasangan terjadi. Jaga tugas clip tetap dapat digunakan tanpa memasang aplikasi penuh. [Panduan overlay Apple](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## Widget dan Live Activities

`build` dan `dev` mengompilasi ekstensi yang menggambar widget dan Live Activities aplikasi ke dalam paket macOS dan iOS menggunakan kompilator Swift milik Xcode, tanpa langkah terpisah. Di iOS, aplikasi dan widget-nya berbagi grup aplikasi: `-run` di iPhone membuat Xcode menandatangani keduanya dan mendaftarkan grupnya; untuk IPA, aktifkan untuk `<id>` maupun `<id>.widgets`, dan tandatangani ekstensi dengan `sign.widgets_profile`. APK dan AAB mandiri Android menyertakan penyedia App Widget dan sumber daya dari `widgets`; runtime Java prabangun menggambar linimasanya tanpa perlu SDK atau kompilator Java oleh build aplikasi. Android 16 menampilkan Live Activities sebagai Live Updates, yang tidak memerlukan ekstensi. [Widget](../widgets.md) dan [Live Activities](../live-activities.md) membahas konfigurasi dan API-nya.
