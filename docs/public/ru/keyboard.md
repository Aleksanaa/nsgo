---
title: Клавиатура и указатель
description: Сочетания клавиш, запись сочетаний, опрос клавиш, кнопки мыши и захват указателя.
group: Возможности платформ
order: 64
---

## Сочетания клавиш

`cx.OnKey` привязывает сочетание, пока показан его владелец. Последовательности нажатий тоже работают:

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` — это Command на платформах Apple и Control в других местах.
- `cx.OnKeyWith` принимает параметры, например `Title`, который показывает сочетание в меню клавиатуры iPad.
- `cx.KeyLabel` записывает сочетание по правилам платформы, например `⌘K` или `Ctrl+K`.
- Пункты «Правка» меню приложения действуют на поле в фокусе.

## Запись сочетания

`OnKeyDown` представления с `Focusable` первым слышит каждую клавишу; возврат `true` не пускает её к привязкам приложения. `KeyEvent.Shortcut()` записывает нажатие в виде, который принимает `OnKey`:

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

## Клавиши и кнопки мыши

Игры вместо этого опрашивают клавиши: `core.KeyHeld(cx, "left")` и `core.KeysDown(cx)` читают удерживаемое в цикле кадров:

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

- `core.KeyCodeHeld(cx, "KeyW")` читает физическую позицию независимо от раскладки; `core.KeyCodeLabel` даёт её подпись на клавиатуре пользователя.
- `View.OnMouseDown` и `OnMouseUp` сообщают о каждой кнопке мыши на компьютерах и в вебе; `core.MouseButtonHeld` их опрашивает.

## Захват указателя

Для игровой камеры вызовите `ref.LockPointer()` по нажатию. Указатель скрывается и остаётся на месте, а `OnPointerDelta(dx, dy)` сообщает движение. Вызовите возвращённую функцию, чтобы освободить его; Escape тоже освобождает, вызывая `OnPointerUnlock`. `cx.Env().CanLockPointer()` сообщает, поддерживается ли это.
