---
title: Pencereler ve paneller
description: Masaüstü pencerelerinin boyutunu, konumunu ve katmanını ayarlayın, paneller ve tepsi simgeleri açın, genel kısayollar kaydedin, işaretçiyi, ekranları ve tam ekranı okuyun.
group: Platform özellikleri
order: 65
---

## Boyut ve konum

`desktop.SetWindowConstraints` içerik boyutunu sınırlar ve yeniden boyutlandırmayı, simge durumuna küçültmeyi ve ekranı kaplamayı denetler; bir pencere açarken `WindowOptions.Constraints`'i ayarlayın veya ana pencere için `nsgo.WindowConstraints` kullanın. Linux, X11'de sabit olmayan en büyük değerleri uygular ve yasaklanan küçültme/ekranı kaplama düğmelerini X11 ve Wayland'da GTK'nın yerel başlık çubuğundan kaldırır. Wayland şu anda üst sınır için yalnızca sabit boyutları destekler.

macOS, Windows ve Linux'ta masaüstü yeniden boyutlandırmaları çizmeden önce yeni düzen için 16 ms'ye kadar bekler. Düzenin bu süreye yetişebilmesi için tepkisel hesaplamaları ve olay işleyicilerini hızlı tutun; yavaş G/Ç işlerini bir goroutine'de yapın ve sonuçları `cx.Post` aracılığıyla gönderin. Meşgul bir uygulama yeniden boyutlandırmaya devam eder ve yetiştiğinde düzenini gösterir.

`desktop.SetWindowFrame`, `WindowFrame.Move` true olduğunda bir pencereyi, ana ekranın sol üst köşesinden nokta cinsinden `X` ve `Y` kullanarak taşır. Ayarlanmamış boyutlar mevcut değerlerini korur. `desktop.CanPlaceWindows`'u denetleyin: macOS, Windows ve X11'deki Linux konumlandırmayı destekler; sıradan bir Wayland üst düzey penceresi bileşimcinin konumunu korur. `desktop.Frame` bu masaüstlerinde yerel pencerenin konumunu izler.

macOS'ta ve Windows'ta `WindowFrame{Animated: true}`, görünür bir paneli, yerleşik (docked) bir panelin boyutu da dahil olmak üzere, yeni çerçevesine yumuşakça geçirir. Gizli paneller ve azaltılmış hareket yeni çerçeveyi hemen uygular. Sıradan macOS pencereleri AppKit'in animasyonunu kullanır.

