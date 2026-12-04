---
title: Berkas dan penyimpanan
description: Pilih dan simpan foto serta berkas, baca aset bawaan, simpan pengaturan dan data, sinkronkan lewat cloud, dan simpan rahasia.
group: Fitur platform
order: 67
---

## Foto dan file

`cx.PickImages` menampilkan pemilih foto sistem dan menjawab dengan `core.PickedFile`, yang byte, nama, tipe, dan ukuran pikselnya dibaca oleh aplikasi. `cx.TakePhoto` menampilkan kamera jika platform memilikinya; `cx.Env().CanTakePhoto` menyatakan apakah platform memilikinya. Di macOS, Windows, dan Linux, fungsi ini menampilkan pratinjau kamera pemindai dengan tombol Take Photo. `cx.ScanCode` membuka pratinjau kamera dan menjawab dengan kode pertama yang dibacanya, yaitu kode QR kecuali `ScanOptions.Kinds` meminta jenis lain, atau nil saat pengguna menutupnya; `cx.Env().CanScanCode` menyatakan apakah platform memiliki pemindai, yaitu di perangkat macOS, iOS, dan Android yang memiliki kamera, mesin Windows yang memilikinya, desktop Linux dengan portal Camera dan GStreamer `pipewiresrc`, serta peramban dengan `getUserMedia` dan `BarcodeDetector`. macOS menampilkan *sheet* saat jendela yang meminta terlihat, Windows dan Linux menampilkan modal di atas jendela, dan web menampilkan lapisan di atas halaman. Letakkan `NSCameraUsageDescription` di `apple.info` untuk macOS dan iOS, dan `CAMERA` di `android.permissions` untuk Android. Android, Windows, dan Linux membaca semua jenis kecuali PDF417. Perlakukan teks kode sebagai input yang tidak tepercaya.

Di tvOS, `PickImages` menjawab tanpa gambar dan `TakePhoto` mengembalikan `core.ErrNoCamera`; NSGo tidak menyediakan pemilih Continuity Camera.

