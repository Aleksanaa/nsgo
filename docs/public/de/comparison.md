---
title: Vergleich mit anderen Frameworks
description: Wo NSGo neben NSH, MyGo und anderen UI-Frameworks steht und worauf es verzichtet.
order: 2
---

NSGo trifft drei Entscheidungen: Apps werden in Go geschrieben, jede Plattform zeichnet sie mit ihren eigenen Views, und eine Codebasis deckt Telefone, Desktops und das Web ab.

## Auf einen Blick

| Framework | Sprache | Zeichnet mit | Ziele |
| --- | --- | --- | --- |
| NSGo | Go; TSX mit NSGo TSX | Den Views jeder Plattform | iOS, App Clips, tvOS, watchOS, Android, macOS, Windows, Linux, Web; HarmonyOS, Miniprogramme und Minispiele experimentell |
| [NSH](https://nsh.dev) | Rust, TSX | Den Views jeder Plattform | iOS, Android, macOS, Windows, Linux, Web, GPUI-Apps, Terminals; HarmonyOS und WeChat-Miniprogramme über Community-Plattformen |
| [MyGo](https://github.com/egoist/mygo) | Go, Webseiten | Eigenem GPU-Renderer oder der System-Webview | macOS, Windows, Linux, iOS, Android, Web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Eigenem Renderer | Desktops, Telefone, Web |
| [Wails](https://wails.io) | Go, Webseiten | Der System-Webview | Desktops; experimentell iOS, Android und Webserver-Builds in v3 |
| [Flutter](https://flutter.dev) | Dart | Eigenem Renderer | Telefone, Desktops, Web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Eigenem Renderer; Compose auf Android | Telefone, Desktops, Web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | Den Views jeder Plattform | iOS, Android; andere über Community-Plattformen |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | Den Steuerelementen jeder Plattform | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Eigenem Renderer | Desktops, Telefone, Web |
| [Qt](https://www.qt.io) | C++, QML | Eigenem Renderer | Desktops, Telefone, Web (WebAssembly), eingebettete Geräte |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Webseiten; Rust für Tauri | Einem gebündelten Chromium; der System-Webview bei Tauri | Desktops; Telefone bei Tauri |

## Stärken

- **Native Views.** Text, Eingabe, Auswahl, Scrollen, Barrierefreiheit und Menüs sind die der Plattform.
- **Klein und schnell.** In den [Benchmarks](https://nsgo.dev/benchmarks/) ist eine Zähler-App auf Desktops etwa 8 MB groß und startet am schnellsten.
- **Nur Go.** Kein C, kein cgo und keine JavaScript-Engine.
- **Jede Plattform von einem Mac.** Go und Xcode bauen jedes Ziel, ohne Android-SDK oder Windows-Toolchain.
- **Ein Befehl für jede Release-Datei**: signierte Installer, Store-Pakete und [Updates](building/publishing.md#updates) ([Erstellen](building/index.md)).
- **Einbettbar** in bestehende iOS-, Android-, Desktop- und Web-Apps ([Einbetten](embedding.md)).
- **Eine schnelle Schleife.** Speichern baut die App neu und startet sie neu ([Ausführen und Debuggen](debugging.md)).
- **Ein Satz Tests**, die wie Nutzer handeln, ohne Fenster oder auf jeder Plattform ([Testen](testing.md)).
- **Eingebaut**: [Lokalisierung](localization.md), [Shader in Go](canvas.md#shader) und TSX über [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
- **2D- und 3D-Spiele.** [NSGo Game](https://nsgo.dev/game/) entwickelt plattformübergreifende 2D- und 3D-Spiele in Go für macOS, iOS, Windows, Linux, Android, das Web sowie WeChat- und Douyin-[Minispiele](building/mini-games.md).
- **Miniprogramme.** Baue für WeChat, QQ, Alipay und Douyin, mit automatischer WebAssembly-Aufteilung auf Unterpakete, um das 2-MB-Limit des Hauptpakets einzuhalten ([Miniprogramme](building/mini-programs.md)).

## Schwächen

- **Ein kleines Ökosystem** an Komponenten, Beispielen und Antworten.
- **Plattformen unterscheiden sich etwas**, wie native Views eben, also prüfe deine App auf jeder.
- **TSX wird interpretiert**, langsamer als die Engines von React Native oder Electron.

## NSH

NSGo überträgt das Design von NSH ([Status](index.md#status)).

- **Wähle NSGo** für Go statt Rust oder TSX, um alles von einem Mac zu bauen, oder für das, was NSGo ergänzt: Go-Shader, Icons, ein Terminal, Fenster, Tray-Icons und das gestylte `ui`.
- **Wähle NSH** für ein reiferes Projekt, sein GPUI-Backend oder 32-Bit-Android.

## MyGo

Beide sind Go ohne cgo und decken Desktops, Telefone und das Web ab. MyGo zeichnet seine eigene UI in jedem Frame auf der GPU oder zeigt Webseiten in der System-Webview; NSGo aktualisiert native Plattform-Views.

- **Wähle MyGo** für Apps, die auf der GPU überall gleich aussehen, oder Webseiten-Views, die Go aufrufen.
- **Wähle NSGo** für native Plattform-Views mit nativem Text, nativer Eingabe und Barrierefreiheit, für [Miniprogramme](building/mini-programs.md) und [Minispiele](building/mini-games.md) oder für plattformübergreifende 2D- und 3D-Spiele mit [NSGo Game](https://nsgo.dev/game/).

## Andere

- **Fyne und Gio** (Go) zeichnen alles selbst und wirken nicht nativ.
- **Wails** (Go) zeigt eine Webseite in der System-Webview auf Desktops, mit experimentellen iOS-, Android- und Webserver-Builds in v3.
- **Flutter und Compose Multiplatform** zeichnen jedes Pixel: ausgereift und überall gleich, aber nicht nativ.
- **React Native** steuert ebenfalls native Views, mit dem größten Ökosystem, auf Telefone und JavaScript ausgerichtet.
- **.NET MAUI** kapselt native Steuerelemente in C#, ohne Linux und Web. **Avalonia** zeichnet selbst.
- **Qt** ist ausgereift und erreicht Desktops, Telefone, das Web (WebAssembly) und eingebettete Geräte, in C++ oder QML.
- **Electron und Tauri** zeigen Webseiten, auf Kosten von Speicher und einem Web-Gefühl.

## Auswahl

Wähle NSGo für eine native App auf Telefonen, Desktops und im Web aus einer Go-Codebasis, wenn ein junges Projekt für dich passt. Um bald auf einer stabilen API auszuliefern, nimm ein ausgereiftes Framework: Flutter oder React Native für Telefone, Wails oder Tauri für Desktops.
