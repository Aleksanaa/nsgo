---
title: Introducción
description: Qué es NSGo, dónde se ejecuta y por dónde empezar.
order: 1
---

NSGo es un framework de interfaz nativa multiplataforma escrito en Go. Escribes una app una vez, en Go, y cada plataforma la dibuja con sus propias vistas.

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

Una app es un paquete main de Go. Los componentes devuelven elementos, como vistas, texto y los controles de `ui`. El estado vive en señales, y solo lo que lee una señal se actualiza cuando cambia. La misma app también puede escribirse en TSX con clases de Tailwind usando [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Dónde se ejecuta

| Plataforma | Dibuja con |
| --- | --- |
| iOS y App Clips | UIKit y Core Text |
| tvOS | UIKit, guiado por el foco del mando |
| watchOS | SwiftUI y Core Graphics |
| Android | Vistas de Android |
| macOS | AppKit y Core Text |
| Windows | Direct2D y DirectWrite |
| Linux | GTK 4, Pango y Cairo |
| Web | Elementos DOM, desde WebAssembly |
| HarmonyOS, experimental | ArkUI |
| [Miniprogramas](building/mini-programs.md), experimental | Las vistas de WeChat, QQ, Alipay y Douyin |
| [Minijuegos](building/mini-games.md), experimental | Un lienzo en el que Go pinta sus vistas |

Todos los objetivos se compilan en un Mac con Go; los de Apple también necesitan Xcode. La herramienta `nsgo` crea, ejecuta, prueba y empaqueta apps. En los miniprogramas, `nsgo build` divide automáticamente los módulos WebAssembly grandes en subpaquetes para cumplir el límite de 2 MB del paquete principal.

Para juegos 2D y 3D, [NSGo Game](https://nsgo.dev/game/) compila juegos multiplataforma en Go para macOS, iOS, Windows, Linux, Android, la web y los [minijuegos](building/mini-games.md) de WeChat y Douyin.

Un motor en Go gestiona la app: su estado, estilos, diseño y texto. Cada actualización produce un lote de cambios, que un backend ligero aplica a las vistas de la plataforma.

## Estado

Lo que está previsto se recoge en la [hoja de ruta](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md). NSGo porta a Go el diseño de [Native Shell](https://github.com/longbridge/nsh).

## Por dónde empezar

Lee en este orden; cada paso solo necesita los anteriores.

1. **[Configuración](getting-started.md)**: instala `nsgo`, crea una app y ejecútala.
2. **[Una app de tareas](tutorials/todo.md)**: estado, una lista y una prueba, en unos diez minutos. Después, [una app de notas](tutorials/notes.md) y [una lista cargada desde la red](tutorials/repos.md).
3. **Conceptos básicos**: primero [componentes y estado](components.md), [diseño](layout.md) y [estilos](styles.md); el resto cuando lo necesites.
4. **[Componentes](ui.md)**: los controles de `ui`, con demos en vivo. `base` contiene los mismos controles sin apariencia, para autores de componentes.
5. **[Ejecución y depuración](debugging.md)** y **[pruebas](testing.md)**.
6. **Funciones de plataforma**, como [archivos](files.md), [red](networking.md) y [notificaciones](notifications.md), cuando tu app las necesite.
7. **[Compilación y publicación](building/index.md)**: paquetes, firma, tiendas y la web.

Escribir componentes para las apps de otros está en [Escribir componentes](authoring/index.md), y trabajar en NSGo en [Contribuir](contributing.md). La [demo en vivo](https://nsgo.dev/gallery/) muestra todos los componentes en tu navegador.

En los ejemplos de código, `cx` es el `*core.Scope` que recibe un componente, y un bloque es un fragmento de un componente salvo que la página diga lo contrario.
