---
title: Platform servisleri
description: Uyarılar, pano, bağlantılar ve dosyalar, menüler, uygulama yaşam döngüsü, pil, yönlendirme ve hareketler.
group: Platform özellikleri
order: 62
---

## Uyarılar ve pano

`cx.ShowAlert`, sistemin uyarısını veya eylem sayfasını gösterir ve basılan eylemin diziniyle yanıt verir:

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

Panoyu okuyun ve yazın; okumalar eşzamansız yanıt verir:

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` ve `ReadClipboardImage` görselleri işler.
- Masaüstünde `WriteClipboardFiles`, dosyaları bir dosya yöneticisi gibi kopyalar:

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- macOS ve Windows'ta `ReadClipboardItems` ve `WriteClipboardItems` panodaki her biçimi kaydeder ve geri yükler; `ClipboardChangeCount` yeni bir kopyalamayı algılar.

## Bağlantı ve dosya açmak

`cx.OpenURL` bir bağlantıyı tarayıcıda veya ilgili uygulamada açar. `core.CheckURL` bir URL'nin kabul edilebilir olup olmadığını söyler:

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` bir dosyayı varsayılan uygulamasında açar.
- `cx.Share`, dosyalar veya metin için paylaşım sayfasını gösterir:

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared`, diğer uygulamaların sizinkiyle paylaştıklarını alır ([gelen paylaşımlar](building/integration.md#iosta-gelen-paylaşımlar)).
- Masaüstünde `desktop.RevealFile` bir dosyayı Finder'da veya Gezgin'de gösterir, `desktop.TrashFile` onu Çöp Kutusu'na taşır.
- `desktop.QuickLook` dosyaları macOS, Windows ve GNOME'da önizler:

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp`, seçili metin için macOS sözlüğünü gösterir:

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## Yerel menü simgeleri

`desktop.MenuItem.Icon` uygulama, Dock, tepsi ve açılır menülerde bir simge gösterir. Tek renkli bir SVG menünün metin rengini izler.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## Yaşam döngüsü ve cihaz

- `cx.Env().Lifecycle()`, uygulamanın etkin, etkin değil veya arka planda olduğunu söyler.
- `cx.OnQuit`, uygulama kapanırken işi bitirmek için 200 ms ile kaydeder:

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest`, kaydedilmemiş değişiklikleri sormak gibi nedenlerle kapanmayı iptal edebilir veya erteleyebilir. `Forced()`, oturum kapatılırken ve bir Windows kurulumu ya da kaldırıcısı uygulamayı kapatırken true olur; bu durumlarda bekleyemez.
- `cx.OnKey` bir klavye kısayolu bağlar; `core.KeyOptions` nerede çalışacağını ayarlar.
- `cx.OnOpenFiles`, uygulamayla açılan belgeleri alır.
- `desktop.FrontmostApp`, masaüstü evcil hayvanları ve zaman izleyicileri için öndeki uygulamayı söyler.
- `cx.Env().DeviceName()` ve `DeviceModel()` cihazı tanımlar.
- `cx.Env().ThermalState()` ve `LowPowerMode()`, uygulamanın yükünü hafifletmesine yardımcı olur.

## Pil

`cx.Env().Battery()` 0 ile 1 arasında şarjı ve şarj olup olmadığını verir; `cx.OnBatteryChange` değişiklikleri dinler.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Ekranı açık tutmak

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})`, döndürdüğü serbest bırakma fonksiyonunu çağırana veya kapsam bitene kadar ekranı açık tutar.

## Arayüz yönlendirmesi

`cx.RequestOrientation(core.OrientationLandscape)`, kapsamı bitene kadar, örneğin tam ekran bir oynatıcı için yatay yön ister. Tarayıcıda önce bir basışla `desktop.ToggleFullScreen(cx)` kullanarak tam ekrana geçin.

## Sistem kenar hareketleri

Ekranın kenarında denetimleri olan bir oyun, bunlar etkinken sistemin kenar hareketlerini ertelemesini isteyebilir:

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Android'de katmanlar

`mobile.OpenOverlay`, Android'de diğer uygulamaların üzerinde, örneğin yüzen bir skor gibi bir görünüm gösterir. `android.permissions` içinde, sistem ayarlarından verilen `SYSTEM_ALERT_WINDOW` gerektirir:

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
