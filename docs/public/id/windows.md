---
title: Jendela dan panel
description: Atur ukuran, posisi, dan lapisan jendela desktop, buka panel dan ikon tray, daftarkan pintasan global, dan baca penunjuk, layar, serta layar penuh.
group: Fitur platform
order: 65
---

## Ukuran dan posisi

`desktop.SetWindowConstraints` membatasi ukuran konten dan mengontrol pengubahan ukuran, minimalisasi, dan maksimalisasi; atur `WindowOptions.Constraints` saat membuka jendela atau gunakan `nsgo.WindowConstraints` untuk jendela utama. Linux menerapkan batas maksimum yang tidak tetap di X11 dan menghapus tombol minimalkan/maksimalkan yang dilarang dari bilah judul native GTK di X11 dan Wayland. Wayland saat ini hanya mendukung ukuran tetap untuk batas atas.

Pengubahan ukuran desktop di macOS, Windows, dan Linux menunggu hingga 16 ms untuk tata letak baru sebelum menggambar. Jaga agar komputasi reaktif dan handler event tetap cepat sehingga tata letak dapat memenuhi tenggat itu; lakukan I/O yang lambat di goroutine dan kirim hasilnya melalui `cx.Post`. Aplikasi yang sibuk tetap melanjutkan pengubahan ukuran dan menampilkan tata letaknya saat sudah menyusul.

`desktop.SetWindowFrame` memindahkan jendela saat `WindowFrame.Move` bernilai true, menggunakan `X` dan `Y` dalam satuan point dari sudut kiri atas layar utama. Dimensi yang tidak diatur mempertahankan ukurannya saat ini. Periksa `desktop.CanPlaceWindows`: macOS, Windows, dan Linux di X11 mendukung penempatan posisi; toplevel Wayland biasa mempertahankan posisi dari compositor. `desktop.Frame` mengikuti posisi jendela native di desktop-desktop ini.

Di macOS dan Windows, `WindowFrame{Animated: true}` menggerakkan panel yang terlihat secara halus ke frame barunya, termasuk ukuran panel yang di-dock. Panel tersembunyi dan mode gerakan dikurangi menerapkan frame baru secara langsung. Jendela macOS biasa menggunakan animasi AppKit.