Dalam pengujian, `nsgotest.App.PickImages`, `nsgotest.App.TakePhoto`, dan `nsgotest.App.ScanCode` menerima catatan `nsgotest.ImagePick` untuk pemilihan dan pengambilan gambar serta catatan `nsgotest.CodeScan` untuk pemindaian, dan menjawab sebagai pengganti UI sistem. Hook ini bekerja secara headless dan di bawah host `nsgo test -target` yang didukung. `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` memberikan kamera kepada target yang tidak memilikinya.

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` memilih file dengan tipe apa pun, `cx.PickDirectories` memilih folder sebagai `fs.FS`, dan `cx.SaveFile` menyimpan file atau byte melalui dialog simpan sistem. Kedua pemilih menerima `Title`, label `Button`, dan folder `Start`, dan `PickFilesOptions.TypesName` menamai menu tipe, sehingga aplikasi dapat menampilkannya dalam bahasanya sendiri; semua ini adalah petunjuk, yang diikuti oleh macOS, Windows, dan Linux, oleh iOS hanya untuk `Start`, serta sama sekali tidak oleh Android dan web. `cx.PickScreenColor` memilih warna di mana saja pada layar jika `cx.Env().CanPickScreenColor()` bernilai true: macOS, Windows, Linux dengan portal Screenshot desktop, dan peramban dengan `EyeDropper`.

Atur `core.SaveOptions.Start` ke folder absolut yang sudah ada untuk membuka dialog simpan di sana di macOS, Windows, Linux, dan iOS. Dengan petunjuk yang kosong atau tidak dapat digunakan, atau di target lain, sistem yang memilih foldernya.

Atur `core.SaveOptions.Accept` untuk memvalidasi tujuan yang dipilih sebelum menulis. Fungsi ini berjalan di goroutine engine. Mengembalikan galat akan membiarkan tujuan tidak tersentuh. Di macOS, Windows, dan di pemilih GTK dalam proses di Linux, dialog menampilkan alasannya dan memungkinkan pengguna memilih path lain. Membatalkan setelah penolakan melaporkan `saved == false`, path yang ditolak, dan galatnya. Di Android dan di portal desktop Linux, penolakan menyelesaikan penyimpanan dengan hasil tersebut. Android memungkinkan pengguna memilih folder dan menyediakan URI pohon dengan nama file yang diminta sebagai parameter kueri `name`. Android membuat dokumen setelah disetujui dan melaporkan URI dokumen baru saat berhasil. Platform membatalkan penulisan jika pemeriksaan tidak menjawab dalam lima detik. iOS dan HarmonyOS melaporkan galat untuk penyimpanan yang memerlukan pemeriksaan. Web tidak memiliki path tujuan dan menggunakan alur simpan biasanya.

Dalam pengujian headless, `App.PickFiles`, `App.PickDirectories`, dan `App.SaveFile` menerima catatan `nsgotest.FilePick`, `nsgotest.DirectoryPick`, dan `nsgotest.FileSave`. Catatan yang sama ada di `app.FilePicks`, `app.DirectoryPicks`, dan `app.Saves`.

### Aset bawaan

Letakkan file di bawah direktori `resources/` milik aplikasi dan gunakan `cx.ReadAsset("asset:maps/level.bin", done)` untuk membacanya dari Go. Callback menerima `([]byte, error)` di goroutine engine setelah pembacaan dan dibuang jika pemiliknya hilang atau berjalan lagi. Gunakan `errors.Is(err, core.ErrAssetNotFound)` untuk mengenali file yang tidak ada. Pembacaan memuat seluruh file ke memori.

## Penyimpanan

`cx.Storage()` adalah penyimpanan kunci-nilai aplikasi, disimpan di perangkat dan dibagikan oleh setiap graf aplikasi. Pembacaan bersifat sinkron, dan pembacaan di dalam komputasi membuat komputasi itu berlangganan perubahan; `SetItem` mengembalikan `core.StorageFullError` jika melewati kuota (`core.StorageQuota`, 5 MiB secara default). Penyimpanan ini adalah file biasa yang dapat dibaca oleh program mana pun milik pengguna, jadi simpan token dan kata sandi di [rahasia](#rahasia) sebagai gantinya.

`cx.Store()` mengembalikan penyimpanan yang mendasarinya, untuk host yang membuat root lain dengan `core.RootOptions.Storage`, seperti host yang menjalankan plugin di goroutine-nya sendiri: kedua root kemudian berbagi entri aplikasi dan apa yang disimpan di perangkat. Ini adalah seluruh penyimpanan, bukan partisi yang diberikan `cx.ProvideStorage` kepada kode yang tidak ditulis oleh aplikasi.

Host yang menyediakan persistensinya sendiri memanggil `core.NewStore(backend)` dengan `core.StorageBackend`: `Load() (map[string]string, error)` memuat sekali, dan `Write(core.StorageChange)` menerima perubahan secara berurutan. Lakukan switch pada `change.Op` (`core.StorageSet`, `core.StorageRemove`, `core.StorageClear`) dan gunakan `change.Key` serta `change.Value`. Berikan `nil` untuk penyimpanan yang hanya disimpan di memori.

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` mencantumkan kunci, `RemoveItem` menghapus satu kunci, dan `Clear` mengosongkan penyimpanan. `cx.DataDir()` dan `cx.CacheDir()` memberikan folder aplikasi untuk file yang terlalu besar bagi penyimpanan kunci-nilai; `cx.LogsDir()` memberikan direktori platform untuk file log, dan `Scope.ProvideStorage` memberikan partisi tersendiri kepada sebuah subpohon.

