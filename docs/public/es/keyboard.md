---
title: Teclado y puntero
description: Atajos de teclado y cómo grabarlos, consulta de teclas, botones del ratón y bloqueo del puntero.
group: Funciones de plataforma
order: 66
---

## Atajos

Un rol de edición en el menú de la aplicación toma el editor enfocado antes que su alternativa `OnSelect`. En macOS, Deshacer y Rehacer siguen el historial de ese editor, y Cortar sigue su selección, incluso mientras la aplicación está inactiva; sin editor, la alternativa permanece habilitada.

En iOS, da a `cx.OnKeyWith` una función `core.KeyOptions.Title` para ofrecer el atajo en el menú de teclado del sistema mientras el vínculo puede activarse. `Group` da nombre a su menú en iPadOS 26 y posterior. Las funciones pueden leer el catálogo de la aplicación para que los títulos de los atajos sigan el idioma. Usa `app.KeyCommands()` en las pruebas para inspeccionar la lista actual.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

Un grabador de atajos permite al usuario elegir una tecla así. El `OnKeyDown` de una vista `Focusable` oye cada tecla que se pulsa mientras tiene el foco, antes que los vínculos de la aplicación, con los modificadores mantenidos, incluido un modificador pulsado solo; devolver `true` retiene la tecla de los vínculos, de modo que grabar Comando+S no guarda. `KeyEvent.Shortcut` escribe la pulsación tal como la aceptan `OnKey` y `RegisterHotKey`, cada modificador por su nombre ("ctrl+shift+k", "alt+space", "shift+meta+k" para Comando+Mayús+K), y "" para un modificador solo. Su `OnKeyUp` oye cómo se suelta cada una de esas teclas, incluso después de que `OnKeyDown` la consumiera o el foco se moviera, con los modificadores aún mantenidos. Ambos funcionan en macOS, Windows, Linux, la web, donde el navegador se reserva los atajos que no cede a ninguna página, Apple TV y en `nsgotest`; Android entrega los eventos del teclado físico a las vistas enfocadas de forma asíncrona, así que el valor devuelto por su `OnKeyDown` no puede consumir la tecla. iPhone y iPad admiten la consulta de teclas físicas. Un atajo que la aplicación registró globalmente toma su tecla antes que la vista, así que un grabador lo anula mientras graba.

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

Un juego o un lienzo consulta las teclas en su lugar. `core.KeysDown(cx)` enumera las teclas mantenidas en la ventana y `core.KeyHeld(cx, "left")` indica si una lo está: lecturas con seguimiento, que también lee un bucle de `RequestAnimationFrame`. La primera lectura hace que la plataforma informe de cada tecla a partir de ese momento, de modo que una tecla ya mantenida sigue siendo desconocida hasta que se pulsa de nuevo; las teclas escritas en un campo o en una vista web, o mientras compone un método de entrada, nunca están mantenidas, y una tecla que sigue mantenida cuando la ventana pierde el foco se suelta en ese momento. Funcionan donde funciona `OnKeyUp` y en iPhone y iPad con un teclado físico.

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

Para un control ligado a una posición física, lee `KeyEvent.Code`, `core.KeyCodesDown(cx)` o `core.KeyCodeHeld(cx, "KeyW")`. El código usa los nombres de `KeyboardEvent.code`: en AZERTY, la posición de la W de QWERTY tiene `Code: "KeyW"` y `Key: "z"`. `core.KeyCodeLabel(cx, "KeyW")` da la etiqueta visible de la distribución activa para un mensaje. En iOS, Android, HarmonyOS y navegadores sin mapa de distribución, usa el último nombre de tecla notificado en esa posición y devuelve una cadena vacía hasta que se ve una tecla. HarmonyOS nombra tanto la posición como la tecla a partir del `KeyCode` de InputKit, ya que ArkUI no informa de ningún código de exploración, así que allí el nombre de la tecla aún no sigue una distribución distinta de QWERTY.

Para los botones del ratón, `View.OnMouseDown` y `View.OnMouseUp` entregan un `core.MouseButtonEvent` para cada botón (`core.MouseButtonLeft`, `core.MouseButtonRight`, `core.MouseButtonMiddle`, `core.MouseButtonBack`, `core.MouseButtonForward`) en macOS, Windows, Linux, la web y `nsgotest`, sin convertir la vista en una parada de foco del teclado. `core.MouseButtonsDown(cx)` y `core.MouseButtonHeld(cx, core.MouseButtonRight)` son lecturas con seguimiento de los botones mantenidos en la ventana, que se borran automáticamente cuando la ventana pierde el foco.

## Bloqueo del puntero

En una cámara de juego o un arrastre que debe continuar en el borde de la pantalla, llama a `ref.LockPointer()` desde una pulsación en la vista que tiene la ref. El puntero permanece en su sitio y oculto mientras la vista recibe el movimiento relativo en `OnPointerDelta(dx, dy)`. Los valores positivos se mueven hacia la derecha y hacia abajo.

Llama a la función devuelta para liberar el bloqueo. Escape, una ventana que pierde el foco, u ocultar o eliminar la vista también lo liberan. Comprueba `cx.Env().CanLockPointer()` para ver si la superficie lo admite. La web requiere un gesto del usuario, como una pulsación. Linux en Wayland requiere un compositor que admita restricciones del puntero y movimiento relativo.
