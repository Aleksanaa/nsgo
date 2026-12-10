---
title: Introdução
description: O que é o NSGo, onde ele roda e por onde começar.
order: 1
---

NSGo é um framework de interface nativa multiplataforma escrito em Go. Você escreve um app uma vez, em Go, e cada plataforma o desenha com suas próprias views.

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

Um app é um pacote main de Go. Componentes retornam elementos, como views, texto e os controles de `ui`. O estado fica em sinais, e só o que lê um sinal se atualiza quando ele muda. O mesmo app também pode ser escrito em TSX com classes Tailwind, com o [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Onde roda

| Plataforma | Desenha com |
| --- | --- |
| iOS e App Clips | UIKit e Core Text |
| tvOS | UIKit, guiado pelo foco do controle remoto |
| watchOS | SwiftUI e Core Graphics |
| Android | Views do Android |
| macOS | AppKit e Core Text |
| Windows | Direct2D e DirectWrite |
| Linux | GTK 4, Pango e Cairo |
| Web | Elementos DOM, a partir de WebAssembly |
| HarmonyOS, experimental | ArkUI |
| [Miniprogramas](building/mini-programs.md), experimental | As views do WeChat, QQ, Alipay e Douyin |
| [Minijogos](building/mini-games.md), experimental | Um canvas onde o Go pinta suas views |

Todo alvo compila em um Mac com Go; os da Apple também precisam do Xcode. A ferramenta `nsgo` cria, executa, testa e empacota apps. Em miniprogramas, o `nsgo build` divide automaticamente módulos WebAssembly grandes em subpacotes para respeitar o limite de 2 MB do pacote principal.

Para jogos 2D e 3D, o [NSGo Game](https://nsgo.dev/game/) desenvolve jogos multiplataforma em Go para macOS, iOS, Windows, Linux, Android, web e [minijogos](building/mini-games.md) do WeChat e Douyin.

Um motor em Go é dono do app: seu estado, estilos, layout e texto. Cada atualização gera um lote de mudanças, que um backend fino aplica às views da plataforma.

## Status

Os próximos passos estão no [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md). O NSGo traz para Go o design do [Native Shell](https://github.com/longbridge/nsh).

## Por onde começar

Leia nesta ordem; cada passo só precisa dos anteriores.

1. **[Configuração](getting-started.md)**: instale o `nsgo`, crie um app e execute-o.
2. **[Um app de tarefas](tutorials/todo.md)**: estado, uma lista e um teste, em cerca de dez minutos. Depois, [um app de notas](tutorials/notes.md) e [uma lista carregada da rede](tutorials/repos.md).
3. **Conceitos principais**: primeiro [componentes e estado](components.md), [layout](layout.md) e [estilos](styles.md), depois o resto conforme precisar.
4. **[Componentes](ui.md)**: os controles de `ui`, com demos ao vivo. `base` tem os mesmos controles sem aparência, para autores de componentes.
5. **[Executar e depurar](debugging.md)** e **[testes](testing.md)**.
6. **Recursos de plataforma**, como [arquivos](files.md), [rede](networking.md) e [notificações](notifications.md), quando o app precisar.
7. **[Compilação e publicação](building/index.md)**: pacotes, assinatura, lojas e web.

Escrever componentes para apps de outras pessoas está em [Escrevendo componentes](authoring/index.md), e trabalhar no próprio NSGo em [Contribuir](contributing.md). A [demo ao vivo](https://nsgo.dev/gallery/) mostra cada componente no navegador.

Nos exemplos de código, `cx` é o `*core.Scope` que um componente recebe, e um bloco é um trecho de componente, salvo quando a página diz o contrário.
