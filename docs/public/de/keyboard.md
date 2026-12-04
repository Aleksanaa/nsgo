---
title: Tastatur und Zeiger
description: Tastenkürzel und ihre Aufnahme, Tasten abfragen, Maustasten und Zeigersperre.
group: Plattformfunktionen
order: 66
---

## Tastenkürzel

Eine Bearbeitungsrolle im Anwendungsmenü nimmt den fokussierten Editor vor ihrem `OnSelect`-Fallback. Unter macOS folgen Rückgängig und Wiederholen dem Verlauf dieses Editors, und Ausschneiden folgt seiner Auswahl, auch während die App inaktiv ist; ohne Editor bleibt der Fallback aktiviert.

Unter iOS geben Sie `cx.OnKeyWith` eine `core.KeyOptions.Title`-Funktion, um das Tastenkürzel im Tastaturmenü des Systems anzubieten, solange die Bindung auslösen kann. `Group` benennt sein Menü unter iPadOS 26 und höher. Die Funktionen können den Katalog der App lesen, sodass die Titel der Tastenkürzel der Sprache folgen. Verwenden Sie `app.KeyCommands()` in Tests, um die aktuelle Liste zu prüfen.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

Mit einem Kürzel-Rekorder wählt der Benutzer eine solche Taste. Das `OnKeyDown` einer `Focusable`-View hört jede Taste, die gedrückt wird, während sie den Fokus hat, vor den Bindungen der App, mit den gehaltenen Modifikatoren, einschließlich eines allein gedrückten Modifikators; die Rückgabe von `true` hält die Taste von den Bindungen fern, sodass das Aufzeichnen von Command+S nicht speichert. `KeyEvent.Shortcut` schreibt das Drücken so, wie `OnKey` und `RegisterHotKey` es annehmen, jeden Modifikator mit Namen ("ctrl+shift+k", "alt+space", "shift+meta+k" für Command+Shift+K), und "" für einen Modifikator allein. Ihr `OnKeyUp` hört jede dieser Tasten beim Loslassen, auch nachdem `OnKeyDown` sie verbraucht hat oder der Fokus gewechselt ist, mit den noch gehaltenen Modifikatoren. Beide funktionieren unter macOS, Windows, Linux, im Web, wo der Browser die Tastenkürzel behält, die er keiner Seite überlässt, auf Apple TV und in `nsgotest`; Android liefert Hardware-Tastaturereignisse asynchron an fokussierte Views, sodass deren Rückgabewert von `OnKeyDown` die Taste nicht verbrauchen kann. iPhone und iPad unterstützen das Abfragen von Hardwaretasten. Ein Tastenkürzel, das die App global registriert hat, erhält seine Taste vor der View, also hebt ein Rekorder dessen Registrierung auf, während er aufzeichnet.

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

## Tasten und Maustasten

Ein Spiel oder ein Canvas fragt die Tasten stattdessen ab. `core.KeysDown(cx)` listet die im Fenster gehaltenen Tasten auf, und `core.KeyHeld(cx, "left")` sagt, ob eine gehalten wird: verfolgte Lesevorgänge, die auch eine `RequestAnimationFrame`-Schleife liest. Der erste Lesevorgang lässt die Plattform ab dann jede Taste melden, sodass eine bereits gehaltene Taste unbekannt bleibt, bis sie erneut gedrückt wird; Tasten, die in ein Feld oder eine Web-View getippt werden oder während eine Eingabemethode komponiert, werden nie als gehalten geführt, und eine Taste, die noch gehalten wird, wenn das Fenster den Fokus verliert, gilt dann als losgelassen. Sie funktionieren dort, wo `OnKeyUp` funktioniert, sowie auf iPhone und iPad mit einer Hardware-Tastatur.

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

Für ein Steuerelement, das an eine physische Position gebunden ist, lesen Sie `KeyEvent.Code`, `core.KeyCodesDown(cx)` oder `core.KeyCodeHeld(cx, "KeyW")`. Der Code verwendet `KeyboardEvent.code`-Namen: Auf AZERTY hat die QWERTY-Position W `Code: "KeyW"` und `Key: "z"`. `core.KeyCodeLabel(cx, "KeyW")` liefert die Anzeigebeschriftung des aktiven Layouts für eine Eingabeaufforderung. Unter iOS, Android, HarmonyOS und in Browsern ohne Layout-Map verwendet es den zuletzt an dieser Position gemeldeten Tastennamen und gibt eine leere Zeichenkette zurück, bis eine Taste gesehen wurde. HarmonyOS benennt sowohl die Position als auch die Taste anhand des `KeyCode` von InputKit, da ArkUI keinen Scancode meldet, sodass der Tastenname dort einem Nicht-QWERTY-Layout noch nicht folgt.

Für Maustasten liefern `View.OnMouseDown` und `View.OnMouseUp` ein `core.MouseButtonEvent` für jede Taste (`core.MouseButtonLeft`, `core.MouseButtonRight`, `core.MouseButtonMiddle`, `core.MouseButtonBack`, `core.MouseButtonForward`) unter macOS, Windows, Linux, im Web und in `nsgotest`, ohne die View zu einem Tastaturfokus-Stopp zu machen. `core.MouseButtonsDown(cx)` und `core.MouseButtonHeld(cx, core.MouseButtonRight)` sind verfolgte Lesevorgänge der im Fenster gehaltenen Tasten, die automatisch zurückgesetzt werden, wenn das Fenster den Fokus verliert.

## Zeigersperre

Bei einer Spielkamera oder einem Ziehen, das am Bildschirmrand weitergehen muss, rufen Sie `ref.LockPointer()` aus einem Drücken auf der View auf, die die Ref hält. Der Zeiger bleibt an seinem Platz und ist verborgen, während die View relative Bewegungen in `OnPointerDelta(dx, dy)` erhält. Positive Werte bewegen nach rechts und unten.

Rufen Sie die zurückgegebene Funktion auf, um die Sperre aufzuheben. Escape, ein Fenster, das den Fokus verliert, oder das Ausblenden oder Entfernen der View heben sie ebenfalls auf. Prüfen Sie `cx.Env().CanLockPointer()`, um zu sehen, ob die Oberfläche sie unterstützt. Das Web verlangt eine Benutzergeste wie ein Drücken. Linux unter Wayland verlangt einen Compositor, der Zeigerbeschränkungen und relative Bewegung unterstützt.
