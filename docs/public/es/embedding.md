---
title: Integración
description: Pon una app NSGo dentro de una app propia de iOS, tvOS, Android, escritorio o web.
group: Compilación y publicación
order: 88
---

La integración permite que una app existente pase a NSGo pantalla a pantalla. Cada vista ejecuta su propia copia de la app, con su propio estado.

## Compilar una app integrable

Una app integrable es una app normal, compilada con `-embed`:

```sh
nsgo build -embed -target ios examples/embedded
nsgo build -embed -target tvos examples/embedded
nsgo build -embed -target android_arm64 examples/embedded
nsgo build -target web examples/embedded
```

iOS y tvOS obtienen `<Name>.xcframework` y `<Name>Resources`, Android un `<Name>.aar` y la web una carpeta con `nsgo.json`. `examples/embed-ios`, `embed-android`, `embed-desktop` y `embed-web` muestran cada anfitrión.

## iOS y tvOS

1. Añade el framework como biblioteca estática (sin incrustar) y la carpeta de recursos como referencia de carpeta.
2. Llama a `NSGoStart()` una vez al arrancar.
3. Muestra un `NSGoView`:

```swift
import Embedded
import UIKit

@main
final class AppDelegate: UIResponder, UIApplicationDelegate {
	func application(_ app: UIApplication, didFinishLaunchingWithOptions: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
		NSGoStart()
		return true
	}
}

let view = NSGoView(frame: .zero)
view.params = ["user": "Ada"]              // cx.HostParams()
view.dataDirectory = documents.path        // where storage lives
view.localeIdentifier = "de-CH"            // in place of the system's
view.setFontScale(1.3)
view.overrideUserInterfaceStyle = .dark
view.tokens = ["accent": "#cf222e"]        // over the app's theme
view.handle("time") { _, reply in reply(Date().description, nil) }
view.send("message", ["text": "Hello"])    // cx.OnHostEvent("message", …)
view.onOpenURL = { url in router.open(url) }
view.onError = { message in log(message) }
view.register(component: "host.badge") { context in Badge(context) }
```

- Fija los valores de inicio, como `params` y `dataDirectory`, antes de que la vista esté en una ventana.
- El manifiesto de privacidad del anfitrión declara las APIs que usa NSGo: `CA92.1`, `C617.1` y `35F9.1` (un framework `-dynamic` lleva el suyo).
- Una app que usa `base/terminal` también necesita `GhosttyVT.xcframework`, con **Embed & Sign**.

## Android

Añade el AAR y mantén las bibliotecas nativas extraídas:

```kotlin
implementation(files("libs/Embedded.aar"))

android { packaging { jniLibs { useLegacyPackaging = true } } }
```

Crea `NsgoView` en código o en layouts. Cada una arranca la app cuando recibe un tamaño por primera vez; `stop()` la termina.

```java
NsgoView app = new NsgoView(context);
app.setParams(Map.of("user", "Ada"));
app.setStorageDirectory(dir);
app.setLocale(Locale.forLanguageTag("de-CH"));
app.setFontScale(1.3f);
app.setAppearance(NsgoView.APPEARANCE_DARK);
app.setTokens(Map.of("accent", "#cf222e"), null);
app.handle("time", (data, reply) -> reply.resolve(now()));
app.handle("tapped", (data, reply) -> status.setText("tapped " + ((Map<?, ?>) data).get("count")));
app.setOpenUrlHandler(url -> router.open(url));
app.setErrorListener(message -> log(message));
app.registerComponent("host.badge", Badge::new);
```

Reenvía los resultados de la actividad a cada vista, y gestiona los cambios de configuración en la actividad para que las apps no se reinicien:

```java
@Override
protected void onActivityResult(int request, int result, Intent data) {
	super.onActivityResult(request, result, data);
	for (NsgoView app : apps) app.activityResult(request, result, data);
}
```

- Para quitar la vista de pantalla manteniendo la app en marcha, conéctala a un `NsgoEngine`:

