---
title: Teclado y puntero
description: Atajos de teclado, grabadores de atajos, sondeo de teclas, botones del ratón y bloqueo del puntero.
group: Funciones de plataforma
order: 64
---

## Atajos

`cx.OnKey` vincula un atajo mientras se muestra su propietario. Las secuencias de pulsaciones también funcionan:

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` es Comando en plataformas Apple y Control en el resto.
- `cx.OnKeyWith` acepta opciones, como un `Title` que lista el atajo en el menú de teclado del iPad.
- `cx.KeyLabel` escribe un atajo al estilo de la plataforma, como `⌘K` o `Ctrl+K`.
- Los elementos de edición del menú de la aplicación actúan sobre el campo enfocado.

## Grabar un atajo

El `OnKeyDown` de una vista `Focusable` oye cada tecla primero; devolver `true` la aparta de los atajos de la app. `KeyEvent.Shortcut()` escribe la pulsación tal como la acepta `OnKey`:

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

## Teclas y botones del ratón

Los juegos sondean las teclas: `core.KeyHeld(cx, "left")` y `core.KeysDown(cx)` leen lo que está pulsado, en un bucle de fotogramas:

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

- `core.KeyCodeHeld(cx, "KeyW")` lee una posición física, sea cual sea la distribución; `core.KeyCodeLabel` da su etiqueta en el teclado del usuario.
- `View.OnMouseDown` y `OnMouseUp` informan de cada botón del ratón en escritorio y web; `core.MouseButtonHeld` los sondea.

## Bloqueo del puntero

Para una cámara de juego, llama a `ref.LockPointer()` desde una pulsación. El puntero se oculta y se queda quieto, y `OnPointerDelta(dx, dy)` informa del movimiento. Llama a la función devuelta para liberarlo; Escape también lo libera, llamando a `OnPointerUnlock`. `cx.Env().CanLockPointer()` dice si se admite.
