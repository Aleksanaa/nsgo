---
title: Teclado e ponteiro
description: Atalhos de teclado, gravadores de atalhos, leitura de teclas, botões do mouse e travamento do ponteiro.
group: Recursos de plataforma
order: 64
---

## Atalhos

`cx.OnKey` associa um atalho enquanto seu dono aparece. Sequências de teclas também funcionam:

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` é Command nas plataformas Apple e Control nas demais.
- `cx.OnKeyWith` aceita opções, como um `Title` que lista o atalho no menu de teclado do iPad.
- `cx.KeyLabel` escreve um atalho do jeito da plataforma, como `⌘K` ou `Ctrl+K`.
- Os itens de Editar do menu do app agem sobre o campo focado.

## Gravar um atalho

O `OnKeyDown` de uma view `Focusable` ouve cada tecla primeiro; retornar `true` a mantém longe das associações do app. `KeyEvent.Shortcut()` escreve a tecla como o `OnKey` a aceita:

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

Jogos leem as teclas: `core.KeyHeld(cx, "left")` e `core.KeysDown(cx)` leem o que está pressionado, em um loop de quadros:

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

- `core.KeyCodeHeld(cx, "KeyW")` lê uma posição física, qualquer que seja o layout; `core.KeyCodeLabel` dá seu rótulo no teclado do usuário.
- `View.OnMouseDown` e `OnMouseUp` informam cada botão do mouse em desktops e na web; `core.MouseButtonHeld` os lê.

## Travamento do ponteiro

Para uma câmera de jogo, chame `ref.LockPointer()` a partir de um toque. O ponteiro some e fica parado, e `OnPointerDelta(dx, dy)` informa o movimento. Chame a função retornada para liberá-lo; Escape também o libera, chamando `OnPointerUnlock`. `cx.Env().CanLockPointer()` diz se há suporte.
