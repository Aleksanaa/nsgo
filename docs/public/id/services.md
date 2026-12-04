---
title: Layanan platform
description: Peringatan, clipboard, membuka tautan dan berkas, ikon menu, siklus hidup aplikasi, baterai, orientasi, dan gestur sistem.
group: Fitur platform
order: 64
---

## Peringatan dan papan klip

`cx.ShowAlert` menampilkan peringatan (*alert*) atau lembar aksi (*action sheet*) milik platform. `Actions`-nya dikembalikan berdasarkan indeks, dan sebuah peran menggambar tombol batal dan destruktif sesuai cara platform. Di macOS, peringatan dan pemilih file menggunakan *sheet* selama jendelanya terlihat. Jendela yang tersembunyi, diminimalkan, atau berada di luar layar, atau aplikasi baki (*tray*) tanpa jendela, membuka dialog secara terpisah. Menutup jendela yang meminta akan membatalkan dialog-dialognya.

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

`SetClipboard` menulis teks dan `SetClipboardImage` menulis gambar. `ReadClipboard`, `ReadClipboardImage`, dan `ReadClipboardFiles` menjawab secara asinkron, sedangkan `HasClipboardText` dan `HasClipboardImage` membaca isi papan klip tanpa pemberitahuan tempel. `core.FileFromURL` membuka URL yang diberikan oleh `ReadClipboardFiles` dan `View.OnFileDrop` sebagai `core.File`: URL `file:`, dan di web URL `blob:`.

tvOS tidak memiliki papan tempel (*pasteboard*) publik. Penulisan ke papan klip diabaikan, pembacaan tidak mengembalikan konten, dan pemeriksaan keberadaan mengembalikan false.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

Di macOS dan Windows, `ReadClipboardItems` memberikan cuplikan (*snapshot*) seluruh representasi byte yang tersedia hingga 48 MiB. Setiap item membawa nilai `ClipboardRepresentation` yang berurutan dengan `Type` native dan `Data` mentahnya, termasuk format yang hanya menandakan keberadaan dengan data kosong. `ClipboardFormats` mencantumkan nama format native tanpa menyalin muatannya. Untuk memulihkan cuplikan, berikan ke `WriteClipboardItems` bersama callback opsional yang menerima galat penulisan. Slice kosong akan mengosongkan papan klip. Bandingkan kesamaan nilai dari `ClipboardChangeCount` untuk mendeteksi salinan baru, termasuk saat teks yang disalin identik.

macOS mempertahankan batas item dan nama tipe pasteboard. Windows menggunakan satu item dan mempertahankan nama Win32 berbasis byte seperti `CF_HDROP` serta format terdaftar seperti `Rich Text Format`. Windows menggabungkan item dengan format berbeda saat menulis dan menggunakan satu byte nol untuk muatan kosong. Handle GDI, format *owner-display*, dan ID format numerik privat dihilangkan. Di platform lain, callback baca dan tulis menerima `CodeUnavailable` dan callback hitungan menerima `-1`.

## Membuka tautan dan file

