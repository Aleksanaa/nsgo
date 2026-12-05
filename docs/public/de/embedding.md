---
title: Einbetten
description: Eine NSGo-App in eine eigene iOS-, tvOS-, Android-, Desktop- oder Web-App setzen.
group: Erstellen und veröffentlichen
order: 88
---

Einbetten lässt eine bestehende App Bildschirm für Bildschirm zu NSGo wechseln. Jede View führt ihre eigene Kopie der App aus, mit eigenem Zustand.

## Eine einbettbare App bauen

Eine einbettbare App ist eine normale App, gebaut mit `-embed`:

```sh
nsgo build -embed -target ios examples/embedded
nsgo build -embed -target tvos examples/embedded
nsgo build -embed -target android_arm64 examples/embedded
nsgo build -target web examples/embedded
```

iOS und tvOS bekommen `<Name>.xcframework` und `<Name>Resources`, Android ein `<Name>.aar` und das Web einen Ordner mit `nsgo.json`. `examples/embed-ios`, `embed-android`, `embed-desktop` und `embed-web` zeigen jeden Host.

## iOS und tvOS

1. Füge das Framework als statische Bibliothek (nicht eingebettet) und den Ressourcenordner als Ordnerreferenz hinzu.
2. Rufe beim Start einmal `NSGoStart()` auf.
3. Zeige eine `NSGoView`:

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

- Setze Startwerte wie `params` und `dataDirectory`, bevor die View in einem Fenster ist.
- Das Datenschutz-Manifest des Hosts deklariert die APIs, die NSGo nutzt: `CA92.1`, `C617.1` und `35F9.1` (ein `-dynamic`-Framework trägt sein eigenes).
- Eine App, die `base/terminal` nutzt, braucht zusätzlich `GhosttyVT.xcframework`, mit **Embed & Sign**.

## Android

Füge das AAR hinzu und halte native Bibliotheken entpackt:

```kotlin
implementation(files("libs/Embedded.aar"))

android { packaging { jniLibs { useLegacyPackaging = true } } }
```

Erzeuge `NsgoView`s im Code oder in Layouts. Jede startet die App, sobald sie zum ersten Mal eine Größe bekommt; `stop()` beendet sie.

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

Leite Activity-Ergebnisse an jede View weiter und verarbeite Konfigurationsänderungen in der Activity, damit Apps nicht neu starten:

```java
@Override
protected void onActivityResult(int request, int result, Intent data) {
	super.onActivityResult(request, result, data);
	for (NsgoView app : apps) app.activityResult(request, result, data);
}
```

- Um die View vom Bildschirm zu nehmen und die App weiterlaufen zu lassen, hänge sie an eine `NsgoEngine`:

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

- `setBackgroundVideoPlaybackEnabled(true)` lässt `core.Video` im Hintergrund weiterspielen, mit deinem eigenen `mediaPlayback`-Dienst.
- Für Update-Prüfungen von Google Play füge `com.google.android.play:app-update:2.1.0` hinzu und behalte seine Klassen ([Regeln](https://github.com/nsgo-dev/nsgo/blob/main/internal/platform/android/runtime/play-review.pro)).
- Für Anmeldesitzungen deklariere das Callback-Schema an der Activity und leite ihre Links an `view.openLink` weiter.

## Desktop

Ein Go-Host setzt das `Handle` jeder View in sein eigenes Fenster:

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

Eine Seite hängt die App in ein Element ein und dient als ihr Host:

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

- Ohne `host`-Option nutzt der Loader das Modul, das `web.host` nennt:

```yaml
web:
  host: host.js
```

- `appearance`, `locale` und `fontScale` ersetzen die des Browsers; die Setter des Players ändern sie später.
- `onProgress` ersetzt den Ladebalken.
- Der Speicher gehört zum Ursprung der Seite. Die App lässt Verlauf und Titel der Seite in Ruhe.

## Der Host-Kanal

`core.Host` ist der Vertrag, den jeder Host umsetzt. Werte gehen als JSON hin und her.

- `cx.HostParams()` liest Startparameter.
- `cx.OnHostEvent` hört Ereignisse, die der Host sendet.
- `cx.CallHost` ruft einen Host-Handler auf und bekommt seine Antwort; `cx.PostHost` ruft ohne Antwort auf.
- `Host.HandleOpenURL` sieht `cx.OpenURL` zuerst und entscheidet, ob das System es öffnet.

## Native Komponenten

`core.Native` zeigt eine View, die der Host erzeugt:

```go
core.Native{
	Component: "host.badge",
	PropsFunc: func() map[string]any { return map[string]any{"count": count.Get()} },
	OnEvent:   func(name string, data any) { if name == "tap" { count.Set(0) } },
	Style:     core.Style{MinWidth: core.Pt(120), MinHeight: core.Pt(28)},
}
```

Registriere sie mit `register(component:)` auf iOS, `registerComponent` auf Android oder `nsgo.Component` auf dem Desktop. Das Web hat keine.

## Einstellungen

`tokens` überschreibt Theme-Farben nach Rolle, etwa `accent`. Der Host setzt auch Sprache, Textgröße, Erscheinungsbild und Datenordner und hört Fehler. Ein Panic stoppt nur die App dieser View; erzeuge eine neue View, um sie neu zu starten. `-embed` baut keine Fenster, Menüs oder Tray-Icons: Die gehören dem Host.
