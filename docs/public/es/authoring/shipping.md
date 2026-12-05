---
title: Palabras, pruebas y publicación
description: Traduce lo que dice un componente, pruébalo como lo haría un usuario y ofrécelo a otras apps.
group: Escribir componentes
order: 104
---

## Palabras

Un componente dice sus palabras, como las etiquetas para lectores de pantalla, mediante los catálogos de su paquete, nunca con literales de cadena:

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` escribe una función por mensaje: `locales.Clear(cx)` lo dice en el idioma de la app. Haz commit de `catalog_gen.go`, para que las apps compilen solo con Go, y añade un archivo por idioma que traduzcas. Las apps pueden aportar otros idiomas ([Las palabras de NSGo](../localization.md#las-palabras-de-nsgo)).

## Pruebas

Monta el componente en una raíz pequeña y úsalo por rol y texto:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

`nsgo test` desde la raíz de la biblioteca prueba cada paquete; `-target macos` hace lo mismo en una ventana. Prueba ambas apariencias y `-lang en-XA` para detectar colores y palabras fijados en el código.

## Publicación

Una biblioteca es un módulo Go; las apps la añaden con `nsgo add <module>`. Mantén las formas sin estilo y con estilo en paquetes separados, para que las apps con aspecto propio no importen estilos.

Para que aparezca en el índice de NSGo y `nsgo add <name>` la encuentre, abre una pull request que la añada a [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml). Necesita una versión etiquetada, una ruta de módulo sin redirecciones, dependencias que mantengan las apps en un NSGo publicado y una licencia SPDX. Un flujo semanal comprueba cada entrada. Los equipos pueden tener su propio [registro](../libraries.md#registros-propios).

### Manifiesto del módulo

Un `nsgo-module.yaml` opcional junto a `go.mod` dice a `nsgo add` y `nsgo check` lo que las apps deben saber:

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`: los paquetes que importan las apps; `nsgo add` imprime sus líneas de import.
- `targets`: dónde funciona la biblioteca; `nsgo check` avisa en otros objetivos.
- `notes`: texto plano que muestra `nsgo add`, como obligaciones de licencia.
- `components`: paquetes que las apps pueden [copiar](../copying-components.md).

### Componentes copiables

`nsgo check` exige a cada componente declarado las reglas con las que copia `nsgo add`:

- **Archivos**: Go en la raíz y en `locales/`, catálogos, imágenes, fuentes, sonidos, licencias y un README. Nada de ensamblador, C, WebAssembly ni módulos anidados.
- **Límites**: 256 archivos, 1 MiB cada uno, 4 MiB en total, texto UTF-8.
- **Go**: sin cgo, sin imports `internal` que una copia no podría alcanzar, y ningún `//go:generate` salvo `go tool nsgo i18n` en `locales/`.
- **Marcados**, que `nsgo add -y` rechaza: caracteres de control invisibles, identificadores no ASCII e imports de `unsafe`, `syscall`, `purego`, `os/exec` o `plugin`.
