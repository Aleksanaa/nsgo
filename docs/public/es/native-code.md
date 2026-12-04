---
title: Código nativo
description: Llama a las API del sistema, distribuye bibliotecas y muestra vistas propias en cada plataforma, desde Go puro hasta Objective-C, Win32, GTK, Java y el DOM, o pon la app en un proyecto nativo propio.
group: Herramientas
order: 23
---

NSGo no tiene un formato de plugins propio. Antes de escribir código de plataforma, busca el servicio entre las API de NSGo ([Servicios de plataforma](services.md)) y una biblioteca de Go puro que lo haga. Lo que queda va en archivos que se compilan para cada destino, a través de lo que alcanza el programa Go de ese destino:

| Destino | Llamadas al sistema | Una biblioteca propia | Una vista propia (`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego y su paquete `objc` | Una dylib o un framework en [`nsgo-natives.yaml`](native-libraries.md) | Un `NSView` o `UIView` |
| Windows | `syscall`, COM | Una DLL en `nsgo-natives.yaml` | Una ventana hija |
| Linux | purego | Un `.so` en `nsgo-natives.yaml` | Un `GtkWidget` |
| Android | A través de una clase Java | Java en [`android.classes`](building/configuration.md#clases-nativas-de-android) | Una clase `View` |
| Web | `syscall/js`; el módulo host de la página | JavaScript que importa el módulo host | Un elemento del DOM |
| HarmonyOS, watchOS, miniprogramas, terminal | Solo Go puro | — | — |

Lo que ninguno de estos caminos puede hacer, como una entrada del manifiesto de Android que no sea un permiso o un entitlement de Apple que NSGo no escribe, corresponde a un proyecto nativo propio que [incruste](embedding.md) la app.

## Go puro

El programa Go se ejecuta en el proceso de la app en todos los destinos, y en Android en un proceso propio junto al runtime de Java, en ambos casos con el permiso de red de la app. Una biblioteca de Go que solo usa la biblioteca estándar y paquetes de Go puro compila para todos los destinos sin que NSGo sepa de ella, así que prefiérela siempre que el trabajo sea un protocolo, un formato de archivo o un códec.

Un controlador DLNA, por ejemplo, es Go puro: encuentra reproductores enviando el `M-SEARCH` de SSDP por multidifusión UDP y leyendo las respuestas, los controla con peticiones SOAP sobre HTTP y puede servir con `net/http` los medios que reproducen. Aun así se aplican dos reglas de plataforma:

- En iOS, y en macOS desde la 15, el usuario debe permitir que la app acceda a la red local: pide [`core.PermissionLocalNetwork`](permissions.md) antes de la primera búsqueda y explícalo en el `NSLocalNetworkUsageDescription` de `apple.info`. Enviar multidifusión desde una app de iOS también necesita el entitlement `com.apple.developer.networking.multicast` de Apple, que una compilación independiente aún no escribe; un host que incrusta la app lo añade a su propio target.
- Android entrega multidifusión a una app solo mientras tiene un bloqueo de multidifusión Wi-Fi, que el proceso Go no puede tomar. Las respuestas a un `M-SEARCH` llegan por unidifusión y no lo necesitan; los anuncios propios de un reproductor sí, y una clase Java puede tomarlo ([Android](#android)).

## Código de plataforma

Pon el código de cada destino en archivos que seleccionan sus etiquetas de compilación, como `cast_darwin.go`, `cast_windows.go` y `cast_android.go`, detrás de una API de Go que llama la app. El código de la app no puede usar cgo en ningún destino.

El código propio de la app se ejecuta en la goroutine del motor y no en el hilo principal de la plataforma, así que una API que solo el hilo principal puede llamar pasa por un componente nativo, cuya fábrica y métodos se ejecutan en el hilo principal. Regístralo con `nsgo.Run(root, nsgo.Component(name, factory))` y muéstralo con `core.Native`: sus `Props` llegan a `SetProp` cuando cambian, `Ref.Command` llega a `Command`, y lo que el componente envía con `NativeContext.Emit` llega a `OnEvent`. Un componente sin nada que mostrar toma tamaño cero. Entre destinos solo cambia lo que devuelve `View`, y los [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) de la galería construyen un deslizador en cada uno.

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS, iOS y tvOS

Llega a las clases de Objective-C con el paquete `objc` de purego; el programa Go es el proceso de la app.

```go
//go:build darwin

import "github.com/ebitengine/purego/objc"

var sel = objc.RegisterName

func newLabel(cx *core.NativeContext) core.NativeComponent {
	view := objc.ID(objc.GetClass("UILabel")).Send(sel("new")) // NSTextField on macOS
	cx.SetSize(core.Size{Width: 220, Height: 28})
	return &label{view: view, cx: cx} // View returns view
}
```

`objc.RegisterClass` crea los targets y delegados que necesitan las devoluciones de llamada. Para lo que solo alcanza Swift, compila con Xcode un framework dinámico que exporte funciones C con `@_cdecl`, declara su binario en `ios` e `ios_simulator` (o como dylib en `macos_arm64`) en el `nsgo-natives.yaml` de un paquete Go y cárgalo con `purego.Dlopen` desde el directorio `Frameworks` de la app, junto al ejecutable ([Bibliotecas nativas](native-libraries.md#empaquetar-y-cargar)).

### Windows

Llama a Win32 mediante `syscall.NewLazyDLL` y a COM mediante las vtables de sus interfaces. La vista de un componente es una ventana hija, creada con `CreateWindowExW` con una clase de ventana propia, que sigue a su elemento. Una DLL propia va en `windows_x64` y `windows_arm64` de `nsgo-natives.yaml` y se carga desde junto al ejecutable.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

Carga bibliotecas del sistema con `purego.Dlopen` y enlaza sus funciones con `purego.RegisterLibFunc`; NSGo ya carga GTK 4 así, y la vista de un componente es un puntero a `GtkWidget`. Una biblioteca propia va en `linux_x64` y `linux_arm64` de `nsgo-natives.yaml`, cuya sección `linux` nombra los paquetes de la distribución que necesita ([Paquetes de Linux](native-libraries.md#paquetes-de-linux)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

El programa Go no puede llamar a Java directamente: el código Java le llega como una subclase de `View` que el runtime de Java construye por reflexión. El `View` de su componente Go devuelve el nombre de la clase.

```java
package com.example.cast;

public final class CastView extends android.view.View {
	public interface OnFoundListener { void onFound(String location); }

	public CastView(android.content.Context context) { super(context); }

	public void setOnFoundListener(OnFoundListener l) { /* keep it, call it */ }
	public void setRenderer(String location) { /* a prop */ }
	public void search(double seconds) { /* a command */ }
}
```

```go
//go:build android

type castView struct{}

func (castView) View() any           { return "com.example.cast.CastView" }
func (castView) SetProp(string, any) {}
func (castView) Command(string, any) {}
func (castView) Close()              {}
```

- Una prop llama al método `set` de un argumento con su nombre: `renderer` llama a `setRenderer`. Los valores viajan como lo hace JSON.
- `ref.Command("search", []any{5.0})` llama al método público `search` cuyos parámetros aceptan esos argumentos.
- Cada `setOn…Listener` que declara la clase recibe un listener cuyas devoluciones de llamada llegan a `OnEvent` con el nombre de su método y sus argumentos como lista: `onFound` trae `[]any{location}`.
- La clase tiene un constructor público que recibe un `Context` y solo existe mientras su elemento está en el árbol.

Compila la clase y las bibliotecas Java que usa con D8 (`--min-api 28`) en un `.dex` o un JAR DEX y lístalo en `android.classes` de `nsgo.yaml`, con los permisos de manifiesto que necesite además de los del runtime en `android.permissions`. El runtime ya declara `CHANGE_WIFI_MULTICAST_STATE`, que necesita un bloqueo de multidifusión. Preparar el DEX requiere las herramientas de Android; compilar la app no.

```yaml
android:
  classes: [java/cast.jar]
```

El [ejemplo nativo de Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) muestra una clase con una prop de Go.

### Web

La app es WebAssembly en la página, así que `syscall/js` llega a las API del navegador, y la vista de un componente es un elemento del DOM. El JavaScript propio va en el módulo que nombra `web.host` en `nsgo.yaml`: su `createHost(player)` devuelve el host que responde a `cx.CallHost` y `cx.PostHost`, como lo hace una página que incrusta la app ([Incrustación](embedding.md#web)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, miniprogramas y la terminal

Estos destinos no alojan componentes nativos propios de una app ni cargan las bibliotecas que declara: lo que no cubren las API de NSGo es Go puro allí. El `core.Native` de un miniprograma informa de `errors.ErrUnsupported` mediante `OnError`.

## Un proyecto nativo alrededor de la app

Cuando la app necesita algo que una compilación independiente no puede declarar, compílala con `-embed` y ponla en un proyecto propio de Xcode, Gradle o Go, o en una página web. El host escribe el código nativo en su propio lenguaje, registra componentes nativos en cada vista y responde a la app por el [canal del host](embedding.md#el-canal-del-host): `cx.CallHost` y `cx.PostHost` llaman a los manejadores del host, y `cx.OnHostEvent` recibe lo que envía. La página [Incrustación](embedding.md) muestra cada host.