`cx.OpenURL` membuka URL di peramban atau aplikasi sistem, dan `core.CheckURL` menyebutkan apa yang ditolaknya: tanpa skema, lebih dari 16 KiB, berisi spasi, alamat web tanpa host, serta `javascript:`, `data:`, `blob:`, `file:`, `about:`, dan `asset:`.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` membuka file milik aplikasi di aplikasi yang terkait dengan tipenya, dan `cx.Share` menampilkan lembar berbagi (*share sheet*) sistem untuk file, teks, atau keduanya di macOS, iOS, Android, Windows, Linux (melalui portal desktop atau pengelola file), dan web (`navigator.share`). Sebuah `core.SharedFile` adalah path di disk — atau, untuk `Share` di web dan di mana pun file disimpan di memori, byte `Data`-nya — dengan nama dan tipe yang dilihat aplikasi lain. Di desktop, `desktop.RevealFile` menampilkan file atau folder dalam keadaan terpilih di Finder, Explorer, atau pengelola file, dan `desktop.TrashFile` memindahkannya ke Trash atau Recycle Bin; fungsi ini tidak pernah menghapus secara permanen, melainkan menjawab `core.ErrNoTrash` dan membiarkan item di tempatnya jika volume tidak memiliki tempat sampah atau tempat sampah tidak mau menyimpannya, seperti file yang lebih besar daripada Recycle Bin.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` menerima teks dan file untuk [`android.share_types`](building/integration.md#berbagi-masuk-di-android) atau [`apple.share_types`](building/integration.md#berbagi-masuk-di-ios). Kiriman berbagi di Android dapat memulai aplikasi; iOS mengantrekannya di App Group hingga aplikasi aktif atau pengguna membukanya berikutnya. Kiriman yang tertunda menunggu handler pertama. iOS menahan batch kotak masuk hingga callback kembali; pengiriman terjadi setidaknya sekali meskipun proses berhenti. Teks tiba di `Text`, dan file tiba sebagai salinan cache yang dapat dibaca dengan `Path`, `Name`, dan `MIME`. Pindahkan atau salin file ke penyimpanan persisten jika file itu perlu bertahan lebih lama daripada cache.

`desktop.LookUp` menampilkan panel kamus sistem untuk sebuah teks, seperti ketukan tiga jari di macOS, digambar di atas sebuah kotak dalam tampilan: teks dan kotak suatu seleksi beserta `Ref` milik tampilan `Selectable`-nya. `desktop.CanLookUp` menyatakan apakah hal itu bisa dilakukan, di dalam jendela di macOS; Windows, Linux, dan web tidak memiliki panel seperti itu. Dalam pengujian, `nsgotest.App.LookUps` mencantumkan panel yang ditampilkan ketika `nsgotest.Environment` mengatur `CanLookUp`.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` meminta pratinjau file, dimulai dari sebuah indeks, dan memperbarui daftar file jika dipanggil lagi selama panel terbuka. `desktop.CanQuickLook` melaporkan ketersediaannya di jendela milik aplikasi di macOS dan Windows, serta di Linux ketika sesi menyediakan layanan D-Bus GNOME Sushi yang sedang berjalan atau dapat diaktifkan. Windows menggunakan handler pratinjau yang terdaftar untuk tipe file tersebut; format yang didukung bergantung pada handler atau penampil pratinjau yang terpasang. Hasil true berarti platform telah diminta, bukan berarti platform telah merender file tersebut.

Spasi atau Escape menutup panel. Tombol panah memilih file dalam permintaan di Windows dan di versi Sushi yang melaporkan seleksi dan kepemilikan di X11. Di Wayland, Linux saat ini membuka pratinjau tanpa induk; penutupan otomatis oleh pemilik dan pemilihan dengan tombol panah tidak tersedia. Penampil pratinjau khusus KDE dan web tidak didukung.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## Ikon menu native

`desktop.MenuItem.Icon` menampilkan ikon di samping item dalam menu aplikasi, Dock, baki, dan popup di macOS, Windows, dan Linux. Sebuah `desktop.MenuIcon` menerima ikon vektor yang telah diurai (`SVG`, seperti `lucide.Folder()`), byte gambar terenkode (`Data`, PNG, JPEG, GIF, WebP, atau SVG), atau `core.ImageSource` lokal/aset/piksel (`Source`). Mengatur `Template` mewarnai gambar monokrom dengan warna teks menu, mengikuti tampilan terang dan gelap (serta status sorotan di macOS); ikon `SVG` monokrom diperlakukan sebagai template secara default.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

Ikon dimuat secara sinkron dari sumber lokal; URL jarak jauh dan gambar yang tidak valid membuat item tampil tanpa ikon. Label menu, pintasan, dan indikator centang/radio mempertahankan perilaku native-nya.

Dalam pengujian, `nsgotest.MenuItem.Icon` mencatat ikon setiap item di `app.Menu`, `app.DockMenu`, dan `app.PopupMenu`.

## Siklus hidup dan perangkat

`cx.Env().Lifecycle()` menyatakan apakah aplikasi aktif, tidak aktif, atau di latar belakang: di desktop untuk jendela tempat `cx` berada, sehingga konten jendela yang diminimalkan dapat dijeda selama jendela lain tampil, dan dalam cakupan milik aplikasi untuk semua jendelanya sekaligus. `desktop.Minimized(cx)` menyatakan apakah jendela itu diminimalkan, dan `desktop.FrontmostApp(cx)` menyatakan aplikasi mana yang berada di depan pada desktop, termasuk aplikasi itu sendiri, serta apakah jendelanya dalam layar penuh, seperti yang diikuti oleh hewan peliharaan desktop atau pelacak waktu; `desktop.CanReadFrontmostApp(cx)` menyatakan apakah hal itu dapat diikuti, di macOS, Windows, X11, dan compositor Wayland yang didukung. `cx.OnQuit` membereskan saat aplikasi keluar, bagaimanapun caranya, dengan waktu 200 ms untuk pekerjaannya. `desktop.OnQuitRequest` dapat membatalkan atau menunda item menu Quit desktop atau `desktop.RequestQuit(cx)`. Di macOS, Windows, dan Linux, handler ini juga berjalan setelah `OnClosing` ketika menutup jendela akan mengakhiri aplikasi. `desktop.RequestRestart(cx)` menanyakan handler yang sama sebelum memulai ulang; `desktop.Restart(cx)` tetap langsung. Peluncuran ulang oleh updater di Linux dan Windows juga bertanya, sehingga penyimpanan dapat membatalkan atau menundanya. Saat sistem melaporkan logout, restart, atau shutdown, `q.Forced()` bernilai true dan aplikasi berlanjut melalui `OnQuit`. Periksa `Forced()` sebelum meminta keputusan pengguna. `cx.SetAppearance` memaksakan tema terang atau gelap, `cx.SetLocale` memilih bahasa, `cx.OnKey` mengikat pintasan papan ketik, yang beristirahat selama apa yang ditampilkan pemiliknya tersembunyi atau berada di bawah dialog kecuali `core.KeyOptions{OverModals: true}` mempertahankannya, yang mengambil tombolnya sebelum menu aplikasi kecuali `YieldsToMenu` menyerahkannya ke item menu aktif yang memakai pintasan yang sama di tempat fokus berada (selama kolom teks atau web view memegang fokus, item `MenuNotEditing` menyerahkan tombolnya kepada binding dan menahan tombol itu dari item-item berikutnya yang memakai pintasan yang sama, dan menu Linux tidak menerima tombol yang ditekan tanpa Control, Alt, atau tombol logo, sehingga binding mempertahankan tombol seperti itu di sana), yang bekerja di jendela tempat `cx` berada kecuali `AllSurfaces` mengikatnya di setiap jendela dan panel aplikasi, termasuk yang dibuka kemudian, untuk pintasan seluruh aplikasi, yang beristirahat di semuanya selama apa yang ditampilkan pemiliknya tersembunyi di jendela tempat ia diikat, dan yang menyerahkan kepada kontrol yang terfokus tombol-tombol yang dipakainya, Return dan Space untuk tombol serta tombol panah untuk slider, bilah tab, atau grup radio, kecuali diikat dengan `core.KeyAlways` atau `core.KeyNotEditing`; `cx.OnOpenFiles` menerima dokumen yang dibuka di macOS, Windows, Linux, dan iOS. iOS mengimpor file biasa ke penyimpanan sementara milik aplikasi; pindahkan ke `cx.DataDir()` untuk menyimpannya. Di macOS, menutup jendela yang menyediakan menu aplikasi akan memulihkan menu milik jendela tersisa yang paling baru, atau menu default jika tidak ada yang tersisa.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

Di Wayland, pelacakan aplikasi terdepan memerlukan protokol wlr foreign-toplevel milik compositor versi 2 atau lebih baru; compositor lain melaporkan `CanReadFrontmostApp` false. ID-nya adalah ID aplikasi Wayland, namanya berasal dari entri desktop jika tersedia, dan PID-nya 0. Aplikasi Windows yang dikemas menggunakan AUMID-nya alih-alih path frame-host. macOS mengikuti status presentasi layar penuh AppKit alih-alih menyimpulkannya dari ukuran jendela.

`cx.Env().DeviceName()` adalah nama yang diberikan pengguna untuk perangkat, dan `cx.Env().DeviceModel()` adalah model perangkat kerasnya, seperti `Mac15,7`, `iPhone15,2`, atau `Google Pixel 8`, sehingga aplikasi dapat membedakan dua perangkat yang dipasangkan. macOS, Android, Windows, dan Linux memberikan keduanya; iOS memberikan modelnya, dan namanya hanya kepada aplikasi yang memiliki entitlement nama perangkat dari pengguna milik Apple. watchOS memberikan pengenal perangkat kerasnya, HarmonyOS nama pasar atau model produknya, dan mini program merek serta model platform; target-target tersebut membiarkan nama dari pengguna kosong. Web tidak memberikan keduanya. Pengujian mengaturnya dengan `nsgotest.Environment`.

`cx.Env().ThermalState()` melaporkan `core.ThermalNominal`, `ThermalFair`, `ThermalSerious`, atau `ThermalCritical` di platform Apple dan Android API 29 atau lebih baru. `cx.Env().LowPowerMode()` melaporkan `core.LowPowerOn` atau `LowPowerOff` di platform Apple, Android, Windows, dan sesi Linux dengan power-profiles-daemon. Jika sistem tidak memberikan nilai, pembacaan mengembalikan `ThermalUnknown` dan `LowPowerUnknown`. Setiap pembacaan mengikuti perubahan secara independen, sehingga aplikasi dapat menyesuaikan beban kerjanya selama berjalan. Dalam pengujian, atur `ThermalState` dan `LowPowerMode` pada `core.Environment` melalui `nsgotest.Environment` atau `app.SetEnvironment`.

## Menjaga layar tetap menyala

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` menahan layar tetap menyala hingga fungsi pelepas yang dikembalikan dijalankan atau cakupan saat ini dibuang. Di Android, penahanan berlaku selama aplikasi terlihat. Di web, fitur ini bekerja dalam konteks aman dengan dukungan Screen Wake Lock, dan halaman meminta kunci lagi saat kembali terlihat. Safari dapat mensyaratkan tekanan atau tombol sebelum mengabulkan permintaan pertama. Penahanan khusus komputer tidak berpengaruh di kedua platform ini.

## Orientasi antarmuka

Panggil `cx.RequestOrientation(core.OrientationLandscape)` dalam cakupan pemutar layar penuh untuk meminta lanskap kepada iOS, Android, HarmonyOS, atau peramban. Permintaan terbaru yang cakupannya masih hidup akan berlaku. Saat cakupan itu berakhir, permintaan sebelumnya dilanjutkan atau aplikasi kembali ke kebijakan orientasi biasanya.

Di iOS 16 dan yang lebih baru, permintaan dapat langsung memutar antarmuka. Di versi iOS yang lebih lama, permintaan membatasi rotasi sistem berikutnya. `IOS.SupportedOrientations` milik modal yang ditampilkan lebih diutamakan. Di Android dan HarmonyOS, campuran arah potret dan lanskap yang tidak dapat direpresentasikan oleh sistem dikurangi menjadi satu arah yang diizinkan, dengan mengutamakan arah yang sudah ditampilkan. Android dapat mengabaikan permintaan orientasi dalam mode layar besar atau multi-jendela.

Di aplikasi web, panggil `desktop.ToggleFullScreen(cx)` dari handler tekan yang membuka cakupan pemutar. Peramban masuk ke layar penuh dari tekanan tersebut, lalu NSGo menerapkan permintaan orientasi pemutar. Keluar dari layar penuh melepas kunci. Konsol peramban melaporkan operasi yang tidak didukung dan penolakan.

`nsgotest.App.Orientation` mencatat mask terbaru yang diminta, dengan nol untuk kebijakan orientasi biasa.

## Gestur tepi sistem

Game dengan kontrol sentuh di tepi layar dapat memanggil `mobile.DeferSystemGestures` selama kontrol aktif. Gunakan fungsi yang dikembalikan untuk melepas permintaan lebih awal. Permintaan juga berakhir saat cakupannya dibersihkan. Permintaan dari beberapa cakupan di jendela yang sama digabungkan.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS menggunakan tepi layar fisik. Android 10 dan yang lebih baru menggunakan persegi panjang dalam point permukaan yang diukur dari kiri atas. Jaga agar persegi panjang tetap di sekitar kontrol yang membutuhkannya. Android mencadangkan gestur home-nya dan membatasi area yang dapat dikecualikan aplikasi dari Back. `nsgotest.App.SystemGestures` memberi pengujian permintaan gabungan saat ini pada permukaan utamanya. Gunakan `Surface.SystemGestures()` untuk jendela lain.

## Overlay di Android

`mobile.OpenOverlay` menampilkan tampilan milik aplikasi di atas aplikasi lain di Android, sebuah pohon tersendiri yang berbagi signal aplikasi, dan layanan foreground menjaga aplikasi tetap berjalan selama overlay tampil. Aplikasi mencantumkan `SYSTEM_ALERT_WINDOW` di bawah `android.permissions`, dan pengguna memberikannya di pengaturan sistem, yang dibuka oleh `mobile.RequestOverlayPermission`; tanpanya overlay langsung berakhir dan `OnEnd` mendengar alasannya. Overlay menerima sentuhan tetapi menyerahkan tombol dan sentuhan di sekitarnya kepada aplikasi di depan, kecuali overlay bersifat `Focusable` atau `Passive`, dan berpindah dengan `desktop.SetWindowFrame` dari kontennya. Platform lain tidak membuka overlay apa pun.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## Selanjutnya

- [Notifikasi](notifications.md): izin, lencana, dan tekanan.
- [Formulir](forms.md): kolom teks dan papan ketik.
- [Penyematan](embedding.md): layanan yang diberikan aplikasi host kepada aplikasi yang disematkannya.
- [Membangun dan merilis](building/index.md): izin dan file yang dibutuhkan sebuah paket.
