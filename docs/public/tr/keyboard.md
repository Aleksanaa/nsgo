---
title: Klavye ve işaretçi
description: Klavye kısayolları ve kaydedilmeleri, tuşları yoklama, fare düğmeleri ve işaretçi kilidi.
group: Platform özellikleri
order: 66
---

## Kısayollar

Uygulama menüsündeki bir düzenleme rolü, `OnSelect` yedeğinden önce odaklanmış düzenleyiciyi alır. macOS'ta Geri Al ve Yinele o düzenleyicinin geçmişini, Kes ise seçimini izler; uygulama etkin değilken de dahil. Düzenleyici yoksa yedek etkin kalır.

iOS'ta, bağlama tetiklenebilirken kısayolu sistemin klavye menüsünde sunmak için `cx.OnKeyWith`'e bir `core.KeyOptions.Title` işlevi verin. `Group`, iPadOS 26 ve sonrasında menüsünü adlandırır. İşlevler uygulamanın kataloğunu okuyabilir; böylece kısayol başlıkları dili izler. Geçerli listeyi incelemek için testlerde `app.KeyCommands()` kullanın.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

Bir kısayol kaydedici, kullanıcının böyle bir tuşu seçmesini sağlar. `Focusable` bir görünümün `OnKeyDown`'ı, odak kendisindeyken basılan her tuşu, uygulamanın bağlamalarından önce, basılı tutulan değiştiricilerle birlikte duyar; tek başına basılan bir değiştirici de dahil. `true` döndürmek tuşu bağlamalardan esirger; böylece Command+S'yi kaydetmek kaydetme yapmaz. `KeyEvent.Shortcut` basışı `OnKey` ve `RegisterHotKey`'in aldığı biçimde yazar; her değiştiriciyi adıyla ("ctrl+shift+k", "alt+space", Command+Shift+K için "shift+meta+k") ve tek başına bir değiştirici için "" olarak. `OnKeyUp`'ı ise bu tuşların her birinin bırakılışını, `OnKeyDown` onu tüketmiş veya odak taşınmış olsa bile, hâlâ basılı tutulan değiştiricilerle birlikte duyar. Her ikisi de macOS, Windows, Linux, web (tarayıcının hiçbir sayfaya vermediği kısayolları kendine sakladığı yer), Apple TV ve `nsgotest` üzerinde çalışır; Android donanım klavyesi olaylarını odaklanmış görünümlere eşzamansız olarak iletir, bu nedenle onların `OnKeyDown` dönüş değeri tuşu tüketemez. iPhone ve iPad donanım tuşlarını yoklamayı destekler. Uygulamanın genel olarak kaydettiği bir kısayol tuşunu görünümden önce alır; bu nedenle bir kaydedici kayıt yaparken onun kaydını kaldırır.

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

## Tuşlar ve fare düğmeleri

Bir oyun veya bir tuval ise tuşları yoklar. `core.KeysDown(cx)` pencerede basılı tutulan tuşları listeler ve `core.KeyHeld(cx, "left")` birinin basılı olup olmadığını söyler: bunlar bir `RequestAnimationFrame` döngüsünün de okuduğu izlenen okumalardır. İlk okuma, platformun o andan itibaren her tuşu bildirmesini sağlar; bu nedenle zaten basılı tutulan bir tuş yeniden basılana kadar bilinmez kalır; bir alana veya web görünümüne ya da bir giriş yöntemi oluştururken yazılan tuşlar hiçbir zaman basılı sayılmaz ve pencere odağı kaybettiğinde hâlâ basılı olan bir tuş o anda bırakılmış olur. `OnKeyUp`'ın çalıştığı yerlerde ve donanım klavyeli iPhone ile iPad'de çalışırlar.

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

Fiziksel bir konuma bağlı bir denetim için `KeyEvent.Code`, `core.KeyCodesDown(cx)` veya `core.KeyCodeHeld(cx, "KeyW")` okuyun. Kod, `KeyboardEvent.code` adlarını kullanır: AZERTY'de QWERTY'nin W konumu `Code: "KeyW"` ve `Key: "z"` değerlerine sahiptir. `core.KeyCodeLabel(cx, "KeyW")` bir istem için etkin düzenin görüntü etiketini verir. iOS, Android, HarmonyOS ve düzen haritası olmayan tarayıcılarda o konumda bildirilen son tuş adını kullanır ve bir tuş görülene kadar boş bir dize döndürür. HarmonyOS, ArkUI hiçbir tarama kodu bildirmediğinden hem konumu hem de tuşu InputKit'in `KeyCode`'undan adlandırır; bu nedenle orada tuş adı henüz QWERTY olmayan bir düzeni izlemez.

Fare düğmeleri için `View.OnMouseDown` ve `View.OnMouseUp`, macOS, Windows, Linux, web ve `nsgotest` üzerinde her düğme (`core.MouseButtonLeft`, `core.MouseButtonRight`, `core.MouseButtonMiddle`, `core.MouseButtonBack`, `core.MouseButtonForward`) için görünümü bir klavye odak durağı yapmadan bir `core.MouseButtonEvent` iletir. `core.MouseButtonsDown(cx)` ve `core.MouseButtonHeld(cx, core.MouseButtonRight)`, pencerede basılı tutulan düğmelerin izlenen okumalarıdır ve pencere odağı kaybettiğinde otomatik olarak temizlenir.

## İşaretçi kilidi

Bir oyun kamerasında veya ekran kenarında devam etmesi gereken bir sürüklemede, ref'i tutan görünüm üzerindeki bir basmadan `ref.LockPointer()`'ı çağırın. Görünüm `OnPointerDelta(dx, dy)` içinde göreli hareket alırken işaretçi yerinde kalır ve gizlenir. Pozitif değerler sağa ve aşağıya hareket eder.

Kilidi serbest bırakmak için döndürülen işlevi çağırın. Escape, pencerenin odağı kaybetmesi ya da görünümün gizlenmesi veya kaldırılması da onu serbest bırakır. Yüzeyin bunu destekleyip desteklemediğini görmek için `cx.Env().CanLockPointer()`'ı denetleyin. Web, basma gibi bir kullanıcı hareketi gerektirir. Wayland'daki Linux, işaretçi kısıtlamalarını ve göreli hareketi destekleyen bir bileşimci gerektirir.
