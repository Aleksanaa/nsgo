---
title: Nativer Code
description: Systemschnittstellen aufrufen, eigene Bibliotheken mitliefern und eigene Ansichten zeigen, auf jeder Plattform, von reinem Go bis zu Objective-C, Win32, GTK, Java und dem DOM, oder die App in ein eigenes natives Projekt setzen.
group: Toolchain
order: 23
---

NSGo hat kein eigenes Plugin-Format. Bevor Sie Plattformcode schreiben, suchen Sie den Dienst unter den APIs von NSGo ([Plattformdienste](services.md)) und nach einer reinen Go-Bibliothek, die ihn bietet. Was übrig bleibt, kommt in Dateien, die für jedes Ziel gebaut werden, über das, was das Go-Programm dieses Ziels erreicht:

| Ziel | Systemaufrufe | Eine eigene Bibliothek | Eine eigene Ansicht (`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego und sein Paket `objc` | Eine dylib oder ein Framework in [`nsgo-natives.yaml`](native-libraries.md) | Ein `NSView` oder `UIView` |
| Windows | `syscall`, COM | Eine DLL in `nsgo-natives.yaml` | Ein Kindfenster |
| Linux | purego | Eine `.so` in `nsgo-natives.yaml` | Ein `GtkWidget` |
| Android | Über eine Java-Klasse | Java in [`android.classes`](building/configuration.md#native-android-klassen) | Eine `View`-Klasse |
| Web | `syscall/js`; das Host-Modul der Seite | JavaScript, das das Host-Modul importiert | Ein DOM-Element |
| HarmonyOS, watchOS, Miniprogramme, Terminal | Nur reines Go | — | — |

Was keiner dieser Wege kann, etwa ein Eintrag im Android-Manifest außer einer Berechtigung oder ein Apple-Entitlement, das NSGo nicht schreibt, gehört in ein eigenes natives Projekt, das die App [einbettet](embedding.md).

## Reines Go

Das Go-Programm läuft auf jedem Ziel im Prozess der App, auf Android in einem eigenen Prozess neben der Java-Laufzeit, in beiden Fällen mit der Netzwerkberechtigung der App. Eine Go-Bibliothek, die nur die Standardbibliothek und reine Go-Pakete nutzt, baut für jedes Ziel, ohne dass NSGo von ihr weiß; ziehen Sie sie also vor, wo die Arbeit ein Protokoll, ein Dateiformat oder ein Codec ist.

Ein DLNA-Controller zum Beispiel ist reines Go: Er findet Renderer, indem er SSDPs `M-SEARCH` per UDP-Multicast sendet und die Antworten liest, steuert sie mit SOAP-Anfragen über HTTP und kann die Medien, die sie abspielen, mit `net/http` ausliefern. Zwei Plattformregeln gelten trotzdem:

- Unter iOS und ab macOS 15 muss der Nutzer der App den Zugriff auf das lokale Netzwerk erlauben: Fordern Sie vor der ersten Suche [`core.PermissionLocalNetwork`](permissions.md) an und erklären Sie es in `NSLocalNetworkUsageDescription` von `apple.info`. Multicast aus einer iOS-App zu senden braucht außerdem Apples Entitlement `com.apple.developer.networking.multicast`, das ein eigenständiger Build noch nicht schreibt; ein einbettender Host fügt es seinem eigenen Target hinzu.
- Android stellt einer App Multicast nur zu, solange sie eine WLAN-Multicast-Sperre hält, die der Go-Prozess nicht nehmen kann. Antworten auf ein `M-SEARCH` kommen per Unicast und brauchen keine; die eigenen Ankündigungen eines Renderers brauchen die Sperre, die eine Java-Klasse nehmen kann ([Android](#android)).

## Plattformcode

Legen Sie den Code jedes Ziels in Dateien, die seine Build-Tags auswählen, etwa `cast_darwin.go`, `cast_windows.go` und `cast_android.go`, hinter einer Go-API, die die App aufruft. App-Code kann auf keinem Ziel cgo verwenden.

Der eigene Code der App läuft auf der Goroutine der Engine statt auf dem Hauptthread der Plattform, daher geht eine API, die nur der Hauptthread aufrufen darf, über eine native Komponente, deren Fabrik und Methoden auf dem Hauptthread laufen. Registrieren Sie sie mit `nsgo.Run(root, nsgo.Component(name, factory))` und zeigen Sie sie mit `core.Native`: Ihre `Props` erreichen `SetProp`, wenn sie sich ändern, `Ref.Command` erreicht `Command`, und was die Komponente mit `NativeContext.Emit` sendet, erreicht `OnEvent`. Eine Komponente ohne Inhalt bekommt die Größe null. Nur was `View` zurückgibt, unterscheidet sich zwischen den Zielen, und die [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) der Galerie bauen auf jedem einen Schieberegler.

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS, iOS und tvOS

Erreichen Sie Objective-C-Klassen mit dem Paket `objc` von purego; das Go-Programm ist der Prozess der App.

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

`objc.RegisterClass` erstellt die Targets und Delegates, die Rückrufe brauchen. Für das, was nur Swift erreicht, bauen Sie mit Xcode ein dynamisches Framework, das C-Funktionen mit `@_cdecl` exportiert, deklarieren seine Binärdatei unter `ios` und `ios_simulator` (oder als dylib unter `macos_arm64`) in der `nsgo-natives.yaml` eines Go-Pakets und laden es mit `purego.Dlopen` aus dem Verzeichnis `Frameworks` der App neben der ausführbaren Datei ([Native Bibliotheken](native-libraries.md#paketieren-und-laden)).

### Windows

Rufen Sie Win32 über `syscall.NewLazyDLL` auf und COM über die vtables seiner Schnittstellen. Die Ansicht einer Komponente ist ein Kindfenster, erstellt mit `CreateWindowExW` unter einer eigenen Fensterklasse, das seinem Element folgt. Eine eigene DLL kommt unter `windows_x64` und `windows_arm64` in `nsgo-natives.yaml` und wird neben der ausführbaren Datei geladen.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

Laden Sie Systembibliotheken mit `purego.Dlopen` und binden Sie ihre Funktionen mit `purego.RegisterLibFunc`; NSGo lädt GTK 4 bereits so, und die Ansicht einer Komponente ist ein `GtkWidget`-Zeiger. Eine eigene Bibliothek kommt unter `linux_x64` und `linux_arm64` in `nsgo-natives.yaml`, deren Abschnitt `linux` die Distributionspakete nennt, die sie braucht ([Linux-Pakete](native-libraries.md#linux-pakete)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Das Go-Programm kann Java nicht direkt aufrufen: Java-Code erreicht es als `View`-Unterklasse, die die Java-Laufzeit per Reflexion baut. Das `View` ihrer Go-Komponente gibt den Namen der Klasse zurück.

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

- Ein Prop ruft die gleichnamige `set`-Methode der Klasse mit einem Argument auf: `renderer` ruft `setRenderer` auf. Werte werden wie JSON übertragen.
- `ref.Command("search", []any{5.0})` ruft die öffentliche Methode `search` auf, deren Parameter diese Argumente annehmen.
- Jede `setOn…Listener`, die die Klasse deklariert, bekommt einen Listener, dessen Rückrufe `OnEvent` unter dem Namen ihrer Methode erreichen, mit ihren Argumenten als Liste: `onFound` bringt `[]any{location}`.
- Die Klasse hat einen öffentlichen Konstruktor, der einen `Context` nimmt, und lebt nur, solange ihr Element im Baum ist.

Kompilieren Sie die Klasse und die Java-Bibliotheken, die sie nutzt, mit D8 (`--min-api 28`) zu einer `.dex` oder einem DEX-JAR und führen Sie es unter `android.classes` in `nsgo.yaml` auf, die Manifest-Berechtigungen, die es über die der Laufzeit hinaus braucht, unter `android.permissions`. Die Laufzeit deklariert bereits `CHANGE_WIFI_MULTICAST_STATE`, das eine Multicast-Sperre braucht. Das DEX vorzubereiten braucht die Android-Toolchain, die App zu bauen nicht.

```yaml
android:
  classes: [java/cast.jar]
```

Das [Android-Native-Beispiel](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) zeigt eine Klasse mit einem Go-Prop.

### Web

Die App ist WebAssembly in der Seite, daher erreicht `syscall/js` die APIs des Browsers, und die Ansicht einer Komponente ist ein DOM-Element. Eigenes JavaScript kommt in das Modul, das `web.host` in `nsgo.yaml` nennt: Sein `createHost(player)` gibt den Host zurück, der `cx.CallHost` und `cx.PostHost` beantwortet, wie es eine Seite tut, die die App einbettet ([Einbetten](embedding.md#web)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, Miniprogramme und das Terminal

Diese Ziele beherbergen keine eigenen nativen Komponenten einer App und laden keine Bibliotheken, die sie deklariert: Was die APIs von NSGo nicht abdecken, ist dort reines Go. Das `core.Native` eines Miniprogramms meldet `errors.ErrUnsupported` über `OnError`.

## Ein natives Projekt um die App

Wenn die App etwas braucht, das ein eigenständiger Build nicht deklarieren kann, bauen Sie sie mit `-embed` und setzen Sie sie in ein eigenes Xcode-, Gradle- oder Go-Projekt oder in eine Webseite. Der Host schreibt den nativen Code in seiner eigenen Sprache, registriert native Komponenten bei jeder Ansicht und antwortet der App über den [Host-Kanal](embedding.md#der-host-kanal): `cx.CallHost` und `cx.PostHost` rufen die Handler des Hosts auf, und `cx.OnHostEvent` hört, was er sendet. Die Seite [Einbetten](embedding.md) zeigt jeden Host.
