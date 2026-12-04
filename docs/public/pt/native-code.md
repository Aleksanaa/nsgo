---
title: Código nativo
description: Chame APIs do sistema, distribua bibliotecas e mostre views próprias em cada plataforma, do Go puro a Objective-C, Win32, GTK, Java e o DOM, ou coloque o app num projeto nativo seu.
group: Ferramentas
order: 23
---

O NSGo não tem um formato de plugin próprio. Antes de escrever código de plataforma, procure o serviço entre as APIs do NSGo ([Serviços da plataforma](services.md)) e uma biblioteca em Go puro que o faça. O que sobrar vai em arquivos compilados para cada alvo, pelo que o programa Go desse alvo consegue alcançar:

| Alvo | Chamadas ao sistema | Uma biblioteca sua | Uma view sua (`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego e seu pacote `objc` | Uma dylib ou um framework em [`nsgo-natives.yaml`](native-libraries.md) | Um `NSView` ou `UIView` |
| Windows | `syscall`, COM | Uma DLL em `nsgo-natives.yaml` | Uma janela filha |
| Linux | purego | Um `.so` em `nsgo-natives.yaml` | Um `GtkWidget` |
| Android | Por uma classe Java | Java em [`android.classes`](building/configuration.md#classes-nativas-do-android) | Uma classe `View` |
| Web | `syscall/js`; o módulo host da página | JavaScript que o módulo host importa | Um elemento do DOM |
| HarmonyOS, watchOS, miniprogramas, terminal | Só Go puro | — | — |

O que nenhum desses caminhos consegue, como uma entrada do manifesto Android que não seja uma permissão ou um entitlement da Apple que o NSGo não escreve, cabe a um projeto nativo seu que [incorpore](embedding.md) o app.

## Go puro

O programa Go roda no processo do app em todos os alvos, e no Android num processo próprio ao lado do runtime Java, com a permissão de rede do app nos dois casos. Uma biblioteca Go que usa só a biblioteca padrão e pacotes em Go puro compila para todos os alvos sem que o NSGo saiba dela, então prefira-a sempre que o trabalho for um protocolo, um formato de arquivo ou um codec.

Um controlador DLNA, por exemplo, é Go puro: encontra renderizadores enviando o `M-SEARCH` do SSDP por multicast UDP e lendo as respostas, controla-os com requisições SOAP sobre HTTP e pode servir com `net/http` a mídia que eles tocam. Ainda assim valem duas regras de plataforma:

- No iOS, e no macOS a partir do 15, o usuário precisa permitir que o app acesse a rede local: peça [`core.PermissionLocalNetwork`](permissions.md) antes da primeira busca e explique em `NSLocalNetworkUsageDescription` de `apple.info`. Enviar multicast de um app iOS também exige o entitlement `com.apple.developer.networking.multicast` da Apple, que um build independente ainda não escreve; um host que incorpora o app o adiciona ao próprio target.
- O Android entrega multicast a um app só enquanto ele segura um bloqueio de multicast do Wi-Fi, que o processo Go não pode obter. As respostas a um `M-SEARCH` chegam por unicast e não precisam dele; os anúncios do próprio renderizador precisam, e uma classe Java pode obtê-lo ([Android](#android)).

## Código de plataforma

Coloque o código de cada alvo em arquivos que suas tags de build selecionam, como `cast_darwin.go`, `cast_windows.go` e `cast_android.go`, atrás de uma única API Go que o app chama. O código do app não pode usar cgo em nenhum alvo.

O código do próprio app roda na goroutine do motor, não na thread principal da plataforma, então uma API que só a thread principal pode chamar passa por um componente nativo, cuja fábrica e métodos rodam na thread principal. Registre-o com `nsgo.Run(root, nsgo.Component(name, factory))` e mostre-o com `core.Native`: suas `Props` chegam a `SetProp` quando mudam, `Ref.Command` chega a `Command`, e o que o componente envia com `NativeContext.Emit` chega a `OnEvent`. Um componente sem nada para mostrar fica com tamanho zero. Entre alvos só muda o que `View` retorna, e os [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) da galeria constroem um slider em cada um.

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

Alcance classes Objective-C com o pacote `objc` do purego; o programa Go é o processo do app.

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

`objc.RegisterClass` cria os targets e delegates de que os callbacks precisam. Para o que só Swift alcança, compile no Xcode um framework dinâmico que exporte funções C com `@_cdecl`, declare seu binário em `ios` e `ios_simulator` (ou como dylib em `macos_arm64`) no `nsgo-natives.yaml` de um pacote Go e carregue-o com `purego.Dlopen` a partir do diretório `Frameworks` do app, ao lado do executável ([Bibliotecas nativas](native-libraries.md#empacotar-e-carregar)).

### Windows

Chame o Win32 por `syscall.NewLazyDLL`, e o COM pelas vtables de suas interfaces. A view de um componente é uma janela filha, criada com `CreateWindowExW` com uma classe de janela sua, que acompanha o elemento. Uma DLL sua vai em `windows_x64` e `windows_arm64` no `nsgo-natives.yaml` e é carregada de ao lado do executável.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

Carregue bibliotecas do sistema com `purego.Dlopen` e ligue suas funções com `purego.RegisterLibFunc`; o NSGo já carrega o GTK 4 assim, e a view de um componente é um ponteiro `GtkWidget`. Uma biblioteca sua vai em `linux_x64` e `linux_arm64` no `nsgo-natives.yaml`, cuja seção `linux` nomeia os pacotes da distribuição de que ela precisa ([Pacotes Linux](native-libraries.md#pacotes-linux)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

O programa Go não pode chamar Java diretamente: o código Java chega a ele como uma subclasse de `View` que o runtime Java constrói por reflexão. O `View` do seu componente Go retorna o nome da classe.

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

- Uma prop chama o método `set` de um argumento com o seu nome: `renderer` chama `setRenderer`. Os valores passam como em JSON.
- `ref.Command("search", []any{5.0})` chama o método público `search` cujos parâmetros aceitam esses argumentos.
- Cada `setOn…Listener` que a classe declara recebe um listener cujos callbacks chegam a `OnEvent` pelo nome do método, com os argumentos como lista: `onFound` traz `[]any{location}`.
- A classe tem um construtor público que recebe um `Context` e só existe enquanto seu elemento está na árvore.

Compile a classe e as bibliotecas Java que ela usa com o D8 (`--min-api 28`) num `.dex` ou num JAR DEX e liste-o em `android.classes` no `nsgo.yaml`, com as permissões de manifesto de que precisa além das do runtime em `android.permissions`. O runtime já declara `CHANGE_WIFI_MULTICAST_STATE`, que um bloqueio de multicast exige. Preparar o DEX requer as ferramentas do Android; compilar o app, não.

```yaml
android:
  classes: [java/cast.jar]
```

O [exemplo nativo de Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) mostra uma classe com uma prop Go.

### Web

O app é WebAssembly na página, então `syscall/js` alcança as APIs do navegador, e a view de um componente é um elemento do DOM. Seu próprio JavaScript vai no módulo que `web.host` nomeia no `nsgo.yaml`: seu `createHost(player)` retorna o host que responde a `cx.CallHost` e `cx.PostHost`, como faz uma página que incorpora o app ([Incorporação](embedding.md#web)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, miniprogramas e o terminal

Esses alvos não hospedam componentes nativos próprios de um app nem carregam as bibliotecas que ele declara: o que as APIs do NSGo não cobrem é Go puro ali. O `core.Native` de um miniprograma informa `errors.ErrUnsupported` por `OnError`.

## Um projeto nativo em volta do app

Quando o app precisa do que um build independente não consegue declarar, compile-o com `-embed` e coloque-o num projeto Xcode, Gradle ou Go seu, ou numa página web. O host escreve o código nativo na própria linguagem, registra componentes nativos em cada view e responde ao app pelo [canal do host](embedding.md#o-canal-do-host): `cx.CallHost` e `cx.PostHost` chamam os handlers do host, e `cx.OnHostEvent` recebe o que ele envia. A página [Incorporação](embedding.md) mostra cada host.
