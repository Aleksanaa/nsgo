---
title: Platform hizmetleri
description: Uyarılar, pano, bağlantı ve dosya açma, menü simgeleri, uygulamanın yaşam döngüsü, pil, yönlendirme ve sistem hareketleri.
group: Platform özellikleri
order: 64
---

## Uyarılar ve pano

`cx.ShowAlert` platformun uyarısını veya eylem sayfasını gösterir. `Actions` sonuçları dizinle geri döner ve bir rol, iptal ve yıkıcı düğmeleri platformun kendi biçiminde çizer. macOS'ta uyarılar ve dosya seçiciler, pencereleri görünür olduğu sürece bir sayfa (sheet) kullanır. Gizli, simge durumuna küçültülmüş veya ekran dışındaki bir pencere ya da penceresi olmayan bir tepsi uygulaması ise iletişim kutusunu ayrı olarak açar. İsteği yapan pencereyi kapatmak onun iletişim kutularını iptal eder.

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

`SetClipboard` metin, `SetClipboardImage` ise bir görüntü yazar. `ReadClipboard`, `ReadClipboardImage` ve `ReadClipboardFiles` eşzamansız yanıt verir; `HasClipboardText` ve `HasClipboardImage` ise panonun ne tuttuğunu bir yapıştırma bildirimi göstermeden okur. `core.FileFromURL`, `ReadClipboardFiles` ve `View.OnFileDrop`'un verdiği URL'leri bir `core.File` olarak açar: `file:` URL'leri ve web'de `blob:` URL'leri.

tvOS'ta herkese açık bir pano yoktur. Panoya yazmalar yoksayılır, okumalar içerik döndürmez ve varlık denetimleri false döndürür.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

macOS'ta ve Windows'ta `ReadClipboardItems`, 48 MiB'a kadar mevcut tüm bayt temsillerinin bir anlık görüntüsünü verir. Her öğe, yerel bir `Type` ve ham `Data` içeren sıralı `ClipboardRepresentation` değerleri taşır; verisi boş olan, yalnızca varlığı bildirilen biçimler de buna dahildir. `ClipboardFormats` yerel biçim adlarını yüklerini kopyalamadan listeler. Bir anlık görüntüyü geri yüklemek için onu, isteğe bağlı olarak yazma hatasını alan bir geri çağırmayla birlikte `WriteClipboardItems`'a verin. Boş bir dilim panoyu temizler. Kopyalanan metin aynı olsa bile yeni bir kopyalamayı algılamak için `ClipboardChangeCount` değerlerini eşitlik açısından karşılaştırın.

macOS öğe sınırlarını ve pano türü adlarını korur. Windows tek bir öğe kullanır ve `CF_HDROP` gibi bayt tabanlı Win32 adlarını ve `Rich Text Format` gibi kayıtlı biçimleri korur. Yazarken farklı biçimlere sahip öğeleri birleştirir ve boş bir yük için sıfır baytı kullanır. GDI tanıtıcıları, sahip tarafından görüntülenen biçimler ve özel sayısal biçim kimlikleri atlanır. Diğer platformlarda okuma ve yazma geri çağırmaları `CodeUnavailable`, sayaç geri çağırması ise `-1` alır.

## Bağlantıları ve dosyaları açma