`desktop.SetWindowLevel` bir pencereyi diğerlerinin üzerinde yüzdürür; `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` veya `WindowOptions.Workspaces` ise onu bir masaüstü evcil hayvanı, bir HUD veya bir zamanlayıcı gibi her çalışma alanında tutar: macOS'ta her Space'te ve diğer uygulamaların tam ekran alanlarının üzerinde, Cmd-` dışında; Linux'ta ise bir X11 pencere yöneticisinin her sanal masaüstünde. Windows ve Wayland onu açıldığı alanda bırakır; `desktop.CanSetWindowWorkspaces` etkili olup olmadığını söyler: macOS'ta ve `_NET_WM_DESKTOP` destekleyen bir X11 pencere yöneticisi altında true. Bir ana pencere, içeriğinden `desktop.SetWindowWorkspaces` çağrılarak her çalışma alanına yerleşir. Testlerde `nsgotest.App.Window` istekleri listeler ve `nsgotest.Environment` `CanSetWindowWorkspaces`'i ayarlar.

Üst pencere kapandığında her ikisini de kapatmak için `desktop.WindowOptions.Parent`'ı uygulamanın açık bir penceresine ayarlayın. Masaüstlerinde alt pencere üst penceresinin üzerinde kalır ve üst pencere gizlendiğinde veya simge durumuna küçültüldüğünde onu izler; açıkça gizlenmiş bir alt pencere, üst pencere geri döndüğünde gizli kalır. macOS'ta ayrıca `Frame` ayarlanmamışsa üst penceresinin üzerinde ortalanır ve onu tam ekrana izler.

`WindowOptions.NoShadow` ve `desktop.SetWindowShadow(cx, false)`, başlık çubuğu gizli olan ve kendi kenar süslemesini çizen bir Windows penceresinin gölgesini de kaldırır; sistemin başlık çubuğuna sahip bir pencere çerçevesini ve gölgesini korur; pencere yöneticisinin süslediği bir Linux penceresi de öyle; orada `NoShadow` yalnızca GTK'nın kendi süslemelerinin gölgesini temizler.

## Başlık çubukları

`desktop.TitleBarHidden` ile Windows ve Linux, tek başına basılıp bırakılan Alt veya F10 ile uygulama menüsünü bir açılır pencere olarak sunar. Alt ile birlikte üst düzey bir etiketin ilk harfi veya rakamı, etiketin yazı sisteminde, o alt menüyü açar veya o komutu seçer. Uygulama bağlamaları tuşlarını korur; Shift+F10 bağlam menüsü tuşu olarak kalır ve diğer Alt bileşimleri sistemde kalır. Escape açılır pencereyi kapatır ve klavye odağını geri yükler.

## İşaretçiyi geçiren pencereler

`desktop.SetWindowPointerEvents`, işaretçinin bir pencereden geçip altındaki, herhangi bir uygulamaya ait pencerelere ulaşmasını sağlar: bir ekran üstü göstergenin (heads-up display) yaptığı gibi her yerde `WindowPointerNone`; kendi üzerindeki basmaları, sürüklemeleri ve sağ tıklamaları yine de alan bir masaüstü evcil hayvanının çevresinde olduğu gibi, hiçbir görünümün bir şey çizmediği veya işaretçiyi duymadığı her yerde `WindowPointerPainted`; sistemin çizdiği başlık çubuğu hiçbir şey çizilmemiş sayılır. `WindowOptions.PointerEvents` ve `PanelOptions.PointerEvents` bir pencereyi bu şekilde açar. Bir `Desktop.WindowDrag` bölgesi, basılabilir bir üst öğenin içinde de sürüklemeye devam eder; daha yakın basılabilir veya düzenleme denetimi pencereyi sürüklemek yerine kendi girdisini korur. İşaretçi almayan bir pencere hiçbir basmayı duymaz; bu nedenle uygulama onu bir kısayoldan, bir tepsi simgesinden veya başka bir pencereden geri verir. Bir `Access`'in tuttuğu kod `core.AccessOverlay` gerektirir.

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

macOS'ta ve Windows'ta, boyanmış bir penceredeki bir görüntü `Image.HitTestAlpha`'yı 0'ın üzerinde ve en fazla 1 olan bir değere ayarlayabilir. Örneğin 0.5, en az yarı opak olan resim piksellerinde işaretçiyi alır. Eşik görüntünün `OnPress`'ine de uygulanır. Bir görünüm arka planı veya kenarlığı yine boyanmış sayılır. Sıfır, Linux'taki görüntülerde olduğu gibi tüm görüntü görünümünü kullanır.

Boyanmış bir macOS penceresinde `Video.HitTestAlpha` aynı eşiği çözülmüş video karelerine uygular. `Controls` kapalıyken ve dönüştürülmemiş bir video izinde çalışır; örneğin bir masaüstü evcil hayvanı için alfa kanallı HEVC. Sıfır, kullanılamayan bir kare ve diğer masaüstü ana makineleri video görünümünün sınırlarını kullanır.

## Paneller

`desktop.OpenPanel`, böyle bir kısayolun veya tepsi simgesinin gösterdiği bir paneli açar: diğerlerinin üzerinde kenarlıksız bir pencere. `desktop.OpenWindow`, `desktop.NewTray`, `mobile.OpenOverlay`, `audio.NewPlayer`, `audio.LoadSound` ve `core.NewHolder` gibi, çalışan işleyicinin sahibine değil doğrudan verdiğiniz `cx`'e aittir; bu nedenle bir düğmenin `OnPress`'inden uygulamanın kapsamını vermek, o düğmenin kapsamı gittikten sonra pencereyi, paneli veya oynatıcıyı canlı tutar; tepkisel temel öğeler (`Effect`, `Cleanup`, `AfterFunc`, `OnKey`) ise `cx.Run`'ın değiştirdiği çalışan sahibe aittir. Bir açılır kart kendini `Transparent` ile bir panel üzerinde çizer; bu panelin kendine ait arka planı, çerçevesi veya gölgesi yoktur, bu nedenle yalnızca kartın yuvarlatılmış köşeleri ve `BoxShadow`'u görünür ve gölge için panelin içinde yer bırakılır; `FitContent` paneli ilk gösterilmeden önce ve içerik değiştikçe `Width` ve `Height`'e kadar içeriğine göre boyutlandırır. `desktop.Transparent`, panelin şu anda kendine ait hiçbir şey çizmediğini (saydam bir pencerede olduğu gibi) söyler; `desktop.CanMakeWindowsTransparent` ise yalnızca bir pencerenin saydam olup olamayacağını söyler: false olduğu yerde, örneğin bileşimcisi olmayan Linux'ta, içeriğe bir arka plan verin.

macOS'ta `Transparent` olmayan bir panel, boyutlarından biri 24 noktanın altındayken kare köşeler kullanır ve normal boyutlarda yuvarlatılmış köşelerini geri yükler.

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock`, bir paneli `Show`, `Focus`, `Toggle` ve içerik yeniden boyutlandırması boyunca bir ekranın kullanılabilir kenarı boyunca ortalanmış tutar. `Edge`'i `core.PlaceTop`, `PlaceBottom`, `PlaceLeft` veya `PlaceRight` olarak, `Display`'i bir `Env.Displays` kimliğine (birincil ekran için boş) ve `Margin`'i o kenardan nokta cinsinden uzaklığa ayarlayın. Yerleşik bir panel `ShowAt` veya `MoveTo` kullanamaz; `SetWindowFrame` yalnızca boyutunu değiştirir. Bir tepsi simgesi onu simgenin altında değil, yerleştiği yerde gösterir.

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` yerleştirme desteğini rastgele pencere konumlandırmadan ayrı olarak bildirir. macOS, Windows ve X11 bunu destekler; Wayland ise isteğe bağlı çalışma zamanı kitaplığı `libgtk4-layer-shell.so.0`'ı ve `zwlr_layer_shell_v1`'i uygulayan bir bileşimciyi gerektirir. NSGo bu kitaplığı GTK'dan önce yükler; Wayland'ı zaten yüklemiş olan bir gömme ana makinesi, ana makineyi başlatmadan önce gtk4-layer-shell'i önceden yüklemelidir. Eksik bir kitaplık, protokol veya seçili ekran paneli gizli bırakır ve `OnPlacementError`'ı çağırır. Bir Wayland yerleşimi, çalışma alanı ayırmadan üst katmanı kullanır: `NoActivate` klavyeyi geçerli pencerede bırakır, onsuz bir panel ise gizlenene kadar özel klavye odağını alır. Sıradan Wayland pencereleri bileşimcinin olağan konumlandırmasını korur.

## Tepsi simgeleri

`desktop.NewTray`, macOS'ta, Windows'ta ve Linux'ta `TrayOptions.View` ile canlı bir simge çizebilir. Windows görünümün saydam oluşturmasını bildirim alanının simge boyutuna sığdırır, Linux ise onu KDE Plasma ve GNOME'un AppIndicator uzantısı gibi StatusNotifierItem ana makinelerinin simge boyutlarında çizer; ikisi de görünüm değiştiğinde veya bir görüntünün yüklenmesi bittiğinde onu günceller. Eylemleri için `TrayOptions.OnClick`, `Panel` ve `Menu` kullanın.

`desktop.NewTray`, macOS'ta `TrayOptions.Title`'ı görüntüsünün veya çizilen görünümünün yanında gösterir. Özel bir açılır pencere için `OnClick` veya `Menu` içinde `tray.ClickBounds()`'u okuyun ve kullanılabilir dikdörtgeni `panel.ShowAt(bounds, core.PlaceBottom)`'a verin. `Env.Displays` ile aynı ekran noktalarını kullanır ve başlığı içerir. Sınırlar ilk tıklamadan önce, kaldırıldıktan sonra, Linux'ta ve Windows kabuğu bunları sağlayamadığında kullanılamaz. Her tıklama önceki sınırların yerini alır; böylece kullanılamayan bir sonuç hiçbir zaman eski bir dikdörtgeni yeniden kullanmaz. `TrayOptions.Panel`'i ayarlamak bunun yerine yerleşik tıkla-aç/kapa davranışını korur.

## Genel kısayollar

`desktop.RegisterHotKey`, macOS'ta, Linux'ta ve `nsgo.Run(App)` ile çalıştırılan bir Windows uygulamasında, herhangi bir uygulama en öndeyken çalışan genel bir kısayol bağlar. Tanıtıcısının `State` değeri sistemin onu alıp almadığını söyler: sistem yanıt verene kadar `HotKeyPending`, ardından `HotKeyRegistered`, başka bir kayıt bu bileşimi tutuyorsa `HotKeyTaken` veya genel kısayolları olmayan bir tuş ya da platform için `HotKeyUnsupported`; böylece bir kısayol kaydedici başka bir bileşim isteyebilir. macOS'ta bir bileşim yalnızca uygulama onu zaten tutuyorsa veya başka bir uygulama onu özel olarak kaydetmişse alınmış sayılır. Wayland'da bileşimci kullanıcıdan kısayolu bağlamasını ister: kullanıcı bağladığında kaydedilir, kullanıcı veya bileşimci onu dışarıda bıraktığında alınmış olur. Testlerde `nsgotest.HotKeyTaken` ve `nsgotest.HotKeyUnsupported` bileşimlerin böyle yanıt vermesini sağlar.

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## İşaretçi ve boşta kalma süresi

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` macOS, Windows ve X11'de işaretçiyi uygulamanın pencerelerinin dışında bile okur. Her çağrıda bir örnek alır. Nokta, `desktop.Monitors(cx)` ve `Window.ShowAt` ile aynı ekran koordinatlarındadır. Wayland'da ve diğer desteklenmeyen hedeflerde ya da kapsamda `core.AccessCursorPoint` yoksa `available` false olur.