iOS App Clip dan aplikasi lengkapnya berbagi lokasi data dan penyimpanan ini ketika `app_clip` dan `apple.app_group` eksplisit dikonfigurasi; cache keduanya tetap terpisah. Mengaktifkan grup tidak memigrasikan data sandbox yang sudah ada. [Penyimpanan App Clip](building/integration.md#app-clips) membahas konfigurasi dan penandatanganan.

Di HarmonyOS, operasi file Go seperti `os.ReadFile`, `os.WriteFile`, dan `os.Rename` bekerja di bawah direktori-direktori ini dan `os.TempDir()`. Path relatif dimulai di direktori files. Kunci file advisori dan tautan simbolik tidak tersedia.

### Folder pengguna

`desktop.UserDir(cx, desktop.DownloadsDir)` mengembalikan path salah satu folder pengguna: `DocumentsDir`, `DownloadsDir`, `DesktopDir`, `PicturesDir`, `MusicDir`, atau `VideosDir`. Fungsi ini bertanya ke sistem setiap kali dipanggil, sehingga folder yang dipindahkan pengguna tetap diikuti: folder di direktori home di macOS (`Movies` untuk video), known folders di Windows, termasuk milik OneDrive, dan direktori pengguna XDG di Linux. Folder tersebut mungkin belum ada. Ponsel, web, dan HarmonyOS tidak memiliki folder semacam itu yang dapat dijangkau aplikasi melalui path, begitu pula Linux untuk folder yang tidak dicantumkan `user-dirs.dirs`: `UserDir` mengembalikan `core.ErrUserDirUnavailable`, dan aplikasi meminta pengguna memilih dengan `cx.PickDirectories` atau `cx.SaveFile` sebagai gantinya.

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

Pengujian tidak pernah mendapatkan folder pengguna: masing-masing adalah direktori kosong di dalam direktori sementara pengujian, dan `nsgotest.UserDirs(map[core.StandardDir]string{…})` menetapkannya, dengan folder yang tidak dicantumkan menjadi tidak tersedia.

### Laporan crash

Build rilis native menyimpan jejak crash Go di bawah `cx.LogsDir()/crashes`. Apple mencatat exception Objective-C yang tidak tertangkap, Android mencatat exception Java yang tidak tertangkap, dan Windows mencatat exception SEH yang mencapai filter tingkat atasnya. Cantumkan laporan yang tertunda pada peluncuran berikutnya dengan `cx.CrashReports()`. Setiap laporan mengidentifikasi versi, build, dan platform yang menghasilkannya. Panggil `Open()` untuk membaca teks diagnostik, tutup pembacanya, lalu panggil `Acknowledge()` untuk menghapus laporan setelah aplikasi memprosesnya. Jalankan operasi file ini di sebuah goroutine.

## Ruang disk

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` menanyakan volume yang berisi `cx.DataDir()` secara asinkron dan memanggil kembali di goroutine engine. `Total` adalah kapasitas yang dilaporkan sistem, `Available` adalah ruang yang dapat digunakan aplikasi untuk operasi yang diminta pengguna, dan `Opportunistic` adalah ruang yang dapat digunakannya untuk cache dan prefetch. Ketiganya dalam satuan byte. `Available` mencakup ruang yang diambil kembali sistem sesuai kebutuhan jika sistem melaporkan angka tersebut. Platform yang hanya memiliki satu angka ruang kosong mengembalikannya di kedua kolom. Di web, `Total` adalah perkiraan kuota penyimpanan peramban untuk origin tersebut dan `Available` adalah bagian yang belum terpakai. Saat layanan tidak tersedia, fungsi ini mengembalikan `core.ErrDiskSpaceUnavailable`.

Build Apple mengharuskan `apple.privacy.accessed_apis` di `nsgo.yaml` mendeklarasikan `NSPrivacyAccessedAPICategoryDiskSpace`. Deklarasikan `E174.1` untuk memeriksa ruang sebelum menulis atau untuk mengosongkan file saat ruang hampir habis, dengan perubahan yang dapat diamati pengguna. Deklarasikan `85F4.1` untuk menampilkan ruang yang tersedia kepada pengguna. Aplikasi harus mengikuti batasan Apple dalam menggunakan dan membagikan hasil pembacaan tersebut. Build tanpa kategori ini mengembalikan `core.ErrNotDeclared`. [Alasan yang disetujui Apple](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

Atur jawaban pengujian dengan `nsgotest.DiskSpace(space, err)`.

## Penyimpanan cloud

Paket `cloud` menyinkronkan entri kunci-nilai kecil (`cloud.Get`, `cloud.Set`, `cloud.Delete`, `cloud.Keys`) serta file atau cuplikan simpanan yang lebih besar (`cloud.ReadFile`, `cloud.WriteFile`, `cloud.DeleteFile`, `cloud.ListFiles`) di berbagai perangkat: iCloud Key-Value Store dan kontainer dokumen ubiquity di macOS dan iOS, serta Google Play Games Saved Games di Android.

Setiap operasi mengirimkan callback-nya di goroutine engine dan melewatinya jika `cx` telah dibuang. `cx.Env().CanUseCloudStorage()` melaporkan apakah penyimpanan cloud tersedia; saat pengguna belum masuk, entitlement tidak ada, atau platform tidak memiliki backend cloud native (Windows, Linux, dan web), setiap panggilan mengembalikan `cloud.ErrUnavailable` dan tidak pernah membuang penulisan secara diam-diam.

```go
if cx.Env().CanUseCloudStorage() {
	cloud.WriteFile(cx, "saves/slot1.sav", saveBytes, func(err error) {
		if err != nil {
			status.Set(err.Error())
		}
	})
}

cloud.WatchChanges(cx, func(ev cloud.ChangeEvent) {
	reload(ev.Keys, ev.Files)
})

cloud.OnConflict(cx, func(c cloud.Conflict) {
	_ = c.Resolve(mergeSaves(c.Local, c.Remote))
})
```

`cloud.WatchChanges` dan `cloud.OnConflict` mengirimkan perubahan eksternal multi-perangkat dan konflik versi di goroutine engine serta membersihkan dirinya secara otomatis saat `cx` dibuang. Membaca file yang berkonflik mengembalikan `*cloud.ConflictError` (cocok dengan `errors.Is(err, cloud.ErrConflict)`).

Untuk mengaktifkan entitlement Apple iCloud di `nsgo build`, tambahkan bagian `cloud:` (atau `icloud:`) ke `nsgo.yaml`:

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

Profil penandatanganan harus memberikan kapabilitas iCloud yang Anda minta. Di macOS, hanya build Mac App Store (`sign.macos_profile`) yang membawa iCloud, karena macOS hanya memberikannya dengan profil provisioning; build Developer ID menghilangkannya disertai peringatan. Di Android, penyimpanan cloud memerlukan SDK Play Games Services v2 di dalam aplikasi dan pemain yang sudah masuk.

Di toko desktop seperti Steam, Steam Auto-Cloud menyinkronkan `cx.DataDir()` secara langsung tanpa kode tambahan sama sekali — tetap tulis file simpanan lokal di sana dan biarkan Steam menyinkronkan direktori tersebut.

Dalam pengujian, `nsgotest` memberi setiap aplikasi penyimpanan cloud terisolasi di memori: alihkan ketersediaannya dengan `nsgotest.CloudAvailable` atau `app.SetCloudAvailable`, simulasikan pembaruan eksternal multi-perangkat dengan `app.SimulateCloudChange`, dan uji penyelesaian konflik dengan `app.SimulateCloudConflict`.

## Rahasia

`cx.Secrets()` adalah penyimpanan aman aplikasi, untuk refresh token, kunci API, dan kata sandi: `Get`, `Set`, dan `Delete` sebuah string berdasarkan akun, yang dilindungi oleh platform. Akun yang tidak ada terbaca sebagai `("", false, nil)`, dan jika platform tidak memiliki penyimpanan aman, seperti di web, setiap panggilan mengembalikan `core.ErrSecretsUnavailable`; NSGo tidak pernah beralih ke penyimpanan biasa. Sistem dapat membuat panggilan menunggu, seperti keychain yang bertanya kepada pengguna, jadi panggil fungsi-fungsi ini di luar goroutine engine dan serahkan hasilnya kembali dengan `cx.Post`.

```go
secrets := cx.Secrets()
go func() {
	token, ok, err := secrets.Get("refresh-token")
	cx.Post(func() {
		if err == nil && ok {
			login(token)
		}
	})
}()
```

| Platform | Tempat rahasia disimpan |
| --- | --- |
| macOS | Kata sandi generik di keychain login: `kSecAttrService` adalah layanannya, `kSecAttrAccount` adalah akunnya |
| iOS, tvOS, watchOS | Kata sandi generik di keychain, dengan cara yang sama |
| Windows | Kredensial generik di Credential Manager yang targetnya `service/account`, paling banyak 2560 byte |
| Linux | Item di Secret Service (GNOME Keyring, KWallet) dengan atribut `service` dan `account`; tidak tersedia jika sesi tidak menjalankan layanan tersebut |
| Android | Dienkripsi dengan kunci AES dari Android Keystore, di file privat aplikasi, di luar cadangan; pembacaan juga beralih ke nilai yang dienkripsi `expo-secure-store` ke dalam `SharedPreferences` `SecureStore` miliknya |
| Mini program WeChat | Penyimpanan terenkripsi platform (`wx.setStorage` / `wx.getStorage` dengan `encrypt: true`, pustaka dasar 2.21.3+); tidak tersedia di pustaka dasar yang lebih lama |
| Web, mini program lain | Tidak tersedia (`core.ErrSecretsUnavailable`): peramban tidak memiliki penyimpanan rahasia klien yang dilindungi OS (simpan sesi web di cookie `HttpOnly` yang diatur server), dan mini program QQ, Alipay, dan Douyin tidak memiliki penyimpanan terenkripsi |

Layanannya adalah ID aplikasi (`core.App().ID`) secara default. Aplikasi yang berpindah dari framework lain mempertahankan penggunanya tetap masuk dengan menamai item yang ditulis oleh framework tersebut: `Service`, serta di platform Apple `AccessGroup` dan `Accessible`. Di Android, atur `Service` ke `keychainService` milik `expo-secure-store` (`"key_v1"` secara default) untuk membaca nilai yang dienkripsinya ke dalam `SharedPreferences`; menulis atau menghapus akan membersihkan entri yang dimigrasikan. Di iOS, `core.SecretAfterFirstUnlock` memungkinkan pekerjaan latar belakang membaca item selama ponsel terkunci, dan aksesibilitas `ThisDeviceOnly` menjauhkannya dari cadangan. Di macOS, `AccessGroup` memindahkan item ke keychain perlindungan data, yang memerlukan build yang ditandatangani oleh tim yang entitlement `keychain-access-groups`-nya mencantumkan grup tersebut, dikonfigurasi di bawah `macos.entitlements` di `nsgo.yaml` untuk build Mac App Store maupun Developer ID.

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` menyimpan rahasia aplikasi di memori, di `App.Secrets`, dan `nsgotest.Secrets` memulai pengujian dengan beberapa rahasia, sehingga pengujian tidak pernah menyentuh keychain mesin.