`cx.OpenURL` bir URL'yi sistemin tarayıcısında veya uygulamasında açar; `core.CheckURL` ise neyi reddettiğini söyler: şeması olmayan, 16 KiB'tan uzun, boşluk içeren, ana makinesi olmayan bir web adresi ve `javascript:`, `data:`, `blob:`, `file:`, `about:` ve `asset:`.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` uygulamanın sahip olduğu bir dosyayı türüyle ilişkilendirilmiş uygulamada açar; `cx.Share` ise macOS, iOS, Android, Windows, Linux (masaüstü portalı veya dosya yöneticisi aracılığıyla) ve web'de (`navigator.share`) dosyalar, metin veya her ikisi için sistemin paylaşım sayfasını gösterir. Bir `core.SharedFile` diskteki bir yoldur (ya da web'de `Share` için ve bir dosyanın bellekte tutulduğu her yerde onun `Data` baytlarıdır); diğer uygulamanın gördüğü ad ve türle birlikte. Masaüstlerinde `desktop.RevealFile` bir dosyayı veya klasörü Finder'da, Explorer'da ya da dosya yöneticisinde seçili olarak gösterir; `desktop.TrashFile` ise onu Çöp Sepeti'ne veya Geri Dönüşüm Kutusu'na taşır. Hiçbir zaman kalıcı olarak silmez: birimin çöp kutusu olmadığı ya da çöp kutusunun onu tutmayacağı yerde (Geri Dönüşüm Kutusu'ndan büyük bir dosya gibi) `core.ErrNoTrash` yanıtını verir ve öğeyi yerinde bırakır.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })`, [`android.share_types`](building/integration.md#androidde-gelen-paylaşımlar) veya [`apple.share_types`](building/integration.md#iosta-gelen-paylaşımlar) için metin ve dosyalar alır. Android paylaşımları uygulamayı başlatabilir; iOS ise bunları uygulama etkin olana veya kullanıcı onu bir sonraki açışına kadar bir App Group içinde kuyruğa alır. Bekleyen paylaşımlar ilk işleyiciyi bekler. iOS gelen kutusu grubunu geri çağırma dönene kadar tutar; teslimat bir süreç çıkışı boyunca en az bir kezdir. Metin `Text` içinde gelir; dosyalar ise `Path`, `Name` ve `MIME` ile okunabilir önbellek kopyaları olarak gelir. Bir dosyanın önbellekten daha uzun yaşaması gerekiyorsa onu kalıcı depolamaya taşıyın veya kopyalayın.

`desktop.LookUp`, macOS'ta üç parmakla dokunmanın yaptığı gibi, bir metin için sistemin sözlük panelini bir görünümdeki bir kutunun üzerine çizerek gösterir: bir seçimin metni ve kutusu, onun `Selectable` görünümünün `Ref` değeriyle. `desktop.CanLookUp` macOS'ta bir pencerede bunu yapıp yapamayacağını söyler; Windows, Linux ve web'de böyle bir panel yoktur. Testlerde `nsgotest.App.LookUps`, `nsgotest.Environment`'ın `CanLookUp` ayarladığı yerde gösterilen panelleri listeler.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` bir dizinden başlayarak dosya önizlemeleri ister ve panel açıkken yeniden çağrıldığında dosyaları günceller. `desktop.CanQuickLook` kullanılabilirliği macOS'ta ve Windows'ta uygulamanın kendi penceresinde, Linux'ta ise oturum GNOME Sushi'nin çalışan veya etkinleştirilebilir D-Bus hizmetini sunduğunda bildirir. Windows dosya türünün kayıtlı önizleme işleyicisini kullanır; desteklenen biçimler yüklü işleyicilere veya önizleyiciye bağlıdır. True sonucu platformdan istendiği anlamına gelir, dosyayı işlediği anlamına gelmez.

Boşluk veya Escape paneli kapatır. Ok tuşları Windows'ta ve X11'de seçimi ile sahipliği bildiren Sushi sürümlerinde istekteki dosyaları seçer. Wayland'da Linux şu anda üst öğesi olmayan bir önizleme açar; sahip kapanınca otomatik kapanma ve ok tuşlarıyla seçim kullanılamaz. KDE'ye özgü önizleyiciler ve web desteklenmez.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## Yerel menü simgeleri

`desktop.MenuItem.Icon`, macOS, Windows ve Linux'ta uygulama, Dock, tepsi ve açılır menülerde bir öğenin yanında simge gösterir. Bir `desktop.MenuIcon`; ayrıştırılmış bir vektör simgesi (`lucide.Folder()` gibi `SVG`), kodlanmış görüntü baytları (`Data`, PNG, JPEG, GIF, WebP veya SVG) ya da yerel/asset/piksel bir `core.ImageSource` (`Source`) alır. `Template` ayarlamak tek renkli bir görüntüyü açık ve koyu görünümü (ve macOS'ta vurgu durumunu) izleyerek menünün metin rengiyle renklendirir; tek renkli `SVG` simgeleri varsayılan olarak şablon kabul edilir.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

Simgeler yerel kaynaklardan eşzamanlı olarak yüklenir; uzak URL'ler ve geçersiz görüntüler öğeyi simgesiz bırakır. Menü etiketleri, kısayollar ve onay/radyo göstergeleri yerel davranışlarını korur.

Testlerde `nsgotest.MenuItem.Icon` her öğenin simgesini `app.Menu`, `app.DockMenu` ve `app.PopupMenu` içinde kaydeder.

## Yaşam döngüsü ve cihaz

`cx.Env().Lifecycle()` uygulamanın etkin, etkin olmayan veya arka planda olduğunu söyler: masaüstlerinde `cx`'in içinde bulunduğu pencere için (böylece başka bir pencere görünürken simge durumuna küçültülmüş bir pencerenin içeriği duraklayabilir), uygulamanın kendi kapsamında ise tüm pencereleri birlikte. `desktop.Minimized(cx)` o pencerenin simge durumuna küçültülüp küçültülmediğini söyler; `desktop.FrontmostApp(cx)` ise bir masaüstü evcil hayvanının veya bir zaman izleyicinin izlediği gibi, masaüstünde hangi uygulamanın önde olduğunu (uygulamanın kendisi de dahil) ve penceresinin tam ekranda olup olmadığını söyler; `desktop.CanReadFrontmostApp(cx)` bunun izlenip izlenmediğini söyler: macOS, Windows, X11 ve desteklenen Wayland bileşimcilerinde. `cx.OnQuit`, uygulama nasıl kapanırsa kapansın kapanırken temizlik yapar ve işi için 200 ms'si vardır. `desktop.OnQuitRequest` bir masaüstü Çıkış menü öğesini veya `desktop.RequestQuit(cx)`'i iptal edebilir ya da erteleyebilir. macOS, Windows ve Linux'ta, bir pencereyi kapatmak uygulamayı sonlandıracaksa `OnClosing`'den sonra da çalışır. `desktop.RequestRestart(cx)` yeniden başlatmadan önce aynı işleyicilere sorar; `desktop.Restart(cx)` ise anında olmaya devam eder. Linux ve Windows'taki güncelleyici yeniden başlatmaları da sorar; böylece kaydetme onları iptal edebilir veya erteleyebilir. Sistem oturum kapatma, yeniden başlatma veya kapatma bildirdiğinde `q.Forced()` true olur ve uygulama `OnQuit` üzerinden devam eder. Kullanıcıdan bir karar istemeden önce `Forced()`'ı denetleyin. `cx.SetAppearance` açık veya koyu görünümü zorlar, `cx.SetLocale` dili seçer, `cx.OnKey` bir klavye kısayolu bağlar. Bu kısayol, sahibinin gösterdiği şey gizliyken veya bir iletişim kutusunun altındayken, `core.KeyOptions{OverModals: true}` onu korumadıkça dinlenir; tuşunu uygulama menüsünden önce alır, meğer ki `YieldsToMenu` onu odağın bulunduğu yerde aynı kısayolu alan etkin bir menü öğesine bıraksın (bir metin alanı veya web görünümü odaktayken bir `MenuNotEditing` öğesi tuşu bağlamaya bırakır ve aynı kısayola sahip sonraki öğelerden de esirger; Linux'un menüsü ise Control, Alt veya bir logo tuşu olmadan basılan hiçbir tuşu almaz, bu nedenle bağlama orada böyle bir tuşu korur); `AllSurfaces` uygulama çapında bir kısayol için onu uygulamanın her penceresinde ve panelinde (sonradan açılanlar da dahil) bağlamadıkça `cx`'in içinde bulunduğu pencerede çalışır; bu durumda sahibinin gösterdiği şey bağlandığı pencerede gizliyken hepsinde dinlenir; ve `core.KeyAlways` veya `core.KeyNotEditing` ile bağlanmadıkça odaklanmış bir denetime kullandığı tuşları bırakır: bir düğmeye Return ve Space tuşlarını, bir kaydırıcıya, sekme çubuğuna veya radyo grubuna ok tuşlarını. `cx.OnOpenFiles` macOS, Windows, Linux ve iOS'ta açılan belgeleri duyar. iOS normal dosyaları uygulamaya ait geçici depolamaya aktarır; onları saklamak için `cx.DataDir()`'e taşıyın. macOS'ta uygulama menüsünü sağlayan pencereyi kapatmak, hayatta kalan en son pencerenin menüsünü ya da hiçbiri kalmadığında varsayılanı geri yükler.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

Wayland'da en öndeki uygulamayı izlemek, bileşimcinin wlr foreign-toplevel protokolünün 2. veya sonraki sürümünü gerektirir; diğer bileşimciler `CanReadFrontmostApp` için false bildirir. Kimliği Wayland uygulama kimliğidir, adı varsa masaüstü girdisinden gelir ve PID'si 0'dır. Paketlenmiş Windows uygulamaları bir çerçeve ana makinesi yolu yerine AUMID'lerini kullanır. macOS, tam ekranı pencere boyutundan çıkarmak yerine AppKit'in tam ekran sunum durumunu izler.

`cx.Env().DeviceName()` kullanıcının cihaza verdiği addır, `cx.Env().DeviceModel()` ise `Mac15,7`, `iPhone15,2` veya `Google Pixel 8` gibi donanım modelidir; böylece bir uygulama eşleştirilmiş iki cihazı birbirinden ayırt edebilir. macOS, Android, Windows ve Linux her ikisini de verir; iOS modeli verir, adı ise yalnızca Apple'ın kullanıcı tarafından atanan cihaz adı yetkisine sahip bir uygulamaya verir. watchOS donanım tanımlayıcısını, HarmonyOS pazar adını veya ürün modelini, mini programlar ise platformun markasını ve modelini verir; bu hedefler kullanıcının atadığı adı boş bırakır. Web ikisini de vermez. Testler bunları `nsgotest.Environment` ile ayarlar.

`cx.Env().ThermalState()`, Apple platformlarında ve Android API 29 veya sonrasında `core.ThermalNominal`, `ThermalFair`, `ThermalSerious` veya `ThermalCritical` bildirir. `cx.Env().LowPowerMode()`, Apple platformlarında, Android'de, Windows'ta ve power-profiles-daemon bulunan Linux oturumlarında `core.LowPowerOn` veya `LowPowerOff` bildirir. Sistemin değer vermediği yerde okumalar `ThermalUnknown` ve `LowPowerUnknown` döndürür. Her okuma değişiklikleri bağımsız olarak izler; böylece bir uygulama çalışırken iş yükünü ayarlayabilir. Testlerde `ThermalState` ve `LowPowerMode`'u `core.Environment` üzerinde `nsgotest.Environment` veya `app.SetEnvironment` aracılığıyla ayarlayın.

## Ekranı açık tutma

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})`, döndürülen serbest bırakma işlevi çalışana veya geçerli kapsam atılana kadar ekranı açık tutar. Android'de bu tutma uygulama görünürken geçerlidir. Web'de Screen Wake Lock desteğine sahip güvenli bir bağlamda çalışır ve sayfa görünür hale geldiğinde kilidi yeniden ister. Safari ilk isteği kabul etmeden önce bir basma veya tuş gerektirebilir. Yalnızca bilgisayara yönelik tutmaların bu iki platformda etkisi yoktur.

## Arayüz yönü

iOS, Android, HarmonyOS veya tarayıcıdan yatay yön istemek için tam ekran bir oynatıcının kapsamında `cx.RequestOrientation(core.OrientationLandscape)`'i çağırın. Kapsamı canlı olan en son istek geçerli olur. O kapsam sona erdiğinde önceki istek yeniden geçerli olur veya uygulama olağan yön politikasına döner.

iOS 16 ve sonrasında istek arayüzü hemen döndürebilir. Daha eski iOS sürümlerinde bir sonraki sistem dönüşünü kısıtlar. Sunulan bir modalın `IOS.SupportedOrientations` değeri önceliklidir. Android'de ve HarmonyOS'ta, sistemin temsil edemediği dikey ve yatay yönlerin bir karışımı, zaten gösterilen tercih edilerek tek bir izin verilen yöne indirgenir. Android büyük ekran veya çoklu pencere modlarında yön isteklerini dikkate almayabilir.

Bir web uygulamasında, oynatıcının kapsamını açan bir basma işleyicisinden `desktop.ToggleFullScreen(cx)`'i çağırın. Tarayıcı basmadan tam ekrana girer, ardından NSGo oynatıcının yön isteğini uygular. Tam ekrandan çıkmak kilidi serbest bırakır. Tarayıcı konsolu desteklenmeyen işlemleri ve retleri bildirir.

`nsgotest.App.Orientation` istenen en son maskeyi kaydeder; olağan yön politikası için sıfırdır.

## Sistem kenar hareketleri

Ekranın kenarında dokunmatik denetimleri olan bir oyun, denetimler etkinken `mobile.DeferSystemGestures`'ı çağırabilir. İsteği erken serbest bırakmak için döndürülen işlevi kullanın. İstek, kapsamı temizlendiğinde de sona erer. Aynı penceredeki birden çok kapsamdan gelen istekler birleşir.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS fiziksel ekran kenarlarını kullanır. Android 10 ve sonrası, sol üstten ölçülen yüzey noktalarında dikdörtgenler kullanır. Dikdörtgenleri onlara ihtiyaç duyan denetimlerin çevresinde tutun. Android ana ekran hareketini kendine ayırır ve bir uygulamanın Geri hareketinden hariç tutabileceği alanı sınırlar. `nsgotest.App.SystemGestures` testlere ana yüzeylerindeki geçerli birleşik isteği verir. Başka bir pencere için `Surface.SystemGestures()` kullanın.

## Android'de katmanlar

`mobile.OpenOverlay`, Android'de uygulamanın bir görünümünü diğer uygulamaların üzerinde gösterir: uygulamanın sinyallerini paylaşan, kendine ait bir ağaç; gösterilirken bir ön plan hizmeti uygulamayı çalışır durumda tutar. Uygulama `android.permissions` altında `SYSTEM_ALERT_WINDOW`'u listeler ve kullanıcı bunu, `mobile.RequestOverlayPermission`'ın açtığı sistem ayarlarında verir; bu izin olmadan katman hemen sona erer ve `OnEnd` nedenini duyar. Dokunmaları alır, ancak `Focusable` veya `Passive` olmadıkça tuşları ve çevresindeki dokunmaları öndeki uygulamaya bırakır ve içeriğinden `desktop.SetWindowFrame` ile taşınır. Diğer platformlar hiçbirini açmaz.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## Sonraki adımlar

- [Bildirimler](notifications.md): izin, rozetler ve basmalar.
- [Formlar](forms.md): metin alanları ve klavye.
- [Gömme](embedding.md): bir ana uygulamanın gömülü uygulamasına verdiği hizmetler.
- [Derleme ve dağıtım](building/index.md): bir paketin ihtiyaç duyduğu izinler ve dosyalar.
