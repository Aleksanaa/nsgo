---
title: Layanan platform
description: Peringatan, clipboard, tautan dan file, menu, siklus hidup aplikasi, baterai, orientasi, dan gestur.
group: Fitur platform
order: 62
---

## Peringatan dan clipboard

`cx.ShowAlert` menampilkan peringatan atau action sheet sistem, dan menjawab dengan indeks aksi yang ditekan:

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

Baca dan tulis clipboard; pembacaan menjawab secara asinkron:

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` dan `ReadClipboardImage` menangani gambar.
- Di desktop, `WriteClipboardFiles` menyalin file seperti pengelola file:

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- Di macOS dan Windows, `ReadClipboardItems` dan `WriteClipboardItems` menyimpan dan memulihkan setiap format di clipboard; `ClipboardChangeCount` mendeteksi salinan baru.

## Membuka tautan dan file

`cx.OpenURL` membuka tautan di browser atau aplikasi yang sesuai. `core.CheckURL` memberi tahu apakah URL bisa diterima:

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` membuka file di aplikasi bawaannya.
- `cx.Share` menampilkan share sheet untuk file atau teks:

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` menerima apa yang dibagikan aplikasi lain ke aplikasi Anda ([berbagi masuk](building/integration.md#berbagi-masuk-di-ios)).
- Di desktop, `desktop.RevealFile` menampilkan file di Finder atau Explorer, dan `desktop.TrashFile` memindahkannya ke Tempat Sampah.
- `desktop.QuickLook` mempratinjau file di macOS, Windows, dan GNOME:

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` menampilkan kamus macOS untuk teks yang dipilih:

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## Ikon menu native

`desktop.MenuItem.Icon` menampilkan ikon di menu aplikasi, Dock, tray, dan popup. SVG satu warna mengikuti warna teks menu.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## Siklus hidup dan perangkat

- `cx.Env().Lifecycle()` memberi tahu apakah aplikasi aktif, tidak aktif, atau di latar belakang.
- `cx.OnQuit` menyimpan pekerjaan saat aplikasi keluar, dengan 200 ms untuk selesai:

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` bisa membatalkan atau menunda keluar, misalnya untuk menanyakan perubahan yang belum disimpan. `Forced()` bernilai true saat logout dan saat installer atau uninstaller Windows menutup aplikasi, ketika tidak bisa menunggu.
- `cx.OnKey` mengikat pintasan keyboard; `core.KeyOptions` mengatur di mana ia berlaku.
- `cx.OnOpenFiles` menerima dokumen yang dibuka dengan aplikasi.
- `desktop.FrontmostApp` memberi tahu aplikasi mana yang ada di depan, untuk peliharaan desktop dan pelacak waktu.
- `cx.Env().DeviceName()` dan `DeviceModel()` mengidentifikasi perangkat.
- `cx.Env().ThermalState()` dan `LowPowerMode()` membantu aplikasi meringankan kerjanya.

## Baterai

`cx.Env().Battery()` memberi daya dari 0 sampai 1 dan apakah sedang diisi; `cx.OnBatteryChange` mendengar perubahan.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Menjaga layar tetap menyala

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` menjaga layar menyala sampai Anda memanggil fungsi pelepas yang dikembalikannya, atau scope berakhir.

## Orientasi antarmuka

`cx.RequestOrientation(core.OrientationLandscape)` meminta lanskap, seperti untuk pemutar layar penuh, sampai scope-nya berakhir. Di browser, masuk layar penuh lebih dulu dengan `desktop.ToggleFullScreen(cx)` dari sebuah tekanan.

## Gestur tepi sistem

Game dengan kontrol di tepi layar bisa meminta sistem menunda gestur tepinya selama kontrol itu aktif:

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Lapisan di Android

`mobile.OpenOverlay` menampilkan view di atas aplikasi lain di Android, seperti skor mengambang. Ia butuh `SYSTEM_ALERT_WINDOW` di `android.permissions`, diberikan di pengaturan sistem:

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
