---
title: Confronto con altri framework
description: Dove si colloca NSGo accanto a NSH, MyGo e altri framework di interfaccia, e a cosa rinuncia.
order: 2
---

NSGo fa tre scelte: le app si scrivono in Go, ogni piattaforma le disegna con le proprie viste, e un solo codice copre telefoni, desktop e web.

## In breve

| Framework | Linguaggio | Disegna con | Target |
| --- | --- | --- | --- |
| NSGo | Go; TSX con NSGo TSX | Le viste di ogni piattaforma | iOS, App Clip, tvOS, watchOS, Android, macOS, Windows, Linux, web; HarmonyOS, miniprogrammi e minigiochi in via sperimentale |
| [NSH](https://nsh.dev) | Rust, TSX | Le viste di ogni piattaforma | iOS, Android, macOS, Windows, Linux, web, app GPUI, terminali; HarmonyOS e miniprogrammi WeChat tramite piattaforme della community |
| [MyGo](https://github.com/egoist/mygo) | Go, pagine web | Il proprio renderer GPU, o la webview di sistema | macOS, Windows, Linux, web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Il proprio renderer | Desktop, telefoni, web |
| [Wails](https://wails.io) | Go, pagine web | La webview di sistema | Desktop |
| [Flutter](https://flutter.dev) | Dart | Il proprio renderer | Telefoni, desktop, web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Il proprio renderer; Compose su Android | Telefoni, desktop, web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | Le viste di ogni piattaforma | iOS, Android; altri tramite piattaforme della community |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | I controlli di ogni piattaforma | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Il proprio renderer | Desktop, telefoni, web |
| [Qt](https://www.qt.io) | C++, QML | Il proprio renderer | Desktop, telefoni, dispositivi embedded |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Pagine web; Rust per Tauri | Un Chromium incluso; la webview di sistema per Tauri | Desktop; telefoni per Tauri |

## Punti di forza

- **Viste native.** Testo, input, selezione, scorrimento, accessibilità e menu sono quelli della piattaforma.
- **Piccolo e veloce.** Nei [benchmark](https://nsgo.dev/benchmarks/), un'app contatore occupa circa 8 MB su desktop e si avvia più in fretta.
- **Solo Go.** Niente C, niente cgo e nessun motore JavaScript.
- **Ogni piattaforma da un Mac.** Go e Xcode compilano ogni target, senza Android SDK né toolchain Windows.
- **Un comando per ogni file di rilascio**: installer firmati, pacchetti per gli store e [aggiornamenti](building/publishing.md#aggiornamenti) ([compilazione](building/index.md)).
- **Incorporabile** in app iOS, Android, desktop e web esistenti ([incorporamento](embedding.md)).
- **Un ciclo veloce.** Salvare ricompila e riavvia l'app ([esecuzione e debug](debugging.md)).
- **Un'unica serie di test** che agiscono come un utente, senza finestra o su ogni piattaforma ([test](testing.md)).
- **Integrati**: [localizzazione](localization.md), [shader in Go](canvas.md#shader) e TSX tramite [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Punti deboli

- **Giovane.** L'API non è ancora stabile; vedi la [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
- **Un ecosistema piccolo** di componenti, esempi e risposte.
- **Le piattaforme differiscono un po'**, come fanno le viste native, quindi verifica l'app su ognuna.
- **Il TSX è interpretato**, più lento dei motori di React Native o Electron.

## NSH

NSGo porta il design di NSH ([stato](index.md#stato)).

- **Scegli NSGo** per usare Go invece di Rust o TSX, compilare tutto da un Mac, o per ciò che NSGo aggiunge: shader in Go, icone, un terminale, finestre, icone nella barra di sistema e la `ui` stilizzata.
- **Scegli NSH** per un progetto più maturo, il suo backend GPUI o Android a 32 bit.

## MyGo

Entrambi sono Go senza cgo. MyGo disegna la propria interfaccia sulla GPU a ogni frame; NSGo aggiorna viste native.

- **Scegli MyGo** per app desktop identiche ovunque, o finestre di pagine web che chiamano Go.
- **Scegli NSGo** anche per i telefoni, e per testo, input e accessibilità nativi.

## Altri

- **Fyne e Gio** (Go) disegnano tutto da sé e non sembrano nativi.
- **Wails** (Go) mostra una pagina web nella webview di sistema, solo su desktop.
- **Flutter e Compose Multiplatform** disegnano ogni pixel: maturi e identici ovunque, ma non nativi.
- **React Native** guida anch'esso viste native, con l'ecosistema più ampio, centrato su telefoni e JavaScript.
- **.NET MAUI** avvolge controlli nativi in C#, senza Linux né web. **Avalonia** disegna da sé.
- **Qt** è maturo e arriva ai dispositivi embedded, in C++ o QML.
- **Electron e Tauri** mostrano pagine web, a costo di memoria e di un'aria da web.

## Come scegliere

Scegli NSGo per un'app nativa su telefoni, desktop e web da un solo codice Go, se un progetto giovane ti va bene. Per rilasciare presto su un'API stabile, scegli un framework maturo: Flutter o React Native per i telefoni, Wails o Tauri per i desktop.
