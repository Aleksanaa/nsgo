---
title: Codice nativo
description: Chiamare le API di sistema, distribuire librerie e mostrare viste proprie su ogni piattaforma, dal Go puro a Objective-C, Win32, GTK, Java e il DOM, oppure mettere l'app in un proprio progetto nativo.
group: Strumenti
order: 23
---

NSGo non ha un formato di plugin proprio. Prima di scrivere codice di piattaforma, cerca il servizio tra le API di NSGo ([Servizi di piattaforma](services.md)) e una libreria in Go puro che lo offra. Il resto va in file compilati per ogni target, attraverso ciò che il programma Go di quel target può raggiungere:

| Target | Chiamate di sistema | Una libreria propria | Una vista propria (`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego e il suo pacchetto `objc` | Una dylib o un framework in [`nsgo-natives.yaml`](native-libraries.md) | Un `NSView` o `UIView` |
| Windows | `syscall`, COM | Una DLL in `nsgo-natives.yaml` | Una finestra figlia |
| Linux | purego | Un `.so` in `nsgo-natives.yaml` | Un `GtkWidget` |
| Android | Tramite una classe Java | Java in [`android.classes`](building/configuration.md#classi-native-android) | Una classe `View` |
| Web | `syscall/js`; il modulo host della pagina | JavaScript importato dal modulo host | Un elemento del DOM |
| HarmonyOS, watchOS, mini program, terminale | Solo Go puro | — | — |

Ciò che nessuna di queste vie può fare, come una voce del manifesto Android diversa da un permesso o un entitlement Apple che NSGo non scrive, spetta a un proprio progetto nativo che [integra](embedding.md) l'app.

## Go puro

Il programma Go gira nel processo dell'app su ogni target, e su Android in un processo proprio accanto al runtime Java, in entrambi i casi con il permesso di rete dell'app. Una libreria Go che usa solo la libreria standard e pacchetti in Go puro si compila per ogni target senza che NSGo ne sappia nulla: preferiscila ovunque il lavoro sia un protocollo, un formato di file o un codec.

Un controller DLNA, per esempio, è Go puro: trova i renderer inviando l'`M-SEARCH` di SSDP in multicast UDP e leggendo le risposte, li controlla con richieste SOAP su HTTP e può servire con `net/http` i contenuti che riproducono. Valgono comunque due regole di piattaforma:

- Su iOS, e su macOS dalla 15, l'utente deve consentire all'app di raggiungere la rete locale: chiedi [`core.PermissionLocalNetwork`](permissions.md) prima della prima ricerca e spiegalo in `NSLocalNetworkUsageDescription` di `apple.info`. Inviare multicast da un'app iOS richiede anche l'entitlement `com.apple.developer.networking.multicast` di Apple, che una build autonoma non scrive ancora; un host che integra l'app lo aggiunge al proprio target.
- Android consegna il multicast a un'app solo mentre tiene un lock multicast Wi-Fi, che il processo Go non può prendere. Le risposte a un `M-SEARCH` arrivano in unicast e non ne hanno bisogno; gli annunci di un renderer sì, e una classe Java può prenderlo ([Android](#android)).

## Codice di piattaforma

Metti il codice di ogni target in file selezionati dai suoi tag di build, come `cast_darwin.go`, `cast_windows.go` e `cast_android.go`, dietro un'unica API Go che l'app chiama. Il codice dell'app non può usare cgo su nessun target.

Il codice dell'app gira sulla goroutine del motore e non sul thread principale della piattaforma, quindi un'API che solo il thread principale può chiamare passa da un componente nativo, la cui factory e i cui metodi girano sul thread principale. Registralo con `nsgo.Run(root, nsgo.Component(name, factory))` e mostralo con `core.Native`: le sue `Props` arrivano a `SetProp` quando cambiano, `Ref.Command` arriva a `Command`, e ciò che il componente invia con `NativeContext.Emit` arriva a `OnEvent`. Un componente senza nulla da mostrare prende dimensione zero. Tra i target cambia solo ciò che `View` restituisce, e i [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) della galleria costruiscono uno slider su ciascuno.

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS, iOS e tvOS

Raggiungi le classi Objective-C con il pacchetto `objc` di purego; il programma Go è il processo dell'app.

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

`objc.RegisterClass` crea i target e i delegate di cui hanno bisogno le callback. Per ciò che solo Swift raggiunge, compila con Xcode un framework dinamico che esporti funzioni C con `@_cdecl`, dichiara il suo binario sotto `ios` e `ios_simulator` (o come dylib sotto `macos_arm64`) nel `nsgo-natives.yaml` di un pacchetto Go e caricalo con `purego.Dlopen` dalla cartella `Frameworks` dell'app accanto all'eseguibile ([Librerie native](native-libraries.md#pacchettizzazione-e-caricamento)).

### Windows

Chiama Win32 tramite `syscall.NewLazyDLL` e COM tramite le vtable delle sue interfacce. La vista di un componente è una finestra figlia, creata con `CreateWindowExW` con una classe di finestra propria, che segue il suo elemento. Una DLL propria va sotto `windows_x64` e `windows_arm64` in `nsgo-natives.yaml` e si carica da accanto all'eseguibile.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

Carica le librerie di sistema con `purego.Dlopen` e collega le loro funzioni con `purego.RegisterLibFunc`; NSGo carica già GTK 4 così, e la vista di un componente è un puntatore `GtkWidget`. Una libreria propria va sotto `linux_x64` e `linux_arm64` in `nsgo-natives.yaml`, la cui sezione `linux` nomina i pacchetti della distribuzione che le servono ([Pacchetti Linux](native-libraries.md#pacchetti-linux)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Il programma Go non può chiamare Java direttamente: il codice Java lo raggiunge come sottoclasse di `View` che il runtime Java costruisce per riflessione. Il `View` del suo componente Go restituisce il nome della classe.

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

- Una prop chiama il metodo `set` a un argomento con il suo nome: `renderer` chiama `setRenderer`. I valori passano come fa JSON.
- `ref.Command("search", []any{5.0})` chiama il metodo pubblico `search` i cui parametri accettano quegli argomenti.
- Ogni `setOn…Listener` dichiarato dalla classe riceve un listener le cui callback arrivano a `OnEvent` con il nome del loro metodo e gli argomenti come lista: `onFound` porta `[]any{location}`.
- La classe ha un costruttore pubblico che prende un `Context` ed esiste solo finché il suo elemento è nell'albero.

Compila la classe e le librerie Java che usa con D8 (`--min-api 28`) in un `.dex` o un JAR DEX ed elencalo sotto `android.classes` in `nsgo.yaml`, con i permessi del manifesto che le servono oltre a quelli del runtime sotto `android.permissions`. Il runtime dichiara già `CHANGE_WIFI_MULTICAST_STATE`, necessario a un lock multicast. Preparare il DEX richiede la toolchain di Android; compilare l'app no.

```yaml
android:
  classes: [java/cast.jar]
```

L'[esempio nativo Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) mostra una classe con una prop Go.

### Web

L'app è WebAssembly nella pagina, quindi `syscall/js` raggiunge le API del browser, e la vista di un componente è un elemento del DOM. Il JavaScript proprio va nel modulo che `web.host` nomina in `nsgo.yaml`: il suo `createHost(player)` restituisce l'host che risponde a `cx.CallHost` e `cx.PostHost`, come fa una pagina che integra l'app ([Integrazione](embedding.md#web)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, mini program e il terminale

Questi target non ospitano componenti nativi propri di un'app e non caricano le librerie che dichiara: ciò che le API di NSGo non coprono lì è Go puro. Il `core.Native` di un mini program segnala `errors.ErrUnsupported` tramite `OnError`.

## Un progetto nativo intorno all'app

Quando l'app ha bisogno di ciò che una build autonoma non può dichiarare, compilala con `-embed` e mettila in un proprio progetto Xcode, Gradle o Go, o in una pagina web. L'host scrive il codice nativo nel proprio linguaggio, registra componenti nativi con ogni vista e risponde all'app sul [canale host](embedding.md#il-canale-host): `cx.CallHost` e `cx.PostHost` chiamano i gestori dell'host, e `cx.OnHostEvent` riceve ciò che invia. La pagina [Integrazione](embedding.md) mostra ogni host.
