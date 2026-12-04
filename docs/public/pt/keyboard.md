---
title: Teclado e ponteiro
description: Atalhos de teclado e sua gravação, consulta de teclas, botões do mouse e bloqueio do ponteiro.
group: Recursos de plataforma
order: 66
---

## Atalhos

Um papel de edição no menu do aplicativo recebe o editor focado antes do fallback de seu `OnSelect`. No macOS, Desfazer e Refazer seguem o histórico desse editor, e Recortar segue sua seleção, inclusive enquanto o aplicativo está inativo; sem editor, o fallback permanece habilitado.

No iOS, dê a `cx.OnKeyWith` uma função `core.KeyOptions.Title` para oferecer o atalho no menu de teclado do sistema enquanto o binding pode disparar. `Group` dá nome ao seu menu no iPadOS 26 e posteriores. As funções podem ler o catálogo do aplicativo para que os títulos dos atalhos sigam o idioma. Use `app.KeyCommands()` em testes para inspecionar a lista atual.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

Um gravador de atalhos permite que o usuário escolha essa tecla. O `OnKeyDown` de uma view `Focusable` recebe cada tecla pressionada enquanto ela tem o foco, antes dos bindings do aplicativo, com os modificadores pressionados, incluindo um modificador pressionado sozinho; retornar `true` impede que a tecla chegue aos bindings, então gravar Command+S não salva. `KeyEvent.Shortcut` escreve o pressionamento como `OnKey` e `RegisterHotKey` o recebem, cada modificador pelo nome ("ctrl+shift+k", "alt+space", "shift+meta+k" para Command+Shift+K), e "" para um modificador sozinho. Seu `OnKeyUp` recebe cada uma dessas teclas ao ser solta, mesmo depois que `OnKeyDown` a consumiu ou o foco mudou, com os modificadores ainda pressionados. Ambos funcionam no macOS, Windows, Linux, na web, onde o navegador mantém os atalhos que não entrega a nenhuma página, na Apple TV e no `nsgotest`; o Android entrega os eventos de teclado físico às views focadas de forma assíncrona, então o valor de retorno de seu `OnKeyDown` não pode consumir a tecla. iPhone e iPad suportam a consulta de teclas físicas. Um atalho que o aplicativo registrou globalmente recebe sua tecla antes da view, então um gravador o cancela enquanto grava.

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## Teclas e botões do mouse

Um jogo ou um canvas consulta as teclas em vez disso. `core.KeysDown(cx)` lista as teclas pressionadas na janela e `core.KeyHeld(cx, "left")` diz se uma está: leituras rastreadas, que um loop de `RequestAnimationFrame` também lê. A primeira leitura faz a plataforma relatar todas as teclas a partir de então, então uma tecla já pressionada permanece desconhecida até ser pressionada novamente; teclas digitadas em um campo ou em uma web view, ou enquanto um método de entrada compõe, nunca ficam pressionadas, e uma tecla ainda pressionada quando a janela perde o foco é solta nesse momento. Elas funcionam onde `OnKeyUp` funciona e no iPhone e iPad com um teclado físico.

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

Para um controle ligado a uma posição física, leia `KeyEvent.Code`, `core.KeyCodesDown(cx)` ou `core.KeyCodeHeld(cx, "KeyW")`. O código usa os nomes de `KeyboardEvent.code`: no AZERTY, a posição do W no QWERTY tem `Code: "KeyW"` e `Key: "z"`. `core.KeyCodeLabel(cx, "KeyW")` fornece o rótulo de exibição do layout ativo para uma instrução na tela. No iOS, Android, HarmonyOS e em navegadores sem um mapa de layout, ele usa o último nome de tecla relatado naquela posição e retorna uma string vazia até que uma tecla seja vista. O HarmonyOS nomeia tanto a posição quanto a tecla a partir do `KeyCode` do InputKit, já que o ArkUI não relata scan code, então ali o nome da tecla ainda não segue um layout que não seja QWERTY.

Para botões do mouse, `View.OnMouseDown` e `View.OnMouseUp` entregam um `core.MouseButtonEvent` para cada botão (`core.MouseButtonLeft`, `core.MouseButtonRight`, `core.MouseButtonMiddle`, `core.MouseButtonBack`, `core.MouseButtonForward`) no macOS, Windows, Linux, na web e no `nsgotest`, sem tornar a view uma parada de foco do teclado. `core.MouseButtonsDown(cx)` e `core.MouseButtonHeld(cx, core.MouseButtonRight)` são leituras rastreadas dos botões pressionados na janela, que se limpam automaticamente quando a janela perde o foco.

## Bloqueio do ponteiro

Na câmera de um jogo ou em um arrasto que precisa continuar na borda da tela, chame `ref.LockPointer()` a partir de um toque na view que contém o ref. O ponteiro fica parado e oculto enquanto a view recebe o movimento relativo em `OnPointerDelta(dx, dy)`. Valores positivos movem para a direita e para baixo.

Chame a função retornada para liberar o bloqueio. Esc, uma janela que perde o foco, ou ocultar ou remover a view também o libera. Verifique `cx.Env().CanLockPointer()` para ver se a superfície o suporta. A web exige um gesto do usuário, como um toque. O Linux no Wayland exige um compositor que suporte restrições de ponteiro e movimento relativo.
