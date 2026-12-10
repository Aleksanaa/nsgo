---
title: Comparaison avec d'autres frameworks
description: La place de NSGo à côté de NSH, MyGo et d'autres frameworks d'interface, et ce à quoi il renonce.
order: 2
---

NSGo fait trois choix : les applications s'écrivent en Go, chaque plateforme les dessine avec ses propres vues, et un seul code couvre téléphones, ordinateurs et web.

## En un coup d'œil

| Framework | Langage | Dessine avec | Cibles |
| --- | --- | --- | --- |
| NSGo | Go ; TSX avec NSGo TSX | Les vues de chaque plateforme | iOS, App Clips, tvOS, watchOS, Android, macOS, Windows, Linux, web ; HarmonyOS, mini-programmes et mini-jeux, en expérimental |
| [NSH](https://nsh.dev) | Rust, TSX | Les vues de chaque plateforme | iOS, Android, macOS, Windows, Linux, web, applications GPUI, terminaux ; HarmonyOS et mini-programmes WeChat via des plateformes communautaires |
| [MyGo](https://github.com/egoist/mygo) | Go, pages web | Son propre moteur GPU, ou la webview du système | macOS, Windows, Linux, iOS, Android, web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Leur propre moteur de rendu | Ordinateurs, téléphones, web |
| [Wails](https://wails.io) | Go, pages web | La webview du système | Ordinateurs ; iOS, Android et compilations serveur web en expérimental dans la v3 |
| [Flutter](https://flutter.dev) | Dart | Son propre moteur de rendu | Téléphones, ordinateurs, web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Son propre moteur ; Compose sur Android | Téléphones, ordinateurs, web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | Les vues de chaque plateforme | iOS, Android ; les autres via des plateformes communautaires |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | Les contrôles de chaque plateforme | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Son propre moteur de rendu | Ordinateurs, téléphones, web |
| [Qt](https://www.qt.io) | C++, QML | Son propre moteur de rendu | Ordinateurs, téléphones, web (WebAssembly), appareils embarqués |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Pages web ; Rust pour Tauri | Un Chromium embarqué ; la webview du système pour Tauri | Ordinateurs ; téléphones pour Tauri |

## Points forts

- **Vues natives.** Texte, saisie, sélection, défilement, accessibilité et menus sont ceux de la plateforme.
- **Léger et rapide.** Dans les [benchmarks](https://nsgo.dev/benchmarks/), une application compteur pèse environ 8 Mo sur ordinateur et démarre le plus vite.
- **Seulement Go.** Pas de C, pas de cgo, pas de moteur JavaScript.
- **Toutes les plateformes depuis un Mac.** Go et Xcode compilent chaque cible, sans SDK Android ni chaîne d'outils Windows.
- **Une commande pour chaque fichier de publication** : installeurs signés, paquets de store et [mises à jour](building/publishing.md#mises-à-jour) ([compilation](building/index.md)).
- **Intégrable** dans des applications iOS, Android, de bureau et web existantes ([intégration](embedding.md)).
- **Une boucle rapide.** Enregistrer recompile et relance l'application ([exécution et débogage](debugging.md)).
- **Une seule suite de tests** qui agissent comme un utilisateur, sans fenêtre ou sur chaque plateforme ([tests](testing.md)).
- **Intégrés** : [localisation](localization.md), [shaders en Go](canvas.md#shaders), et TSX via [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
- **Jeux 2D et 3D.** [NSGo Game](https://nsgo.dev/game/) développe des jeux 2D et 3D multiplateformes en Go pour macOS, iOS, Windows, Linux, Android, le web, ainsi que les [mini-jeux](building/mini-games.md) WeChat et Douyin.
- **Mini-programmes.** Compilez pour WeChat, QQ, Alipay et Douyin, avec découpage automatique des gros modules WebAssembly en sous-paquets pour respecter la limite de 2 Mo du paquet principal ([mini-programmes](building/mini-programs.md)).

## Points faibles

- **Un petit écosystème** de composants, d'exemples et de réponses.
- **Les plateformes diffèrent un peu**, comme les vues natives, donc vérifiez votre application sur chacune.
- **Le TSX est interprété**, plus lent que les moteurs de React Native ou d'Electron.

## NSH

NSGo porte la conception de NSH ([statut](index.md#statut)).

- **Choisissez NSGo** pour Go plutôt que Rust ou TSX, pour tout compiler depuis un Mac, ou pour ce que NSGo ajoute : shaders en Go, icônes, terminal, fenêtres, icônes de barre d'état et le `ui` stylé.
- **Choisissez NSH** pour un projet plus mûr, son backend GPUI ou Android 32 bits.

## MyGo

Les deux sont du Go sans cgo et couvrent ordinateurs, téléphones et web. MyGo dessine sa propre interface sur le GPU à chaque image ou héberge des pages web dans la webview du système ; NSGo met à jour des vues natives de la plateforme.

- **Choisissez MyGo** pour des applications identiques partout sur le GPU, ou des vues de pages web qui appellent Go.
- **Choisissez NSGo** pour des vues natives de plateforme avec texte, saisie et accessibilité du système, des [mini-programmes](building/mini-programs.md) et [mini-jeux](building/mini-games.md), ou des jeux 2D et 3D multiplateformes avec [NSGo Game](https://nsgo.dev/game/).

## Les autres

- **Fyne et Gio** (Go) dessinent tout eux-mêmes et n'ont pas l'air natifs.
- **Wails** (Go) affiche une page web dans la webview du système sur ordinateur, avec un support expérimental d'iOS, d'Android et des compilations serveur web dans la v3.
- **Flutter et Compose Multiplatform** dessinent chaque pixel : mûrs et identiques partout, mais pas natifs.
- **React Native** pilote aussi des vues natives, avec le plus grand écosystème, centré sur les téléphones et JavaScript.
- **.NET MAUI** enveloppe des contrôles natifs en C#, sans Linux ni web. **Avalonia** se dessine lui-même.
- **Qt** est mûr et atteint les ordinateurs, les téléphones, le web (WebAssembly) et les appareils embarqués, en C++ ou QML.
- **Electron et Tauri** affichent des pages web, au prix de la mémoire et d'un ressenti web.

## Choisir

Choisissez NSGo pour une application native sur téléphones, ordinateurs et web à partir d'un seul code Go, si un projet jeune vous convient. Pour livrer bientôt sur une API stable, prenez un framework mûr : Flutter ou React Native pour les téléphones, Wails ou Tauri pour les ordinateurs.
