---
title: Klavye ve işaretçi
description: Klavye kısayolları, kısayol kaydediciler, tuş yoklama, fare düğmeleri ve işaretçi kilidi.
group: Platform özellikleri
order: 64
---

## Kısayollar

`cx.OnKey`, sahibi gösterildiği sürece bir kısayol bağlar. Tuş dizileri de çalışır:

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod`, Apple platformlarında Command, başka yerlerde Control'dür.
- `cx.OnKeyWith`, kısayolu iPad'in klavye menüsünde listeleyen bir `Title` gibi seçenekler alır.
- `cx.KeyLabel` bir kısayolu platformun biçiminde yazar, örneğin `⌘K` veya `Ctrl+K`.
- Uygulama menüsünün Düzen öğeleri odaklanmış alana etki eder.

## Kısayol kaydetmek

`Focusable` bir görünümün `OnKeyDown`'ı her tuşu önce duyar; `true` döndürmek onu uygulamanın bağlamalarından uzak tutar. `KeyEvent.Shortcut()` basışı `OnKey`'in aldığı biçimde yazar:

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

Oyunlar bunun yerine tuşları yoklar: `core.KeyHeld(cx, "left")` ve `core.KeysDown(cx)` bir kare döngüsünde basılı tutulanı okur:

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

- `core.KeyCodeHeld(cx, "KeyW")` düzen ne olursa olsun fiziksel bir konumu okur; `core.KeyCodeLabel` onun kullanıcının klavyesindeki etiketini verir.
- `View.OnMouseDown` ve `OnMouseUp` masaüstünde ve web'de her fare düğmesini bildirir; `core.MouseButtonHeld` onları yoklar.

## İşaretçi kilidi

Bir oyun kamerası için bir basıştan `ref.LockPointer()` çağırın. İşaretçi gizlenir ve yerinde kalır, `OnPointerDelta(dx, dy)` hareketi bildirir. Serbest bırakmak için döndürülen fonksiyonu çağırın; Escape de `OnPointerUnlock`'u çağırarak serbest bırakır. `cx.Env().CanLockPointer()` desteklenip desteklenmediğini söyler.
