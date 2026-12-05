---
title: Incorporação
description: Coloque um app NSGo dentro de um app iOS, tvOS, Android, desktop ou web seu.
group: Compilação e publicação
order: 88
---

A incorporação permite que um app existente passe para o NSGo uma tela de cada vez. Cada view roda sua própria cópia do app, com seu próprio estado.

## Compilar um app incorporável

Um app incorporável é um app normal, compilado com `-embed`:

```sh
nsgo build -embed -target ios examples/embedded
nsgo build -embed -target tvos examples/embedded
nsgo build -embed -target android_arm64 examples/embedded
nsgo build -target web examples/embedded
```

iOS e tvOS recebem `<Name>.xcframework` e `<Name>Resources`, o Android um `<Name>.aar` e a web uma pasta com `nsgo.json`. `examples/embed-ios`, `embed-android`, `embed-desktop` e `embed-web` mostram cada host.

## iOS e tvOS

1. Adicione o framework como biblioteca estática (não incorporada) e a pasta de recursos como referência de pasta.
2. Chame `NSGoStart()` uma vez ao iniciar.
3. Mostre uma `NSGoView`:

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

- Defina os valores de início, como `params` e `dataDirectory`, antes de a view estar em uma janela.
- O manifesto de privacidade do host declara as APIs que o NSGo usa: `CA92.1`, `C617.1` e `35F9.1` (um framework `-dynamic` leva o seu).
- Um app que usa `base/terminal` também precisa de `GhosttyVT.xcframework`, com **Embed & Sign**.

## Android

Adicione o AAR e mantenha as bibliotecas nativas extraídas:

```kotlin
implementation(files("libs/Embedded.aar"))

android { packaging { jniLibs { useLegacyPackaging = true } } }
```

Crie `NsgoView`s no código ou em layouts. Cada uma inicia o app quando recebe um tamanho pela primeira vez; `stop()` o encerra.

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

Repasse os resultados de atividade para cada view, e trate mudanças de configuração na atividade para os apps não reiniciarem:

```java
@Override
protected void onActivityResult(int request, int result, Intent data) {
	super.onActivityResult(request, result, data);
	for (NsgoView app : apps) app.activityResult(request, result, data);
}
```

- Para tirar a view da tela mantendo o app rodando, ligue-a a um `NsgoEngine`:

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

- `setBackgroundVideoPlaybackEnabled(true)` mantém o `core.Video` tocando em segundo plano, com seu próprio serviço `mediaPlayback`.
- Para verificar atualizações do Google Play, adicione `com.google.android.play:app-update:2.1.0` e mantenha suas classes ([regras](https://github.com/nsgo-dev/nsgo/blob/main/internal/platform/android/runtime/play-review.pro)).
- Para sessões de login, declare o esquema de callback na atividade e repasse seus links para `view.openLink`.

## Desktop

Um host Go coloca o `Handle` de cada view em sua própria janela:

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

Uma página monta o app em um elemento e atua como seu host:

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

- Sem a opção `host`, o carregador usa o módulo que `web.host` nomeia:

```yaml
web:
  host: host.js
```

- `appearance`, `locale` e `fontScale` substituem os do navegador; os setters do player os mudam depois.
- `onProgress` substitui a barra de carregamento.
- O armazenamento pertence à origem da página. O app não mexe no histórico nem no título da página.

## O canal do host

`core.Host` é o contrato que todo host implementa. Os valores trafegam como JSON.

- `cx.HostParams()` lê os parâmetros de início.
- `cx.OnHostEvent` ouve os eventos que o host envia.
- `cx.CallHost` chama um handler do host e recebe a resposta; `cx.PostHost` chama sem resposta.
- `Host.HandleOpenURL` vê `cx.OpenURL` primeiro e decide se o sistema o abre.

## Componentes nativos

`core.Native` mostra uma view que o host cria:

```go
core.Native{
	Component: "host.badge",
	PropsFunc: func() map[string]any { return map[string]any{"count": count.Get()} },
	OnEvent:   func(name string, data any) { if name == "tap" { count.Set(0) } },
	Style:     core.Style{MinWidth: core.Pt(120), MinHeight: core.Pt(28)},
}
```

Registre-a com `register(component:)` no iOS, `registerComponent` no Android ou `nsgo.Component` no desktop. A web não tem.

## Configurações

`tokens` substitui cores do tema por papel, como `accent`. O host também define o idioma, o tamanho do texto, a aparência e a pasta de dados, e ouve os erros. Um panic só para o app daquela view; crie uma nova view para reiniciá-lo. `-embed` não cria janelas, menus nem ícones de bandeja: eles são do host.
