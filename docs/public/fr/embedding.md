---
title: Intégration
description: Placer une application NSGo dans une application iOS, tvOS, Android, de bureau ou web à vous.
group: Compilation et publication
order: 88
---

L'intégration permet à une application existante de passer à NSGo un écran à la fois. Chaque vue exécute sa propre copie de l'application, avec son propre état.

## Compiler une application intégrable

Une application intégrable est une application normale, compilée avec `-embed` :

```sh
nsgo build -embed -target ios examples/embedded
nsgo build -embed -target tvos examples/embedded
nsgo build -embed -target android_arm64 examples/embedded
nsgo build -target web examples/embedded
```

iOS et tvOS reçoivent `<Name>.xcframework` et `<Name>Resources`, Android un `<Name>.aar`, et le web un dossier avec `nsgo.json`. `examples/embed-ios`, `embed-android`, `embed-desktop` et `embed-web` montrent chaque hôte.

## iOS et tvOS

1. Ajoutez le framework comme bibliothèque statique (non embarquée) et le dossier de ressources comme référence de dossier.
2. Appelez `NSGoStart()` une fois au lancement.
3. Affichez une `NSGoView` :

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

- Fixez les valeurs de lancement, comme `params` et `dataDirectory`, avant que la vue soit dans une fenêtre.
- Le manifeste de confidentialité de l'hôte déclare les API qu'utilise NSGo : `CA92.1`, `C617.1` et `35F9.1` (un framework `-dynamic` porte le sien).
- Une application qui utilise `base/terminal` demande aussi `GhosttyVT.xcframework`, avec **Embed & Sign**.

## Android

Ajoutez l'AAR et gardez les bibliothèques natives extraites :

```kotlin
implementation(files("libs/Embedded.aar"))

android { packaging { jniLibs { useLegacyPackaging = true } } }
```

Créez des `NsgoView` dans le code ou les layouts. Chacune démarre l'application quand elle reçoit sa première taille ; `stop()` la termine.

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

Transmettez les résultats d'activité à chaque vue, et gérez les changements de configuration dans l'activité pour que les applications ne redémarrent pas :

```java
@Override
protected void onActivityResult(int request, int result, Intent data) {
	super.onActivityResult(request, result, data);
	for (NsgoView app : apps) app.activityResult(request, result, data);
}
```

- Pour retirer la vue de l'écran en gardant l'application active, attachez-la à un `NsgoEngine` :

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

- `setBackgroundVideoPlaybackEnabled(true)` garde `core.Video` en lecture en arrière-plan, avec votre propre service `mediaPlayback`.
- Pour vérifier les mises à jour Google Play, ajoutez `com.google.android.play:app-update:2.1.0` et gardez ses classes ([règles](https://github.com/nsgo-dev/nsgo/blob/main/internal/platform/android/runtime/play-review.pro)).
- Pour les sessions de connexion, déclarez le schéma de callback sur l'activité et transmettez ses liens à `view.openLink`.

## Bureau

Un hôte Go place le `Handle` de chaque vue dans sa propre fenêtre :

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

Une page monte l'application dans un élément et sert d'hôte :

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

- Sans option `host`, le chargeur utilise le module que nomme `web.host` :

```yaml
web:
  host: host.js
```

- `appearance`, `locale` et `fontScale` remplacent ceux du navigateur ; les setters du lecteur les changent ensuite.
- `onProgress` remplace la barre de chargement.
- Le stockage appartient à l'origine de la page. L'application ne touche ni à l'historique ni au titre de la page.

## Le canal de l'hôte

`core.Host` est le contrat qu'implémente chaque hôte. Les valeurs transitent en JSON.

- `cx.HostParams()` lit les paramètres de lancement.
- `cx.OnHostEvent` entend les événements qu'envoie l'hôte.
- `cx.CallHost` appelle un gestionnaire de l'hôte et reçoit sa réponse ; `cx.PostHost` appelle sans réponse.
- `Host.HandleOpenURL` voit `cx.OpenURL` en premier et décide si le système l'ouvre.

## Composants natifs

`core.Native` affiche une vue que crée l'hôte :

```go
core.Native{
	Component: "host.badge",
	PropsFunc: func() map[string]any { return map[string]any{"count": count.Get()} },
	OnEvent:   func(name string, data any) { if name == "tap" { count.Set(0) } },
	Style:     core.Style{MinWidth: core.Pt(120), MinHeight: core.Pt(28)},
}
```

Enregistrez-la avec `register(component:)` sur iOS, `registerComponent` sur Android ou `nsgo.Component` sur bureau. Le web n'en a pas.

## Réglages

`tokens` remplace des couleurs du thème par rôle, comme `accent`. L'hôte fixe aussi la langue, la taille du texte, l'apparence et le dossier de données, et entend les erreurs. Un panic n'arrête que l'application de cette vue ; créez une nouvelle vue pour la redémarrer. `-embed` ne crée ni fenêtres, ni menus, ni icônes de barre d'état : ils appartiennent à l'hôte.