```java
NsgoEngine engine = new NsgoEngine(context.getApplicationContext());
app.attachToEngine(engine);
// Before taking the view off screen:
app.detachFromEngine();
// Reuse the same view later:
app.attachToEngine(engine);
// When the host ends the app:
engine.destroy();
```

- `setBackgroundVideoPlaybackEnabled(true)` mantiene `core.Video` reproduciéndose en segundo plano, con tu propio servicio `mediaPlayback`.
- Para comprobar actualizaciones de Google Play, añade `com.google.android.play:app-update:2.1.0` y conserva sus clases ([reglas](https://github.com/nsgo-dev/nsgo/blob/main/internal/platform/android/runtime/play-review.pro)).
- Para sesiones de inicio de sesión, declara el esquema de callback en la actividad y reenvía sus enlaces a `view.openLink`.

## Escritorio

Un anfitrión Go pone el `Handle` de cada vista en su propia ventana:

```go
channel := core.NewHost()
channel.SetParams(map[string]any{"user": "Ada"})
channel.Handle("time", func(c *core.HostCall) { c.Resolve(time.Now().Format("15:04:05")) })
channel.HandleOpenURL(func(url string, answer func(bool)) {
	answer(strings.HasPrefix(url, "https://example.com/orders/"))
})

view := nsgo.NewView(app.Root, nsgo.HostChannel(channel), nsgo.DataDir(dataDir))
defer view.Close()

view.SetTokens(core.Tokens{Values: map[string]string{"accent": "#cf222e"}})
view.SetLocale("de-CH")
view.SetFontScale(1.3)
view.SetAppearance(core.AppearanceDark)
handle := view.Handle() // an NSView, GtkWidget or child window
```

## Web

Una página monta la app en un elemento y actúa como su anfitrión:

```html
<div id="app"></div>
<script type="module">
const url = new URL("./Embedded-0.1.0-web/nsgo.json", location.href);
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url));

const player = await mount(document.getElementById("app"), url.href, {
	config,
	params: { user: "Ada" },
	host: {
		call(name) {
			if (name === "time") return new Date().toLocaleTimeString();
			throw new Error(`no host function ${name}`);
		},
		post(name, data) { console.log(name, data); },
		openURL(url) { return url.startsWith("https://example.com/orders/"); },
	},
});
player.hostEvent("message", { text: "Hello from the page" });
</script>
```

- Sin opción `host`, el cargador usa el módulo que indica `web.host`:

```yaml
web:
  host: host.js
```

- `appearance`, `locale` y `fontScale` sustituyen a los del navegador; los setters del reproductor los cambian después.
- `onProgress` sustituye a la barra de carga.
- El almacenamiento pertenece al origen de la página. La app no toca el historial ni el título de la página.

## El canal del anfitrión

`core.Host` es el contrato que implementa cada anfitrión. Los valores viajan como JSON.

- `cx.HostParams()` lee los parámetros de inicio.
- `cx.OnHostEvent` oye los eventos que envía el anfitrión.
- `cx.CallHost` llama a un manejador del anfitrión y obtiene su respuesta; `cx.PostHost` llama sin respuesta.
- `Host.HandleOpenURL` ve `cx.OpenURL` primero y decide si lo abre el sistema.

## Componentes nativos

`core.Native` muestra una vista que crea el anfitrión:

```go
core.Native{
	Component: "host.badge",
	PropsFunc: func() map[string]any { return map[string]any{"count": count.Get()} },
	OnEvent:   func(name string, data any) { if name == "tap" { count.Set(0) } },
	Style:     core.Style{MinWidth: core.Pt(120), MinHeight: core.Pt(28)},
}
```

Regístrala con `register(component:)` en iOS, `registerComponent` en Android o `nsgo.Component` en escritorio. La web no tiene.

## Ajustes

`tokens` sustituye colores del tema por rol, como `accent`. El anfitrión también fija el idioma, el tamaño de texto, la apariencia y la carpeta de datos, y oye los errores. Un pánico solo detiene la app de esa vista; crea una vista nueva para reiniciarla. `-embed` no crea ventanas, menús ni iconos de bandeja: son del anfitrión.
