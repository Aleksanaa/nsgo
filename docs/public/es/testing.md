---
title: Pruebas
description: Prueba una app como la usa una persona, sin ventana o en una ventana nativa.
group: Herramientas
order: 56
---

## Una prueba

`nsgotest` inicia la app sin ventana. Una prueba encuentra controles por su texto, rol o ID de prueba y los usa como una persona:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

`TestMain` debe llamar a `nsgotest.Main`, lo que permite ejecutar las mismas pruebas en plataformas reales. Para preparar y limpiar alrededor de las pruebas, usa `MainFunc`:

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

Una app iniciada con una función, `nsgo.Run(func(app *core.Scope) {...})`, se prueba con `nsgotest.StartApp`. Un agente también puede [grabar una prueba](debugging.md#grabar-una-prueba) por ti.

## Encontrar vistas

| Selector | Encuentra |
| --- | --- |
| `text:Save` | Una vista que muestra ese texto |
| `id:save` | El `TestID` de una vista |
| `role:header Inbox` | Un rol, con un nombre |
| `label:Delete` | Una etiqueta accesible |
| `id:list >> text:Milk` | Una coincidencia dentro de otra |

`app.Find` devuelve la única coincidencia, `app.Exists` comprueba, y `app.Texts` lista el texto.

## Pasos

- **Pulsar y escribir**: `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **Puntero**: `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **Foco**: `Focus`, luego `Key("Return")`.
- **Menús y alertas**: `ChooseMenu`, `ChoosePopup`; `Alerts()` lista las alertas y `Answer` elige una acción. Una alerta sin responder recibe su acción de cancelar.
- **Ventanas**: `Surfaces()` lista ventanas, paneles e iconos de bandeja; `Surface("title:Settings")` actúa sobre uno. `CloseWindow` y `RequestQuit` prueban el cierre.
- **Sistema**: `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut`, y las peticiones que hizo la app, como `app.Shares`.
- **Mandos de juego**: `ConnectGamepad`, `SetGamepadButton` y `SetGamepadAxis`.
- **Desde el lado de la app**: `app.Post(fn)` ejecuta código en la goroutine de la app.

Cada paso espera a que la app se estabilice y terminen sus animaciones.

### Simulaciones

- `nsgotest.NewHTTPTransport` responde a peticiones HTTP dentro del proceso, sin ventana y en la web.
- `nsgotest.Storage` arranca con datos guardados; `nsgotest.Environment` fija la plataforma, la apariencia, el formato y más; `nsgotest.Locale` y `nsgotest.Idiom` fijan una sola cosa.
- Las ejecuciones sin ventana usan el formato de teléfono; pasa `nsgotest.Idiom(core.IdiomDesktop)` para diseños de escritorio.

## Tiempo

La app corre en un reloj de prueba que empieza el 2026-01-01 y solo avanza cuando la prueba lo mueve. `app.Advance(d)` ejecuta los temporizadores al vencer. `app.FastForward(d)` salta hacia delante.

- Mide el tiempo en la app con `cx.Now()` y `cx.WallTime()`, no con `time.Now()`, para que las pruebas puedan moverlo.
- Espera el trabajo de otras goroutines con `app.WaitFor`, `WaitForGone` o `WaitUntil`; sus plazos son tiempo real.
- `nsgotest.WallTime(t0)` fija la fecha de hoy, para pantallas que dependen de ella.
- `nsgotest.ManualFrames()` detiene las animaciones para inspeccionarlas a medias con `Advance`.

## Ejecutar las pruebas

```sh
nsgo test
```

- `-run` elige pruebas; `-failfast` para en el primer fallo.
- `-junit report.xml` escribe un informe; `-trace` imprime las actualizaciones de cada paso.
- `-bench` ejecuta benchmarks; `-json` pasa la salida de `go test`.
- `nsgo test . ./cmd/...` acepta patrones de paquetes; sin ninguno, prueba todo lo que hay debajo.
- Las opciones tras `--` van a `go test`: `nsgo test ./pkg -- -count=3`.
- `-timeout 20m` antes de la ruta fija el tiempo límite de Go por paquete; `-timeout 0` lo desactiva. Si se omite, se usa el valor por defecto de Go. Un `-- -timeout=30m` posterior tiene prioridad.
- Fuzzing con `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`.

Toca señales y scopes solo desde la goroutine de la app; usa `cx.Post` desde los trabajadores. Las pruebas detectan las infracciones.

## Ejecutar en una plataforma

Las mismas pruebas se ejecutan en una ventana real, con la entrada propia de la plataforma:

```sh
nsgo test -target macos
```

Objetivos: `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android` o `all`.

- `app.Screenshot("en/library")` guarda un PNG en `.nsgo/test/screenshots/<target>/`. `app.Capture()` devuelve la imagen.
- Las ventanas de prueba no roban el foco a la app en la que trabajas. `-activate` se lo permite, cuando una prueba lo necesita.
- En teléfonos, las pruebas se instalan junto a tu app y se eliminan después.
- `-timeout` fija el plazo de cada prueba, tres minutos por defecto.
- `-env KEY=VALUE` pasa una variable a las pruebas, incluso en un teléfono.
- `nsgotest.Measure()` usa el reloj real, para medir velocidad; `app.Mark` etiqueta lecturas y `nsgotest.ProcessMemory()` lee la memoria.
- Dentro de una vista web, `page.SendInput(core.WebClick(...))` envía clics y teclas reales; `Env.CanSendWebInput` dice qué admite la plataforma.

Pon las opciones de NSGo antes del directorio: `nsgo test -target web ./app`.

## Dibujos sin ventana

`nsgotest.Render` convierte el dibujo grabado de un lienzo en una imagen, sin ventana, para comparar píxeles:

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` usa las métricas de texto reales del sistema en escritorio.
- `GPUReadPixels` lee los píxeles de una vista GPU; la GPU por software es exacta en una misma arquitectura, así que permite una pequeña tolerancia entre máquinas.
- `nsgotest.NoGPU()` prueba la alternativa sin GPU.
- `nsgotest.TranslateShader` comprueba que un shader compila para cada backend.

## Widgets y Live Activities

`nsgotest.Widgets(true)` graba lo que publica la app; `app.Widgets()` lee las líneas de tiempo. `nsgotest.LiveActivities(true)` graba las Live Activities; `app.LiveActivities()` las lee. Pasar `false` prueba el caso no disponible.

## Informes de medios

`app.Play(selector, core.VideoInfo{Duration: time.Second})` informa de que un vídeo se cargó. `app.NowPlaying()` lee lo que la app publicó en los controles multimedia del sistema, y `app.MediaCommand` le envía una orden.

## Pruebas TSX

Los archivos `*.test.tsx` de una app NSGo TSX se ejecutan con sus pruebas Go; consulta [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