`desktop.SetWindowLevel` membuat jendela mengambang di atas jendela lain, dan `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` atau `WindowOptions.Workspaces` mempertahankannya di setiap ruang kerja, seperti hewan peliharaan desktop, HUD, atau penghitung waktu: di macOS di setiap Space dan di atas ruang layar penuh aplikasi lain, di luar Cmd-`, dan di Linux di setiap desktop virtual pengelola jendela X11. Windows dan Wayland membiarkannya di ruang kerja tempat jendela itu dibuka, dan `desktop.CanSetWindowWorkspaces` menyatakan apakah pengaturan itu berlaku: true di macOS dan di bawah pengelola jendela X11 yang mendukung `_NET_WM_DESKTOP`. Jendela utama ditempatkan di setiap ruang kerja dengan memanggil `desktop.SetWindowWorkspaces` dari kontennya. Dalam pengujian, `nsgotest.App.Window` mencantumkan permintaan, dan `nsgotest.Environment` mengatur `CanSetWindowWorkspaces`.

Atur `desktop.WindowOptions.Parent` ke jendela aplikasi yang sedang terbuka untuk menutup keduanya saat jendela induk ditutup. Di desktop, jendela anak tetap berada di atas induknya dan mengikutinya saat induk disembunyikan atau diminimalkan; jendela anak yang disembunyikan secara eksplisit tetap tersembunyi saat induk kembali. Di macOS, jendela anak juga diposisikan di tengah induknya saat `Frame` tidak diatur dan mengikutinya ke layar penuh.

`WindowOptions.NoShadow` dan `desktop.SetWindowShadow(cx, false)` juga menghilangkan bayangan dari jendela Windows yang bilah judulnya disembunyikan, yang menggambar bingkainya sendiri; jendela dengan bilah judul sistem mempertahankan bingkai dan bayangannya, begitu pula jendela Linux yang didekorasi oleh pengelola jendelanya, di mana `NoShadow` hanya menghapus bayangan dari dekorasi milik GTK sendiri.

## Bilah judul

Dengan `desktop.TitleBarHidden`, Windows dan Linux menawarkan menu aplikasi sebagai popup saat Alt ditekan dan dilepas sendirian atau F10. Alt dengan huruf atau digit pertama dari label tingkat atas membuka submenu tersebut atau memilih perintah tersebut, dalam aksara label itu. Binding aplikasi mempertahankan tombolnya; Shift+F10 tetap menjadi tombol menu konteks, dan kombinasi Alt lainnya tetap milik sistem. Escape menutup popup dan memulihkan fokus papan ketik.

## Jendela yang dilewati penunjuk

`desktop.SetWindowPointerEvents` meneruskan penunjuk melalui sebuah jendela ke jendela di bawahnya, milik aplikasi apa pun: `WindowPointerNone` di mana saja, seperti yang dilakukan *heads-up display*, dan `WindowPointerPainted` di mana pun tidak ada tampilan yang menggambar sesuatu atau mendengarkan penunjuk, seperti di sekitar hewan peliharaan desktop yang tetap menerima tekanan, seretan, dan klik kanan pada dirinya sendiri; bilah judul yang digambar sistem dihitung sebagai tidak ada yang digambar. `WindowOptions.PointerEvents` dan `PanelOptions.PointerEvents` membuka jendela dengan cara tersebut. Wilayah `Desktop.WindowDrag` tetap menyeret di dalam leluhur yang dapat ditekan; kontrol yang dapat ditekan atau kontrol penyuntingan yang lebih dekat mempertahankan inputnya sendiri alih-alih menyeret jendela. Jendela yang tidak menerima penunjuk tidak mendengar tekanan, sehingga aplikasi mengembalikannya dari pintasan, ikon baki, atau jendela lain. Kode yang dipegang oleh sebuah `Access` memerlukan `core.AccessOverlay`.

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

Di macOS dan Windows, gambar di jendela yang dicat dapat mengatur `Image.HitTestAlpha` ke nilai di atas 0 dan paling banyak 1. Misalnya, 0.5 menerima penunjuk pada piksel gambar yang setidaknya setengah buram. Ambang ini juga berlaku untuk `OnPress` milik gambar. Latar belakang atau border tampilan tetap dihitung sebagai dicat. Nol menggunakan seluruh tampilan gambar, begitu pula gambar di Linux.

Di jendela macOS yang dicat, `Video.HitTestAlpha` menerapkan ambang yang sama pada frame video yang telah didekode. Ini bekerja dengan `Controls` dimatikan dan trek video yang tidak ditransformasi, seperti HEVC dengan alfa untuk hewan peliharaan desktop. Nol, frame yang tidak tersedia, dan host desktop lainnya menggunakan batas tampilan video.

## Panel

`desktop.OpenPanel` membuka panel seperti yang ditampilkan oleh pintasan atau ikon baki semacam itu: jendela tanpa bingkai di atas jendela lainnya. Seperti `desktop.OpenWindow`, `desktop.NewTray`, `mobile.OpenOverlay`, `audio.NewPlayer`, `audio.LoadSound`, dan `core.NewHolder`, fungsi ini menjadi milik langsung `cx` yang Anda berikan, bukan milik pemilik handler yang sedang berjalan, sehingga memberikan cakupan aplikasi dari `OnPress` sebuah tombol akan menjaga jendela, panel, atau pemutar tetap hidup setelah cakupan tombol itu hilang; primitif reaktif (`Effect`, `Cleanup`, `AfterFunc`, `OnKey`) sebaliknya menjadi milik pemilik yang sedang berjalan, yang dialihkan oleh `cx.Run`. Kartu popup menggambar dirinya pada panel dengan `Transparent`, yang tidak memiliki latar belakang, bingkai, atau bayangan sendiri, sehingga sudut membulat dan `BoxShadow` milik kartu adalah satu-satunya yang tampil, dengan ruang untuk bayangan di dalam panel; `FitContent` mengatur ukuran panel sesuai kontennya, hingga `Width` dan `Height`, sebelum pertama kali tampil dan saat konten berubah. `desktop.Transparent` menyatakan apakah panel saat ini tidak menggambar apa pun miliknya sendiri, seperti pada jendela transparan, sedangkan `desktop.CanMakeWindowsTransparent` hanya menyatakan apakah sebuah jendela bisa transparan: jika bernilai false, seperti di Linux tanpa compositor, berikan latar belakang pada konten.

Di macOS, panel tanpa `Transparent` menggunakan sudut persegi saat salah satu dimensinya di bawah 24 point dan memulihkan sudut membulatnya pada ukuran normal.

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock` menjaga panel tetap di tengah sepanjang tepi yang dapat digunakan pada sebuah layar melalui `Show`, `Focus`, `Toggle`, dan pengubahan ukuran konten. Atur `Edge` ke `core.PlaceTop`, `PlaceBottom`, `PlaceLeft`, atau `PlaceRight`, `Display` ke ID `Env.Displays` (kosong untuk layar utama), dan `Margin` ke jarak dari tepi tersebut dalam point. Panel yang di-dock tidak dapat menggunakan `ShowAt` atau `MoveTo`; `SetWindowFrame` hanya mengubah ukurannya. Ikon baki menampilkannya di posisi dock-nya alih-alih di bawah ikon.

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` melaporkan dukungan docking secara terpisah dari penempatan jendela sembarang. macOS, Windows, dan X11 mendukungnya; Wayland memerlukan pustaka runtime opsional `libgtk4-layer-shell.so.0` dan compositor yang mengimplementasikan `zwlr_layer_shell_v1`. NSGo memuat pustaka tersebut sebelum GTK; host penyemat yang sudah memuat Wayland harus memuat gtk4-layer-shell terlebih dahulu sebelum memulai host. Pustaka, protokol, atau layar terpilih yang tidak ada membuat panel tetap tersembunyi dan memanggil `OnPlacementError`. Dock Wayland menggunakan lapisan atas tanpa mencadangkan ruang kerja: `NoActivate` membiarkan papan ketik tetap pada jendela saat ini, sedangkan panel tanpanya mengambil fokus papan ketik eksklusif hingga disembunyikan. Jendela Wayland biasa mempertahankan penempatan compositor seperti biasanya.

## Ikon tray

`desktop.NewTray` dapat menggambar ikon langsung dengan `TrayOptions.View` di macOS, Windows, dan Linux. Windows menyesuaikan rendering transparan tampilan dengan ukuran ikon area notifikasi, dan Linux menggambarnya pada ukuran ikon host StatusNotifierItem seperti KDE Plasma dan ekstensi AppIndicator GNOME; keduanya memperbaruinya saat tampilan berubah atau gambar selesai dimuat. Gunakan `TrayOptions.OnClick`, `Panel`, dan `Menu` untuk aksinya.

`desktop.NewTray` menampilkan `TrayOptions.Title` di samping gambar atau tampilan yang digambarnya di macOS. Untuk popup kustom, baca `tray.ClickBounds()` di dalam `OnClick` atau `Menu` dan berikan persegi panjang yang tersedia ke `panel.ShowAt(bounds, core.PlaceBottom)`. Fungsi ini menggunakan point layar yang sama dengan `Env.Displays` dan mencakup judul. Batas tidak tersedia sebelum klik pertama, setelah penghapusan, di Linux, dan saat shell Windows tidak dapat menyediakannya. Setiap klik menggantikan batas sebelumnya, sehingga hasil yang tidak tersedia tidak pernah memakai ulang persegi panjang lama. Mengatur `TrayOptions.Panel` justru mempertahankan perilaku klik-untuk-mengalihkan bawaan.

## Pintasan global

`desktop.RegisterHotKey` mengikat pintasan global, yang bekerja selama aplikasi apa pun berada di depan, di macOS, di Linux, dan di aplikasi Windows yang dijalankan dengan `nsgo.Run(App)`. `State` milik handle-nya menyatakan apakah sistem menerimanya: `HotKeyPending` hingga sistem menjawab, lalu `HotKeyRegistered`, `HotKeyTaken` saat registrasi lain memegang kombinasi tersebut, atau `HotKeyUnsupported` untuk tombol atau platform tanpa pintasan global, sehingga perekam pintasan dapat meminta kombinasi lain. Di macOS, sebuah kombinasi dianggap sudah dipakai hanya jika aplikasi sudah memegangnya atau aplikasi lain mendaftarkannya secara eksklusif. Di Wayland, compositor meminta pengguna untuk mengikat pintasan: pintasan terdaftar setelah pengguna melakukannya, dan dianggap sudah dipakai saat pengguna atau compositor tidak menyertakannya. Dalam pengujian, `nsgotest.HotKeyTaken` dan `nsgotest.HotKeyUnsupported` membuat kombinasi menjawab demikian.

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## Penunjuk dan waktu diam

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` membaca penunjuk bahkan di luar jendela aplikasi di macOS, Windows, dan X11. Fungsi ini mengambil satu sampel per panggilan. Titiknya berada dalam koordinat layar yang sama dengan `desktop.Monitors(cx)` dan `Window.ShowAt`. Di Wayland dan target lain yang tidak didukung, atau jika cakupan tidak memiliki `core.AccessCursorPoint`, `available` bernilai false.