## Tam ekran

`desktop.SetFullScreen(cx, true, displayID)`, macOS, Windows ve Linux'ta `cx.Env().Displays()` tarafından adlandırılan ekranı doldurur. Pencerenin geçerli ekranını kullanmak için kimliği atlayın. Bilinmeyen bir kimlik pencereyi olduğu yerde bırakır. Aynı isteği yinelemenin hiçbir etkisi yoktur. `desktop.SetFullScreen(cx, false)` tam ekrandan çıkar ve pencerenin önceki çerçevesini geri yükler. Web'de bir basma işleyicisinden girin. Ekranı tarayıcı seçer ve `cx.Env().FullScreen()` Esc dahil giriş ve çıkışı izler.

## Ekranlar

`cx.Env().Display()` pencerenin geçerli `core.DisplayInfo` değerini döndürür ve pencere başka bir ekrana taşındığında bağlamaları günceller. `cx.Env().Displays()` platformun bildirdiği ekranları listeler. `RefreshRate` ve `MaxRefreshRate` Hz cinsindendir; kullanılamayan bir hız için sıfırdır. iOS panelin en yüksek değerini bildirir. HarmonyOS pencerenin ekranını, geçerli hızını ve desteklenen en yüksek hızını bildirir. Web geçerli ekranı bildirir ve kare geri çağırma ölçümünü `RefreshRateEstimated` ile işaretler. Testlerde `Displays` ve `DisplayID`'yi `nsgotest.Environment` aracılığıyla ayarlayın.
