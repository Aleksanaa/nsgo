---
title: 키보드와 포인터
description: 키보드 단축키, 단축키 기록, 키 폴링, 마우스 버튼, 포인터 잠금.
group: 플랫폼 기능
order: 64
---

## 단축키

`cx.OnKey`는 소유자가 보이는 동안 단축키를 연결합니다. 여러 입력의 연속도 됩니다.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod`는 Apple 플랫폼에서 Command, 다른 곳에서 Control입니다.
- `cx.OnKeyWith`는 옵션을 받으며, `Title`은 iPad의 키보드 메뉴에 단축키를 올립니다.
- `cx.KeyLabel`은 `⌘K`나 `Ctrl+K`처럼 플랫폼 방식으로 단축키를 씁니다.
- 애플리케이션 메뉴의 편집 항목은 포커스된 필드에 동작합니다.

## 단축키 기록

`Focusable` 뷰의 `OnKeyDown`은 각 키를 가장 먼저 받으며, `true`를 반환하면 앱의 단축키로 넘기지 않습니다. `KeyEvent.Shortcut()`은 눌린 키를 `OnKey` 형식으로 씁니다.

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

## 키와 마우스 버튼

게임은 키를 폴링합니다. 프레임 루프에서 `core.KeyHeld(cx, "left")`와 `core.KeysDown(cx)`로 눌린 키를 읽습니다.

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

- `core.KeyCodeHeld(cx, "KeyW")`는 레이아웃과 관계없이 물리적 위치를 읽고, `core.KeyCodeLabel`은 사용자 키보드에서의 레이블을 줍니다.
- `View.OnMouseDown`과 `OnMouseUp`은 데스크톱과 웹에서 모든 마우스 버튼을 보고하고, `core.MouseButtonHeld`로 폴링합니다.

## 포인터 잠금

게임 시점 조작에는 누를 때 `ref.LockPointer()`를 호출합니다. 포인터가 숨고 멈추며, `OnPointerDelta(dx, dy)`가 움직임을 보고합니다. 반환된 함수를 부르면 풀리고, Esc로도 풀리며 `OnPointerUnlock`이 호출됩니다. `cx.Env().CanLockPointer()`로 지원 여부를 압니다.