## Layar penuh

`desktop.SetFullScreen(cx, true, displayID)` mengisi layar yang dinamai oleh `cx.Env().Displays()` di macOS, Windows, dan Linux. Hilangkan ID untuk menggunakan layar jendela saat ini. ID yang tidak dikenal membiarkan jendela di tempatnya. Mengulang permintaan yang sama tidak berpengaruh. `desktop.SetFullScreen(cx, false)` keluar dari layar penuh dan memulihkan frame jendela sebelumnya. Di web, masuklah dari handler tekan. Peramban memilih layarnya, dan `cx.Env().FullScreen()` mengikuti saat masuk dan keluar, termasuk Esc.

## Layar

`cx.Env().Display()` mengembalikan `core.DisplayInfo` jendela saat ini dan memperbarui binding saat jendela berpindah ke layar lain. `cx.Env().Displays()` mencantumkan layar yang dilaporkan platform. `RefreshRate` dan `MaxRefreshRate` dalam Hz, dengan nol untuk laju yang tidak tersedia. iOS melaporkan nilai maksimum panel. HarmonyOS melaporkan layar jendela, laju saat ini, dan laju tertinggi yang didukungnya. Web melaporkan layar saat ini dan menandai pengukuran callback frame-nya dengan `RefreshRateEstimated`. Dalam pengujian, atur `Displays` dan `DisplayID` melalui `nsgotest.Environment`.
