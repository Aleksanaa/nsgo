---
title: Code natif
description: Appeler les API du système, livrer des bibliothèques et afficher ses propres vues sur chaque plateforme, du Go pur à Objective-C, Win32, GTK, Java et le DOM, ou placer l’app dans son propre projet natif.
group: Chaîne d’outils
order: 23
---

NSGo n’a pas de format de plugin à lui. Avant d’écrire du code de plateforme, cherchez le service parmi les API de NSGo ([Services de la plateforme](services.md)), puis une bibliothèque en Go pur qui le fournit. Le reste va dans des fichiers compilés pour chaque cible, par ce que le programme Go de cette cible peut atteindre :

| Cible | Appels système | Votre propre bibliothèque | Votre propre vue (`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego et son paquet `objc` | Une dylib ou un framework dans [`nsgo-natives.yaml`](native-libraries.md) | Un `NSView` ou un `UIView` |
| Windows | `syscall`, COM | Une DLL dans `nsgo-natives.yaml` | Une fenêtre enfant |
| Linux | purego | Un `.so` dans `nsgo-natives.yaml` | Un `GtkWidget` |
| Android | Par une classe Java | Du Java dans [`android.classes`](building/configuration.md#classes-natives-android) | Une classe `View` |
| Web | `syscall/js` ; le module hôte de la page | Du JavaScript que le module hôte importe | Un élément du DOM |
| HarmonyOS, watchOS, mini-programmes, terminal | Go pur uniquement | — | — |

Ce qu’aucune de ces voies ne permet, comme une entrée du manifeste Android autre qu’une permission ou un entitlement Apple que NSGo n’écrit pas, relève de votre propre projet natif qui [intègre](embedding.md) l’app.

## Go pur

Le programme Go s’exécute dans le processus de l’app sur chaque cible, et sur Android dans son propre processus à côté du runtime Java, avec la permission réseau de l’app dans les deux cas. Une bibliothèque Go qui n’utilise que la bibliothèque standard et des paquets en Go pur se compile pour chaque cible sans que NSGo la connaisse : préférez-la dès que le travail est un protocole, un format de fichier ou un codec.

Un contrôleur DLNA, par exemple, est du Go pur : il trouve les lecteurs en envoyant le `M-SEARCH` de SSDP en multidiffusion UDP et en lisant les réponses, les pilote par des requêtes SOAP sur HTTP et peut servir les médias qu’ils lisent avec `net/http`. Deux règles de plateforme s’appliquent tout de même :

- Sur iOS, et sur macOS à partir de la version 15, l’utilisateur doit autoriser l’app à accéder au réseau local : demandez [`core.PermissionLocalNetwork`](permissions.md) avant la première recherche et expliquez-le dans le `NSLocalNetworkUsageDescription` d’`apple.info`. Envoyer de la multidiffusion depuis une app iOS exige aussi l’entitlement `com.apple.developer.networking.multicast` d’Apple, qu’une compilation autonome n’écrit pas encore ; un hôte d’intégration l’ajoute à sa propre cible.
- Android ne remet la multidiffusion à une app que tant qu’elle détient un verrou de multidiffusion Wi-Fi, que le processus Go ne peut pas prendre. Les réponses à un `M-SEARCH` arrivent en unicast et n’en ont pas besoin ; les annonces d’un lecteur, si, et une classe Java peut le prendre ([Android](#android)).

## Code de plateforme

Placez le code de chaque cible dans des fichiers que ses étiquettes de compilation sélectionnent, comme `cast_darwin.go`, `cast_windows.go` et `cast_android.go`, derrière une seule API Go que l’app appelle. Le code de l’app ne peut utiliser cgo sur aucune cible.

Le code de l’app s’exécute sur la goroutine du moteur et non sur le thread principal de la plateforme : une API que seul le thread principal peut appeler passe donc par un composant natif, dont la fabrique et les méthodes s’exécutent sur le thread principal. Enregistrez-le avec `nsgo.Run(root, nsgo.Component(name, factory))` et affichez-le avec `core.Native` : ses `Props` atteignent `SetProp` quand elles changent, `Ref.Command` atteint `Command`, et ce que le composant envoie avec `NativeContext.Emit` atteint `OnEvent`. Un composant qui n’affiche rien prend une taille nulle. Seul ce que renvoie `View` diffère d’une cible à l’autre, et les [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) de la galerie construisent un curseur sur chacune.

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS, iOS et tvOS

Atteignez les classes Objective-C avec le paquet `objc` de purego ; le programme Go est le processus de l’app.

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

`objc.RegisterClass` crée les cibles et délégués dont les rappels ont besoin. Pour ce que seul Swift atteint, compilez avec Xcode un framework dynamique qui exporte des fonctions C avec `@_cdecl`, déclarez son binaire sous `ios` et `ios_simulator` (ou comme dylib sous `macos_arm64`) dans le `nsgo-natives.yaml` d’un paquet Go, et chargez-le avec `purego.Dlopen` depuis le répertoire `Frameworks` de l’app, à côté de l’exécutable ([Bibliothèques natives](native-libraries.md#empaqueter-et-charger)).

### Windows

Appelez Win32 par `syscall.NewLazyDLL`, et COM par les vtables de ses interfaces. La vue d’un composant est une fenêtre enfant, créée avec `CreateWindowExW` sous votre propre classe de fenêtre, qui suit son élément. Votre propre DLL va sous `windows_x64` et `windows_arm64` dans `nsgo-natives.yaml` et se charge à côté de l’exécutable.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

Chargez les bibliothèques système avec `purego.Dlopen` et liez leurs fonctions avec `purego.RegisterLibFunc` ; NSGo charge déjà GTK 4 ainsi, et la vue d’un composant est un pointeur `GtkWidget`. Votre propre bibliothèque va sous `linux_x64` et `linux_arm64` dans `nsgo-natives.yaml`, dont la section `linux` nomme les paquets de la distribution dont elle a besoin ([Paquets Linux](native-libraries.md#paquets-linux)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Le programme Go ne peut pas appeler Java directement : le code Java l’atteint sous la forme d’une sous-classe de `View` que le runtime Java construit par réflexion. Le `View` de son composant Go renvoie le nom de la classe.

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

- Une prop appelle la méthode `set` à un argument de son nom : `renderer` appelle `setRenderer`. Les valeurs passent comme en JSON.
- `ref.Command("search", []any{5.0})` appelle la méthode publique `search` dont les paramètres acceptent ces arguments.
- Chaque `setOn…Listener` que la classe déclare reçoit un écouteur dont les rappels atteignent `OnEvent` sous le nom de leur méthode, avec leurs arguments en liste : `onFound` apporte `[]any{location}`.
- La classe a un constructeur public qui prend un `Context`, et n’existe que tant que son élément est dans l’arbre.

Compilez la classe et les bibliothèques Java qu’elle utilise avec D8 (`--min-api 28`) en un `.dex` ou un JAR DEX, et listez-le sous `android.classes` dans `nsgo.yaml`, avec les permissions de manifeste dont elle a besoin en plus de celles du runtime sous `android.permissions`. Le runtime déclare déjà `CHANGE_WIFI_MULTICAST_STATE`, nécessaire à un verrou de multidiffusion. Préparer le DEX demande la chaîne d’outils Android ; compiler l’app, non.

```yaml
android:
  classes: [java/cast.jar]
```

L’[exemple natif Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) montre une classe avec une prop Go.

### Web

L’app est du WebAssembly dans la page : `syscall/js` atteint donc les API du navigateur, et la vue d’un composant est un élément du DOM. Votre propre JavaScript va dans le module que nomme `web.host` dans `nsgo.yaml` : son `createHost(player)` renvoie l’hôte qui répond à `cx.CallHost` et `cx.PostHost`, comme le fait une page qui intègre l’app ([Intégration](embedding.md#web)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, mini-programmes et le terminal

Ces cibles n’hébergent aucun composant natif propre à une app et ne chargent aucune bibliothèque qu’elle déclare : ce que les API de NSGo ne couvrent pas y est du Go pur. Le `core.Native` d’un mini-programme signale `errors.ErrUnsupported` par `OnError`.

## Un projet natif autour de l’app

Quand l’app a besoin de ce qu’une compilation autonome ne peut pas déclarer, compilez-la avec `-embed` et placez-la dans votre propre projet Xcode, Gradle ou Go, ou dans une page web. L’hôte écrit le code natif dans son propre langage, enregistre des composants natifs auprès de chaque vue et répond à l’app par le [canal hôte](embedding.md#le-canal-hôte) : `cx.CallHost` et `cx.PostHost` appellent les gestionnaires de l’hôte, et `cx.OnHostEvent` reçoit ce qu’il envoie. La page [Intégration](embedding.md) montre chaque hôte.
