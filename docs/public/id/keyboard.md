---
title: Keyboard dan penunjuk
description: Pintasan keyboard dan perekamannya, membaca tombol, tombol mouse, dan kunci penunjuk.
group: Fitur platform
order: 66
---

## Pintasan

Peran penyuntingan di menu aplikasi mengambil editor yang terfokus sebelum cadangan `OnSelect`-nya. Di macOS, Undo dan Redo mengikuti riwayat editor tersebut, dan Cut mengikuti seleksinya, termasuk saat aplikasi tidak aktif; tanpa editor, cadangan tetap aktif.

Di iOS, berikan fungsi `core.KeyOptions.Title` kepada `cx.OnKeyWith` untuk menawarkan pintasan di menu papan ketik sistem selama binding dapat terpicu. `Group` menamai menunya di iPadOS 26 dan yang lebih baru. Fungsi-fungsi ini dapat membaca katalog aplikasi sehingga judul pintasan mengikuti bahasa. Gunakan `app.KeyCommands()` dalam pengujian untuk memeriksa daftar saat ini.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

Perekam pintasan memungkinkan pengguna memilih tombol seperti itu. `OnKeyDown` milik tampilan `Focusable` mendengar setiap tombol yang ditekan selama tampilan memegang fokus, sebelum binding aplikasi, beserta modifier yang ditahan, termasuk modifier yang ditekan sendirian; mengembalikan `true` menahan tombol dari binding, sehingga merekam Command+S tidak menyimpan. `KeyEvent.Shortcut` menuliskan tekanan itu dalam bentuk yang diterima `OnKey` dan `RegisterHotKey`, setiap modifier dengan namanya ("ctrl+shift+k", "alt+space", "shift+meta+k" untuk Command+Shift+K), dan "" untuk modifier sendirian. `OnKeyUp`-nya mendengar setiap tombol tersebut dilepas, bahkan setelah `OnKeyDown` mengonsumsinya atau fokus berpindah, beserta modifier yang masih ditahan. Keduanya bekerja di macOS, Windows, Linux, web (di mana peramban mempertahankan pintasan yang tidak diberikannya kepada halaman), Apple TV, dan di `nsgotest`; Android mengirimkan event papan ketik perangkat keras ke tampilan yang terfokus secara asinkron, sehingga nilai kembalian `OnKeyDown` di sana tidak dapat mengonsumsi tombol. iPhone dan iPad mendukung polling tombol perangkat keras. Pintasan yang didaftarkan aplikasi secara global mengambil tombolnya sebelum tampilan, sehingga perekam membatalkan pendaftarannya selama merekam.

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## Tombol keyboard dan mouse

Game atau canvas justru melakukan polling tombol. `core.KeysDown(cx)` mencantumkan tombol yang ditahan di jendela dan `core.KeyHeld(cx, "left")` menyatakan apakah suatu tombol ditahan: pembacaan terlacak, yang juga dibaca oleh loop `RequestAnimationFrame`. Pembacaan pertama membuat platform melaporkan setiap tombol sejak saat itu, sehingga tombol yang sudah ditahan tetap tidak diketahui hingga ditekan lagi; tombol yang diketik ke dalam kolom atau web view, atau selama metode input sedang menyusun, tidak pernah dianggap ditahan, dan tombol yang masih ditahan saat jendela kehilangan fokus dianggap dilepas saat itu. Pembacaan ini bekerja di tempat `OnKeyUp` bekerja dan di iPhone serta iPad dengan papan ketik perangkat keras.

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

Untuk kontrol yang terikat pada posisi fisik, baca `KeyEvent.Code`, `core.KeyCodesDown(cx)`, atau `core.KeyCodeHeld(cx, "KeyW")`. Kode menggunakan nama `KeyboardEvent.code`: pada AZERTY, posisi W QWERTY memiliki `Code: "KeyW"` dan `Key: "z"`. `core.KeyCodeLabel(cx, "KeyW")` memberikan label tampilan tata letak aktif untuk sebuah petunjuk. Di iOS, Android, HarmonyOS, dan peramban tanpa peta tata letak, fungsi ini menggunakan nama tombol terakhir yang dilaporkan pada posisi tersebut dan mengembalikan string kosong hingga sebuah tombol terlihat. HarmonyOS menamai posisi dan tombol dari `KeyCode` InputKit, karena ArkUI tidak melaporkan scan code, sehingga di sana nama tombol belum mengikuti tata letak non-QWERTY.

Untuk tombol mouse, `View.OnMouseDown` dan `View.OnMouseUp` mengirimkan `core.MouseButtonEvent` untuk setiap tombol (`core.MouseButtonLeft`, `core.MouseButtonRight`, `core.MouseButtonMiddle`, `core.MouseButtonBack`, `core.MouseButtonForward`) di macOS, Windows, Linux, web, dan `nsgotest`, tanpa menjadikan tampilan sebagai hentian fokus papan ketik. `core.MouseButtonsDown(cx)` dan `core.MouseButtonHeld(cx, core.MouseButtonRight)` adalah pembacaan terlacak untuk tombol yang ditahan di jendela, yang dibersihkan otomatis saat jendela kehilangan fokus.

## Kunci penunjuk

Dalam kamera game atau seretan yang perlu berlanjut di tepi layar, panggil `ref.LockPointer()` dari tekanan pada tampilan yang memegang ref tersebut. Penunjuk tetap di tempatnya dan disembunyikan selama tampilan menerima gerakan relatif di `OnPointerDelta(dx, dy)`. Nilai positif bergerak ke kanan dan ke bawah.

Panggil fungsi yang dikembalikan untuk melepas kunci. Escape, jendela yang kehilangan fokus, atau menyembunyikan maupun menghapus tampilan juga melepasnya. Periksa `cx.Env().CanLockPointer()` untuk melihat apakah permukaan mendukungnya. Web memerlukan gestur pengguna seperti tekanan. Linux di Wayland memerlukan compositor yang mendukung batasan penunjuk dan gerakan relatif.
