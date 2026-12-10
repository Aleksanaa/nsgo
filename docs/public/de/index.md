---
title: Einführung
description: Was NSGo ist, worauf es läuft und wo man anfängt.
order: 1
---

NSGo ist ein plattformübergreifendes natives UI-Framework in Go. Du schreibst eine App einmal, in Go, und jede Plattform zeichnet sie mit ihren eigenen Views.

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

Eine App ist ein Go-main-Paket. Komponenten geben Elemente zurück, etwa Views, Text und die Steuerelemente von `ui`. Zustand lebt in Signalen, und nur was ein Signal liest, aktualisiert sich, wenn es sich ändert. Dieselbe App lässt sich mit [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) auch in TSX mit Tailwind-Klassen schreiben.

## Wo es läuft

| Plattform | Zeichnet mit |
| --- | --- |
| iOS und App Clips | UIKit und Core Text |
| tvOS | UIKit, gesteuert über den Fokus der Fernbedienung |
| watchOS | SwiftUI und Core Graphics |
| Android | Android-Views |
| macOS | AppKit und Core Text |
| Windows | Direct2D und DirectWrite |
| Linux | GTK 4, Pango und Cairo |
| Web | DOM-Elemente, aus WebAssembly |
| HarmonyOS, experimentell | ArkUI |
| [Miniprogramme](building/mini-programs.md), experimentell | Die Views von WeChat, QQ, Alipay und Douyin |
| [Minispiele](building/mini-games.md), experimentell | Eine Leinwand, auf die Go seine Views malt |

Jedes Ziel baut auf einem Mac mit Go; die von Apple brauchen zusätzlich Xcode. Das Werkzeug `nsgo` erstellt, startet, testet und paketiert Apps. Bei Miniprogrammen teilt `nsgo build` große WebAssembly-Module automatisch auf Unterpakete auf, um das 2-MB-Limit des Hauptpakets einzuhalten.

Für 2D- und 3D-Spiele erstellt [NSGo Game](https://nsgo.dev/game/) plattformübergreifende Spiele in Go für macOS, iOS, Windows, Linux, Android, das Web sowie WeChat- und Douyin-[Minispiele](building/mini-games.md).

Eine Go-Engine besitzt die App: ihren Zustand, ihre Stile, ihr Layout und ihren Text. Jede Aktualisierung erzeugt einen Stapel Änderungen, den ein schlankes Backend auf die Views der Plattform anwendet.

## Status

Was als Nächstes geplant ist, steht in der [Roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md). NSGo überträgt das Design von [Native Shell](https://github.com/longbridge/nsh) nach Go.

## Wo man anfängt

Lies in dieser Reihenfolge; jeder Schritt braucht nur die vorherigen.

1. **[Einrichtung](getting-started.md)**: `nsgo` installieren, eine App erstellen und starten.
2. **[Eine Todo-App](tutorials/todo.md)**: Zustand, eine Liste und ein Test, in etwa zehn Minuten. Danach [eine Notizen-App](tutorials/notes.md) und [eine Liste aus dem Netzwerk](tutorials/repos.md).
3. **Kernkonzepte**: zuerst [Komponenten und Zustand](components.md), [Layout](layout.md) und [Stile](styles.md), den Rest nach Bedarf.
4. **[Komponenten](ui.md)**: die Steuerelemente von `ui`, mit Live-Demos. `base` enthält dieselben Steuerelemente ohne Aussehen, für Komponentenautoren.
5. **[Ausführen und Debuggen](debugging.md)** und **[Testen](testing.md)**.
6. **Plattformfunktionen** wie [Dateien](files.md), [Netzwerk](networking.md) und [Benachrichtigungen](notifications.md), wenn deine App sie braucht.
7. **[Erstellen und veröffentlichen](building/index.md)**: Pakete, Signieren, Stores und das Web.

Komponenten für die Apps anderer schreiben steht unter [Komponenten schreiben](authoring/index.md), die Arbeit an NSGo selbst unter [Mitwirken](contributing.md). Die [Live-Demo](https://nsgo.dev/gallery/) zeigt jede Komponente im Browser.

In Codebeispielen ist `cx` der `*core.Scope`, den eine Komponente erhält, und ein Block ist ein Ausschnitt einer Komponente, sofern die Seite nichts anderes sagt.
