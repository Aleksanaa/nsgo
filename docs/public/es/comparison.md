---
title: Comparación con otros frameworks
description: Dónde encaja NSGo junto a NSH, MyGo y otros frameworks de interfaz, y a qué renuncia.
order: 2
---

NSGo toma tres decisiones: las apps se escriben en Go, cada plataforma las dibuja con sus propias vistas, y una sola base de código cubre teléfonos, escritorios y la web.

## De un vistazo

| Framework | Lenguaje | Dibuja con | Destinos |
| --- | --- | --- | --- |
| NSGo | Go; TSX ([NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)) | Las vistas de cada plataforma | iOS, App Clips, tvOS, watchOS, Android, macOS, Windows, Linux, web; HarmonyOS, miniprogramas y minijuegos, de forma experimental |
| [NSH](https://nsh.dev) | Rust, TSX | Las vistas de cada plataforma | iOS, Android, macOS, Windows, Linux, web, aplicaciones GPUI, terminales; HarmonyOS y miniprogramas de WeChat a través de plataformas de la comunidad |
| [MyGo](https://github.com/egoist/mygo) | Go, páginas web | Su propio renderizador GPU, o la vista web del sistema | macOS, Windows, Linux, iOS, Android, web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Su propio renderizador | Escritorios, teléfonos, web |
| [Wails](https://wails.io) | Go, páginas web | La vista web del sistema | Escritorios; soporte experimental para iOS, Android y compilaciones de servidor web en v3 |
| [Flutter](https://flutter.dev) | Dart | Su propio renderizador | Teléfonos, escritorios, web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Su propio renderizador; Compose de Android | Teléfonos, escritorios, web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | Las vistas de cada plataforma | iOS, Android; otros a través de plataformas de la comunidad |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | Los controles de cada plataforma | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Su propio renderizador | Escritorios, teléfonos, web |
| [Qt](https://www.qt.io) | C++, QML | Su propio renderizador | Escritorios, teléfonos, web (WebAssembly), dispositivos integrados |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Páginas web; Rust para Tauri | Un Chromium empaquetado; la vista web del sistema para Tauri | Escritorios; teléfonos para Tauri |

## Puntos fuertes

- **Vistas nativas.** Texto, entrada, selección, desplazamiento, accesibilidad y menús son los de la plataforma.
- **Pequeño y rápido.** En los [benchmarks](https://nsgo.dev/benchmarks/), una app de contador ocupa unos 8 MB en escritorio y es la que arranca más rápido.
- **Solo Go.** Sin C, sin cgo y sin motor de JavaScript.
- **Todas las plataformas desde un Mac.** Go y Xcode compilan todos los objetivos, sin Android SDK ni herramientas de Windows.
- **Un comando para todos los archivos de versión**: instaladores firmados, paquetes de tienda y [actualizaciones](building/publishing.md#actualizaciones) ([compilación](building/index.md)).
- **Integrable** en apps existentes de iOS, Android, escritorio y web ([integración](embedding.md)).
- **Un ciclo rápido.** Guardar recompila y reinicia la app ([ejecución y depuración](debugging.md)).
- **Un solo conjunto de pruebas** que actúa como los usuarios, sin ventana o en cada plataforma ([pruebas](testing.md)).
- **Incluido**: [localización](localization.md), [shaders en Go](canvas.md#shaders) y TSX con [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
- **Juegos 2D y 3D.** [NSGo Game](https://nsgo.dev/game/) crea juegos 2D y 3D multiplataforma en Go para macOS, iOS, Windows, Linux, Android, la web y los [minijuegos](building/mini-games.md) de WeChat y Douyin.
- **Miniprogramas.** Compila para WeChat, QQ, Alipay y Douyin, dividiendo automáticamente los módulos WebAssembly grandes en subpaquetes para cumplir el límite de 2 MB del paquete principal ([miniprogramas](building/mini-programs.md)).

## Puntos débiles

- **Un ecosistema pequeño** de componentes, ejemplos y respuestas.
- **Las plataformas difieren un poco**, como ocurre con las vistas nativas, así que revisa tu app en cada una.
- **TSX se interpreta**, más lento que los motores de React Native o Electron.

## NSH

NSGo porta el diseño de NSH ([estado](index.md#estado)).

- **Elige NSGo** para usar Go en vez de Rust o TSX, compilarlo todo desde un Mac, o por lo que añade NSGo: shaders en Go, iconos, una terminal, ventanas, iconos de bandeja y el `ui` con estilo.
- **Elige NSH** para un proyecto más maduro, su backend GPUI o Android de 32 bits.

## MyGo

Ambos son Go sin cgo y cubren escritorios, teléfonos y la web. MyGo dibuja su propia interfaz en la GPU en cada fotograma o muestra páginas web en la vista web del sistema; NSGo actualiza las vistas nativas de la plataforma.

- **Elige MyGo** para apps que se vean idénticas en todas partes en la GPU, o vistas de páginas web que llaman a Go.
- **Elige NSGo** para vistas nativas de plataforma con texto, entrada y accesibilidad del sistema, [miniprogramas](building/mini-programs.md) y [minijuegos](building/mini-games.md), o juegos 2D y 3D multiplataforma con [NSGo Game](https://nsgo.dev/game/).

## Otros

- **Fyne y Gio** (Go) lo dibujan todo ellos mismos y no se ven nativos.
- **Wails** (Go) muestra una página web en la vista web del sistema en escritorio, con soporte experimental para iOS, Android y compilaciones de servidor web en v3.
- **Flutter y Compose Multiplatform** dibujan cada píxel: maduros e idénticos en todas partes, pero no nativos.
- **React Native** también maneja vistas nativas, con el mayor ecosistema, centrado en teléfonos y JavaScript.
- **.NET MAUI** envuelve controles nativos en C#, sin Linux ni web. **Avalonia** dibuja por sí mismo.
- **Qt** es maduro y llega a escritorios, teléfonos, la web (WebAssembly) y dispositivos embebidos, en C++ o QML.
- **Electron y Tauri** muestran páginas web, a costa de memoria y una sensación de web.

## Cómo elegir

Elige NSGo para una app nativa en teléfonos, escritorios y la web desde una sola base de código en Go, si un proyecto temprano te sirve. Para publicar pronto sobre una API estable, elige un framework maduro: Flutter o React Native para teléfonos, Wails o Tauri para escritorio.
