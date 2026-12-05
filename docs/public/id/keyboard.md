---
title: Keyboard dan penunjuk
description: Pintasan keyboard, perekam pintasan, membaca tombol, tombol mouse, dan kunci penunjuk.
group: Fitur platform
order: 64
---

## Pintasan

`cx.OnKey` mengikat pintasan selama pemiliknya tampil. Urutan tombol juga berfungsi:

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` adalah Command di platform Apple dan Control di tempat lain.
- `cx.OnKeyWith` menerima opsi, seperti `Title` yang mencantumkan pintasan di menu keyboard iPad.
- `cx.KeyLabel` menulis pintasan dengan cara platform, seperti `⌘K` atau `Ctrl+K`.
- Item Edit di menu aplikasi bertindak pada kolom yang fokus.

## Merekam pintasan

`OnKeyDown` milik view `Focusable` mendengar setiap tombol lebih dulu; mengembalikan `true` menjauhkannya dari pengikatan aplikasi. `KeyEvent.Shortcut()` menulis tekanan dalam bentuk yang diterima `OnKey`:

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

## Tombol dan tombol mouse

Game membaca tombol secara langsung: `core.KeyHeld(cx, "left")` dan `core.KeysDown(cx)` membaca yang sedang ditahan, di loop frame:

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

- `core.KeyCodeHeld(cx, "KeyW")` membaca posisi fisik, apa pun tata letaknya; `core.KeyCodeLabel` memberi labelnya di keyboard pengguna.
- `View.OnMouseDown` dan `OnMouseUp` melaporkan setiap tombol mouse di desktop dan web; `core.MouseButtonHeld` membacanya.

## Kunci penunjuk

Untuk kamera game, panggil `ref.LockPointer()` dari sebuah tekanan. Penunjuk tersembunyi dan diam, dan `OnPointerDelta(dx, dy)` melaporkan gerakan. Panggil fungsi yang dikembalikan untuk melepasnya; Escape juga melepasnya, memanggil `OnPointerUnlock`. `cx.Env().CanLockPointer()` memberi tahu apakah didukung.
